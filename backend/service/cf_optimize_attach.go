package service

import (
	"context"
	"fmt"
	"strings"

	"dns-mng/models"
	"dns-mng/provider"
)

// attachZone is a DNS zone on another provider account that hosts the business
// hostname when a CF optimize config uses external attachment.
type attachZone struct {
	account  *models.Account
	provider provider.DNSProvider
	domainID string
	zoneName string
}

// loadAttachZone verifies ownership of the account and resolves its provider.
func (s *CFOptimizeService) loadAttachZone(userID, accountID int64, domainID, domainName string) (*attachZone, error) {
	if accountID <= 0 {
		return nil, fmt.Errorf("外部域名所属账号不能为空")
	}
	domainID = strings.TrimSpace(domainID)
	domainName = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(domainName), "."))
	if domainID == "" || domainName == "" {
		return nil, fmt.Errorf("外部域名信息不完整")
	}

	account, err := s.getAccount(userID, accountID)
	if err != nil {
		return nil, fmt.Errorf("外部域名所属账号不存在: %w", err)
	}

	p, err := provider.Get(account.ProviderType)
	if err != nil {
		return nil, fmt.Errorf("不支持的供应商 %s: %w", account.ProviderType, err)
	}

	return &attachZone{
		account:  account,
		provider: p,
		domainID: domainID,
		zoneName: domainName,
	}, nil
}

// normalizeAttachHostname builds the FQDN of the business hostname. Accepts a
// plain prefix ("www"), a full hostname ("www.other.com") or "@"/"" for the apex.
func normalizeAttachHostname(hostname, zoneName string) (string, error) {
	zone := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(zoneName), "."))
	h := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(hostname), "."))

	if zone == "" {
		return "", fmt.Errorf("外部域名不能为空")
	}
	if h == "" || h == "@" || h == zone {
		return zone, nil
	}
	if strings.HasSuffix(h, "."+zone) {
		return h, nil
	}
	for _, label := range strings.Split(h, ".") {
		if label == "" || len(label) > 63 {
			return "", fmt.Errorf("主机名不合法: %s", hostname)
		}
		for _, r := range label {
			if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' {
				return "", fmt.Errorf("主机名不合法: %s", hostname)
			}
		}
	}
	return h + "." + zone, nil
}

// relativeNodeName converts a FQDN to the provider-relative node name used by
// the DNSProvider interface ("@" for the zone apex).
func relativeNodeName(fqdn, zone string) string {
	fqdn = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(fqdn), "."))
	zone = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(zone), "."))
	if fqdn == "" || fqdn == zone {
		return "@"
	}
	if strings.HasSuffix(fqdn, "."+zone) {
		return fqdn[:len(fqdn)-len(zone)-1]
	}
	return fqdn
}

// sanitizeRecordLabel turns a hostname into a DNS-safe label prefix used for
// per-hostname origin records inside the SaaS zone.
func sanitizeRecordLabel(hostname string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSuffix(strings.TrimSpace(hostname), ".")) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	label := b.String()
	for strings.Contains(label, "--") {
		label = strings.ReplaceAll(label, "--", "-")
	}
	label = strings.Trim(label, "-")
	if len(label) > 40 {
		label = strings.Trim(label[:40], "-")
	}
	if label == "" {
		return "host"
	}
	return label
}

// ensureRecord creates or updates a record inside the attached zone. It returns
// the record ID and whether the record was newly created (only newly created
// records may be rolled back).
func (z *attachZone) ensureRecord(ctx context.Context, records *[]models.Record, fqdn, recordType, content string) (string, bool, error) {
	node := relativeNodeName(fqdn, z.zoneName)
	recType := strings.ToUpper(strings.TrimSpace(recordType))
	content = strings.TrimSpace(content)

	for _, r := range *records {
		if !strings.EqualFold(strings.TrimSuffix(r.NodeName, "."), strings.TrimSuffix(node, ".")) {
			continue
		}
		if !strings.EqualFold(r.RecordType, recType) {
			return "", false, fmt.Errorf("域名 %s 已存在同名 %s 记录，无法自动写入 %s 记录，请先手动清理", fqdn, r.RecordType, recType)
		}
		if strings.TrimSpace(r.Content) == content {
			return r.ID, false, nil
		}

		rec := &models.Record{
			ID:         r.ID,
			DomainID:   z.domainID,
			DomainName: z.zoneName,
			NodeName:   node,
			RecordType: recType,
			TTL:        r.TTL,
			State:      true,
			Content:    content,
			Priority:   r.Priority,
			Raw:        r.Raw,
		}
		if rec.TTL == 0 {
			rec.TTL = z.provider.DefaultTTL()
		}
		updated, err := z.provider.UpdateRecord(ctx, z.account.APIKey, z.domainID, rec)
		if err != nil {
			return "", false, fmt.Errorf("更新 %s 的 %s 记录失败: %w", fqdn, recType, err)
		}
		id := r.ID
		if updated != nil && updated.ID != "" {
			id = updated.ID
		}
		return id, false, nil
	}

	ttl := z.provider.DefaultTTL()
	if ttl <= 0 {
		ttl = 600
	}
	rec := &models.Record{
		NodeName:   node,
		RecordType: recType,
		TTL:        ttl,
		State:      true,
		Content:    content,
	}
	created, err := z.provider.CreateRecord(ctx, z.account.APIKey, z.domainID, rec)
	if err != nil {
		return "", false, fmt.Errorf("在 %s 创建 %s 记录失败: %w", fqdn, recType, err)
	}
	*records = append(*records, models.Record{
		ID:         created.ID,
		NodeName:   node,
		RecordType: recType,
		Content:    content,
		TTL:        created.TTL,
	})
	return created.ID, true, nil
}

// deleteRecords removes the given records from the attached zone, ignoring
// individual failures so cleanup keeps going.
func (z *attachZone) deleteRecords(ctx context.Context, recordIDs []string) {
	for _, id := range recordIDs {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		_ = z.provider.DeleteRecord(ctx, z.account.APIKey, z.domainID, id)
	}
}
