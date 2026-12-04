package service

import (
	"context"
	"database/sql"
	"dns-mng/database"
	"dns-mng/models"
	"dns-mng/provider/cloudflare"
	"fmt"
	"log"
	"net"
	"sort"
	"strings"
	"time"
)

// CFOptimizeService handles Cloudflare CDN optimization operations
type CFOptimizeService struct {
	client *cloudflare.Client
}

func NewCFOptimizeService() *CFOptimizeService {
	return &CFOptimizeService{
		client: cloudflare.NewClient(),
	}
}

// helper to find an existing record by name and type in the slice
func findRecord(records []cloudflare.Record, name, recordType string) *cloudflare.Record {
	target := strings.ToLower(strings.TrimSuffix(name, "."))
	for _, r := range records {
		if strings.ToLower(strings.TrimSuffix(r.Name, ".")) == target && r.Type == recordType {
			return &r
		}
	}
	return nil
}

// cleanSubdomain extracts subdomain prefix if full domain is provided
func cleanSubdomain(sub, zone string) string {
	subLower := strings.ToLower(strings.TrimSpace(sub))
	zoneLower := strings.ToLower(strings.TrimSpace(zone))
	if subLower == zoneLower || subLower == "@" || subLower == "" {
		return ""
	}
	suffix := "." + zoneLower
	if strings.HasSuffix(subLower, suffix) {
		return sub[:len(sub)-len(suffix)]
	}
	return sub
}

// getCNAMESegment extracts first segment of CNAME target
func getCNAMESegment(cname string) string {
	cname = strings.TrimSpace(strings.ToLower(cname))
	parts := strings.Split(cname, ".")
	if len(parts) > 0 && parts[0] != "" {
		return parts[0]
	}
	return ""
}

// normalizeOriginType normalizes the origin record type. Empty means A (legacy default).
func normalizeOriginType(originType string) (string, error) {
	switch strings.ToUpper(strings.TrimSpace(originType)) {
	case "", "A":
		return "A", nil
	case "AAAA":
		return "AAAA", nil
	case "CNAME":
		return "CNAME", nil
	}
	return "", fmt.Errorf("unsupported origin record type: %s (only A, AAAA, CNAME)", originType)
}

// normalizeOriginValue validates the origin value against the record type.
// A/AAAA must be an IP of the matching family, CNAME must be a hostname that
// does not point back to the records created by this config (loop).
func normalizeOriginValue(originType, value, zoneName, originRecordName, cnameRecordName string) (string, error) {
	v := strings.TrimSpace(value)
	v = strings.TrimSuffix(v, ".")

	switch originType {
	case "A":
		ip := net.ParseIP(v)
		if ip == nil || ip.To4() == nil {
			return "", fmt.Errorf("源站 IPv4 地址不合法: %s", value)
		}
		return ip.To4().String(), nil
	case "AAAA":
		ip := net.ParseIP(v)
		if ip == nil || ip.To4() != nil {
			return "", fmt.Errorf("源站 IPv6 地址不合法: %s", value)
		}
		return ip.String(), nil
	case "CNAME":
		lower := strings.ToLower(v)
		if net.ParseIP(lower) != nil {
			return "", fmt.Errorf("源站为 CNAME 类型时需填写域名而非 IP: %s", value)
		}
		if lower == "" || !strings.Contains(lower, ".") || strings.ContainsAny(lower, " \t\r\n/") {
			return "", fmt.Errorf("源站回源域名不合法: %s", value)
		}
		if lower == strings.ToLower(zoneName) || lower == strings.ToLower(originRecordName) || lower == strings.ToLower(cnameRecordName) {
			return "", fmt.Errorf("源站回源域名不能指向域名本身或本配置生成的记录: %s", value)
		}
		return lower, nil
	}
	return "", fmt.Errorf("unsupported origin record type: %s", originType)
}

// extractBaseIntermediatePrefix extracts the base intermediate prefix by stripping
// any existing CNAME segments (such as "cloudflare-", "cf-", or custom target segments)
func extractBaseIntermediatePrefix(prefix string, extraSegs ...string) string {
	prefix = strings.TrimSpace(strings.ToLower(prefix))
	if prefix == "" {
		return "saas"
	}

	knownSegs := []string{"cloudflare-dl", "cloudflare", "cf"}
	for _, seg := range extraSegs {
		seg = strings.TrimSpace(strings.ToLower(seg))
		if seg != "" {
			knownSegs = append(knownSegs, seg)
		}
	}

	// Sort by length descending to match longer prefixes first (e.g. cloudflare-dl before cloudflare)
	sort.Slice(knownSegs, func(i, j int) bool {
		return len(knownSegs[i]) > len(knownSegs[j])
	})

	changed := true
	for changed {
		changed = false
		for _, seg := range knownSegs {
			target := seg + "-"
			if strings.HasPrefix(prefix, target) {
				prefix = strings.TrimPrefix(prefix, target)
				changed = true
				break
			}
		}
	}

	prefix = strings.Trim(prefix, "-")
	if prefix == "" {
		return "saas"
	}
	return prefix
}

// Create performs one-click CDN optimization
func (s *CFOptimizeService) Create(ctx context.Context, userID int64, accountID int64, req *models.CreateCFOptimizeRequest) (*models.CFOptimize, error) {
	// 1. Get account and verify ownership
	account, err := s.getAccount(userID, accountID)
	if err != nil {
		return nil, fmt.Errorf("account not found: %w", err)
	}
	if account.ProviderType != "cloudflare" {
		return nil, fmt.Errorf("account is not a Cloudflare provider (type: %s)", account.ProviderType)
	}

	apiToken := account.APIKey
	zoneName := strings.TrimSpace(req.ZoneName)
	hostname := strings.TrimSpace(req.Hostname)
	originIP := strings.TrimSpace(req.OriginIP)
	cnameTarget := strings.TrimSpace(req.CnameTarget)
	intermediatePrefix := strings.TrimSpace(req.IntermediatePrefix)

	originType, err := normalizeOriginType(req.OriginType)
	if err != nil {
		return nil, err
	}

	if cnameTarget == "" {
		cnameTarget = "cloudflare.468123.xyz"
	}

	cleanIntermediate := cleanSubdomain(intermediatePrefix, zoneName)
	cleanIntermediate = extractBaseIntermediatePrefix(cleanIntermediate, getCNAMESegment(cnameTarget))

	// 2. Find zone by name
	zone, err := s.client.GetZoneByName(ctx, apiToken, zoneName)
	if err != nil {
		return nil, fmt.Errorf("failed to find zone %s: %w", zoneName, err)
	}
	zoneID := zone.ID

	// 2b. Resolve external attachment: the business hostname may belong to a
	// zone on another provider account.
	var attach *attachZone
	var attachRecords []models.Record
	if req.AttachAccountID > 0 && strings.TrimSpace(req.AttachDomainID) != "" {
		candidate, err := s.loadAttachZone(userID, req.AttachAccountID, req.AttachDomainID, req.AttachDomainName)
		if err != nil {
			return nil, err
		}
		// Same account + same zone means the default in-zone mode.
		if candidate.account.ID == accountID && candidate.zoneName == strings.ToLower(zoneName) {
			attach = nil
		} else {
			attach = candidate
		}
	}

	attachAccountID := int64(0)
	attachDomainID := ""
	attachDomainName := ""
	if attach != nil {
		attachAccountID = attach.account.ID
		attachDomainID = attach.domainID
		attachDomainName = attach.zoneName
	}

	// 3. Build record names
	var customHostname, cnameRecordName, cleanHost string
	if attach != nil {
		customHostname, err = normalizeAttachHostname(hostname, attach.zoneName)
		if err != nil {
			return nil, err
		}
		cnameRecordName = customHostname
		cleanHost = sanitizeRecordLabel(customHostname)
	} else {
		cleanHost = cleanSubdomain(hostname, zoneName)
		if cleanHost == "" {
			cnameRecordName = zoneName
		} else {
			cnameRecordName = fmt.Sprintf("%s.%s", cleanHost, zoneName)
		}
		customHostname = cnameRecordName
	}

	originRecordName := "origin." + zoneName
	if cleanHost != "" {
		originRecordName = fmt.Sprintf("origin-%s.%s", cleanHost, zoneName)
	}
	intermediateRecordName := fmt.Sprintf("%s.%s", cleanIntermediate, zoneName)

	originIP, err = normalizeOriginValue(originType, originIP, zoneName, originRecordName, customHostname)
	if err != nil {
		return nil, err
	}

	// Fetch all existing records in the zone for smart reuse
	records, err := s.client.ListRecords(ctx, apiToken, zoneID)
	if err != nil {
		return nil, fmt.Errorf("failed to list DNS records: %w", err)
	}

	if attach != nil {
		attachRecords, err = attach.provider.ListRecords(ctx, attach.account.APIKey, attach.domainID)
		if err != nil {
			return nil, fmt.Errorf("读取外部域名 %s 的解析记录失败: %w", attach.zoneName, err)
		}
	}

	// 4. Create/Update origin record (proxied), type A / AAAA / CNAME
	var originRecordID string
	var createdOriginID string
	existingOrigin := findRecord(records, originRecordName, originType)
	if existingOrigin != nil {
		log.Printf("[CF Optimize] Updating existing origin %s record: %s -> %s", originType, originRecordName, originIP)
		updated, err := s.client.UpdateRecordWithProxied(ctx, apiToken, zoneID, existingOrigin.ID, originType, originRecordName, originIP, 1, true)
		if err != nil {
			return nil, fmt.Errorf("failed to update origin %s record: %w", originType, err)
		}
		originRecordID = updated.ID
	} else {
		log.Printf("[CF Optimize] Creating origin %s record: %s -> %s", originType, originRecordName, originIP)
		newRec, err := s.client.CreateRecordWithProxied(ctx, apiToken, zoneID, originType, originRecordName, originIP, 1, true)
		if err != nil {
			return nil, fmt.Errorf("failed to create origin %s record: %w", originType, err)
		}
		originRecordID = newRec.ID
		createdOriginID = newRec.ID
	}

	// 4b. Set the fallback origin for the zone to ensure custom hostnames can be verified
	log.Printf("[CF Optimize] Setting fallback origin for zone %s: %s", zoneID, originRecordName)
	if err := s.client.SetFallbackOrigin(ctx, apiToken, zoneID, originRecordName); err != nil {
		if createdOriginID != "" {
			_ = s.client.DeleteRecord(ctx, apiToken, zoneID, createdOriginID)
		}
		return nil, fmt.Errorf("failed to set fallback origin for zone: %w", err)
	}

	// 5. Create/Update intermediate CNAME record (gray cloud)
	var intermediateRecordID string
	var createdIntermediateID string
	existingIntermediate := findRecord(records, intermediateRecordName, "CNAME")
	if existingIntermediate != nil {
		log.Printf("[CF Optimize] Updating existing intermediate CNAME record: %s -> %s", intermediateRecordName, cnameTarget)
		updated, err := s.client.UpdateRecordWithProxied(ctx, apiToken, zoneID, existingIntermediate.ID, "CNAME", intermediateRecordName, cnameTarget, 1, false)
		if err != nil {
			if createdOriginID != "" {
				_ = s.client.DeleteRecord(ctx, apiToken, zoneID, createdOriginID)
			}
			return nil, fmt.Errorf("failed to update intermediate CNAME record: %w", err)
		}
		intermediateRecordID = updated.ID
	} else {
		log.Printf("[CF Optimize] Creating intermediate CNAME record: %s -> %s", intermediateRecordName, cnameTarget)
		newRec, err := s.client.CreateRecordWithProxied(ctx, apiToken, zoneID, "CNAME", intermediateRecordName, cnameTarget, 1, false)
		if err != nil {
			if createdOriginID != "" {
				_ = s.client.DeleteRecord(ctx, apiToken, zoneID, createdOriginID)
			}
			return nil, fmt.Errorf("failed to create intermediate CNAME record: %w", err)
		}
		intermediateRecordID = newRec.ID
		createdIntermediateID = newRec.ID
	}

	// 6. Create/Update business record pointing to the intermediate domain
	var cnameRecordID string
	var createdCnameID string
	var createdAttachIDs []string
	rollbackOriginAndIntermediate := func() {
		if createdOriginID != "" {
			_ = s.client.DeleteRecord(ctx, apiToken, zoneID, createdOriginID)
		}
		if createdIntermediateID != "" {
			_ = s.client.DeleteRecord(ctx, apiToken, zoneID, createdIntermediateID)
		}
		if attach != nil {
			attach.deleteRecords(ctx, createdAttachIDs)
		}
	}

	if attach != nil {
		log.Printf("[CF Optimize] Writing external business CNAME: %s -> %s (account %s, zone %s)",
			customHostname, intermediateRecordName, attach.account.Name, attach.zoneName)
		id, created, err := attach.ensureRecord(ctx, &attachRecords, customHostname, "CNAME", intermediateRecordName)
		if err != nil {
			rollbackOriginAndIntermediate()
			return nil, err
		}
		cnameRecordID = id
		if created {
			createdAttachIDs = append(createdAttachIDs, id)
		}
	} else {
		existingCname := findRecord(records, cnameRecordName, "CNAME")
		if existingCname != nil {
			log.Printf("[CF Optimize] Updating existing business CNAME record: %s -> %s", cnameRecordName, intermediateRecordName)
			updated, err := s.client.UpdateRecordWithProxied(ctx, apiToken, zoneID, existingCname.ID, "CNAME", cnameRecordName, intermediateRecordName, 1, false)
			if err != nil {
				rollbackOriginAndIntermediate()
				return nil, fmt.Errorf("failed to update business CNAME record: %w", err)
			}
			cnameRecordID = updated.ID
		} else {
			log.Printf("[CF Optimize] Creating business CNAME record: %s -> %s", cnameRecordName, intermediateRecordName)
			newRec, err := s.client.CreateRecordWithProxied(ctx, apiToken, zoneID, "CNAME", cnameRecordName, intermediateRecordName, 1, false)
			if err != nil {
				rollbackOriginAndIntermediate()
				return nil, fmt.Errorf("failed to create business CNAME record: %w", err)
			}
			cnameRecordID = newRec.ID
			createdCnameID = newRec.ID
		}
	}

	// 7. Create custom hostname
	log.Printf("[CF Optimize] Creating custom hostname: %s (origin: %s)", customHostname, originRecordName)
	ch, err := s.client.CreateCustomHostname(ctx, apiToken, zoneID, customHostname, originRecordName)
	if err != nil {
		// Rollback newly created records
		rollbackOriginAndIntermediate()
		if createdCnameID != "" {
			_ = s.client.DeleteRecord(ctx, apiToken, zoneID, createdCnameID)
		}
		errMsg := err.Error()
		if strings.Contains(errMsg, "403") || strings.Contains(errMsg, "Authentication error") {
			return nil, fmt.Errorf("custom hostname API 认证失败，请确保 API Token 具有「SSL 和证书」编辑权限，且账户已开通 Cloudflare for SaaS (Custom Hostnames): %w", err)
		}
		return nil, fmt.Errorf("failed to create custom hostname: %w", err)
	}
	customHostnameID := ch.ID
	status := ch.Status
	sslStatus := "pending"
	if ch.SSL != nil {
		sslStatus = ch.SSL.Status
	}

	// 8. Auto-create validation records. Records that belong to the external
	// zone are written through the attached provider, everything else stays in
	// the Cloudflare zone.
	var validationRecordIDs []string
	var attachValidationIDs []string

	writeValidationRecord := func(name, value, recType string) {
		name = strings.TrimSuffix(strings.TrimSpace(name), ".")
		value = strings.TrimSpace(value)
		if name == "" || value == "" {
			return
		}

		belongsToAttach := attach != nil &&
			(name == attach.zoneName || strings.HasSuffix(strings.ToLower(name), "."+attach.zoneName))
		if belongsToAttach {
			log.Printf("[CF Optimize] Writing external validation %s: %s", recType, name)
			id, created, err := attach.ensureRecord(ctx, &attachRecords, name, recType, value)
			if err != nil {
				log.Printf("[CF Optimize] Failed to write external validation record %s: %v", name, err)
				return
			}
			attachValidationIDs = append(attachValidationIDs, id)
			if created {
				createdAttachIDs = append(createdAttachIDs, id)
			}
			return
		}

		existingRec := findRecord(records, name, recType)
		var recID string
		if existingRec != nil {
			log.Printf("[CF Optimize] Updating existing %s record: %s", recType, name)
			updated, err := s.client.UpdateRecordWithProxied(ctx, apiToken, zoneID, existingRec.ID, recType, name, value, 1, false)
			if err == nil {
				recID = updated.ID
			}
		} else {
			log.Printf("[CF Optimize] Creating %s record: %s", recType, name)
			newRec, err := s.client.CreateRecordWithProxied(ctx, apiToken, zoneID, recType, name, value, 1, false)
			if err == nil {
				recID = newRec.ID
			}
		}
		if recID != "" {
			validationRecordIDs = append(validationRecordIDs, recID)
		}
	}

	// Ownership validation record (TXT or CNAME)
	if ch.OwnershipVerification != nil && ch.OwnershipVerification.Status != "active" && ch.OwnershipVerification.Status != "verified" {
		recType := "TXT"
		if strings.ToLower(ch.OwnershipVerification.Type) == "cname" {
			recType = "CNAME"
		}
		writeValidationRecord(ch.OwnershipVerification.Name, ch.OwnershipVerification.Value, recType)
	}

	// SSL Validation records (e.g. DCV delegation CNAME or TXT)
	if ch.SSL != nil && len(ch.SSL.ValidationRecords) > 0 {
		for _, v := range ch.SSL.ValidationRecords {
			if v.Status == "active" || v.Status == "verified" {
				continue
			}
			recType := "TXT"
			if strings.Contains(v.TxtValue, "dcv.cloudflare.com") {
				recType = "CNAME"
			}
			writeValidationRecord(v.TxtName, v.TxtValue, recType)
		}
	}

	validationRecordIDsJoined := strings.Join(validationRecordIDs, ",")
	attachValidationIDsJoined := strings.Join(attachValidationIDs, ",")

	// 9. Save to database
	now := time.Now()
	result, err := database.DB.Exec(
		`INSERT INTO cf_optimize
			(user_id, account_id, zone_id, zone_name, origin_ip, origin_type, origin_record_name, origin_record_id,
			 cname_target, cname_record_name, cname_record_id, custom_hostname, custom_hostname_id,
			status, ssl_status, intermediate_record_name, intermediate_record_id, validation_record_ids,
			attach_account_id, attach_domain_id, attach_domain_name, attach_validation_record_ids,
			created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		userID, accountID, zoneID, zoneName, originIP, originType, originRecordName, originRecordID,
		cnameTarget, cnameRecordName, cnameRecordID, customHostname, customHostnameID,
		status, sslStatus, intermediateRecordName, intermediateRecordID, validationRecordIDsJoined,
		attachAccountID, attachDomainID, attachDomainName, attachValidationIDsJoined,
		now, now,
	)
	if err != nil {
		// Cleanup created validation records
		for _, rID := range validationRecordIDs {
			_ = s.client.DeleteRecord(ctx, apiToken, zoneID, rID)
		}
		// Rollback other newly created records
		if createdOriginID != "" {
			_ = s.client.DeleteRecord(ctx, apiToken, zoneID, createdOriginID)
		}
		if createdIntermediateID != "" {
			_ = s.client.DeleteRecord(ctx, apiToken, zoneID, createdIntermediateID)
		}
		if createdCnameID != "" {
			_ = s.client.DeleteRecord(ctx, apiToken, zoneID, createdCnameID)
		}
		if attach != nil {
			attach.deleteRecords(ctx, createdAttachIDs)
		}
		// Delete custom hostname
		_ = s.client.DeleteCustomHostname(ctx, apiToken, zoneID, customHostnameID)

		return nil, fmt.Errorf("failed to save config to database: %w", err)
	}

	id, _ := result.LastInsertId()
	return &models.CFOptimize{
		ID:                        id,
		UserID:                    userID,
		AccountID:                 accountID,
		ZoneID:                    zoneID,
		ZoneName:                  zoneName,
		OriginIP:                  originIP,
		OriginType:                originType,
		OriginRecordName:          originRecordName,
		OriginRecordID:            originRecordID,
		CnameTarget:               cnameTarget,
		CnameRecordName:           cnameRecordName,
		CnameRecordID:             cnameRecordID,
		CustomHostname:            customHostname,
		CustomHostnameID:          customHostnameID,
		Status:                    status,
		SSLStatus:                 sslStatus,
		IntermediateRecordName:    intermediateRecordName,
		IntermediateRecordID:      intermediateRecordID,
		ValidationRecordIDs:       validationRecordIDsJoined,
		AttachAccountID:           attachAccountID,
		AttachDomainID:            attachDomainID,
		AttachDomainName:          attachDomainName,
		AttachValidationRecordIDs: attachValidationIDsJoined,
		CreatedAt:                 now,
		UpdatedAt:                 now,
	}, nil
}

// List returns all CF optimize configs for a user
func (s *CFOptimizeService) List(userID int64) ([]models.CFOptimize, error) {
	rows, err := database.DB.Query(
		`SELECT id, user_id, account_id, zone_id, zone_name, origin_ip, COALESCE(origin_type, 'A'), origin_record_name, origin_record_id,
		        cname_target, cname_record_name, cname_record_id, custom_hostname, custom_hostname_id,
		        status, ssl_status, intermediate_record_name, intermediate_record_id, validation_record_ids,
		        attach_account_id, attach_domain_id, attach_domain_name, attach_validation_record_ids,
		        created_at, updated_at
		 FROM cf_optimize WHERE user_id = ? ORDER BY created_at DESC`, userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var configs []models.CFOptimize
	for rows.Next() {
		var c models.CFOptimize
		if err := rows.Scan(
			&c.ID, &c.UserID, &c.AccountID, &c.ZoneID, &c.ZoneName, &c.OriginIP, &c.OriginType,
			&c.OriginRecordName, &c.OriginRecordID, &c.CnameTarget, &c.CnameRecordName,
			&c.CnameRecordID, &c.CustomHostname, &c.CustomHostnameID,
			&c.Status, &c.SSLStatus, &c.IntermediateRecordName, &c.IntermediateRecordID, &c.ValidationRecordIDs,
			&c.AttachAccountID, &c.AttachDomainID, &c.AttachDomainName, &c.AttachValidationRecordIDs,
			&c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, err
		}
		configs = append(configs, c)
	}
	return configs, nil
}

// Refresh updates the status of a custom hostname from Cloudflare
func (s *CFOptimizeService) Refresh(ctx context.Context, userID, configID int64) (*models.CFOptimize, error) {
	// Get config
	config, err := s.get(userID, configID)
	if err != nil {
		return nil, fmt.Errorf("config not found: %w", err)
	}

	// Get account API key
	account, err := s.getAccount(userID, config.AccountID)
	if err != nil {
		return nil, fmt.Errorf("account not found: %w", err)
	}

	// Query Cloudflare for current status
	ch, err := s.client.GetCustomHostname(ctx, account.APIKey, config.ZoneID, config.CustomHostnameID)
	if err != nil {
		return nil, fmt.Errorf("failed to get custom hostname status: %w", err)
	}

	// Self-healing: if custom hostname is pending, ensure the fallback origin is set on the zone.
	// This resolves the "zone does not have a fallback origin set" validation blockage.
	if ch.Status == "pending" {
		log.Printf("[CF Optimize] Custom hostname %s is pending. Setting fallback origin self-healing to: %s", config.CustomHostname, config.OriginRecordName)
		_ = s.client.SetFallbackOrigin(ctx, account.APIKey, config.ZoneID, config.OriginRecordName)
		// Re-query status immediately to get updated status and clear verification errors
		if updatedCh, err := s.client.GetCustomHostname(ctx, account.APIKey, config.ZoneID, config.CustomHostnameID); err == nil {
			ch = updatedCh
		}
	}

	// Update local status
	status := ch.Status
	sslStatus := "pending"
	if ch.SSL != nil {
		sslStatus = ch.SSL.Status
	}

	now := time.Now()
	_, err = database.DB.Exec(
		"UPDATE cf_optimize SET status = ?, ssl_status = ?, updated_at = ? WHERE id = ?",
		status, sslStatus, now, configID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to update status: %w", err)
	}

	config.Status = status
	config.SSLStatus = sslStatus
	config.UpdatedAt = now
	return config, nil
}

// Delete removes a CF optimize config and optionally cleans up DNS records
func (s *CFOptimizeService) Delete(ctx context.Context, userID, configID int64, cleanup bool) error {
	config, err := s.get(userID, configID)
	if err != nil {
		return fmt.Errorf("config not found: %w", err)
	}

	if cleanup {
		account, err := s.getAccount(userID, config.AccountID)
		if err == nil {
			apiToken := account.APIKey

			// External attachments are cleaned up first: they may live on another provider.
			var attach *attachZone
			if config.IsExternal() {
				z, err := s.loadAttachZone(userID, config.AttachAccountID, config.AttachDomainID, config.AttachDomainName)
				if err != nil {
					log.Printf("[CF Optimize] Skipping external cleanup (%s): %v", config.AttachDomainName, err)
				} else {
					attach = z
				}
			}

			// 1. Delete business CNAME record
			if config.CnameRecordID != "" {
				if attach != nil {
					attach.deleteRecords(ctx, []string{config.CnameRecordID})
				} else {
					_ = s.client.DeleteRecord(ctx, apiToken, config.ZoneID, config.CnameRecordID)
				}
			}

			// 2. Delete auto-created validation records (both zones)
			if attach != nil && config.AttachValidationRecordIDs != "" {
				attach.deleteRecords(ctx, strings.Split(config.AttachValidationRecordIDs, ","))
			}
			if config.ValidationRecordIDs != "" {
				vIDs := strings.Split(config.ValidationRecordIDs, ",")
				for _, rID := range vIDs {
					rID = strings.TrimSpace(rID)
					if rID != "" {
						_ = s.client.DeleteRecord(ctx, apiToken, config.ZoneID, rID)
					}
				}
			}

			// 3. Reference count check for SaaS custom hostname
			if config.CustomHostnameID != "" {
				var count int
				err := database.DB.QueryRow(
					"SELECT COUNT(*) FROM cf_optimize WHERE custom_hostname_id = ? AND id != ?",
					config.CustomHostnameID, configID,
				).Scan(&count)
				if err == nil && count == 0 {
					log.Printf("[CF Optimize] Cleaning up unused SaaS custom hostname: %s", config.CustomHostname)
					_ = s.client.DeleteCustomHostname(ctx, apiToken, config.ZoneID, config.CustomHostnameID)
				}
			}

			// 4. Reference count check for intermediate gateway CNAME record
			if config.IntermediateRecordID != "" {
				var count int
				err := database.DB.QueryRow(
					"SELECT COUNT(*) FROM cf_optimize WHERE zone_id = ? AND id != ? AND intermediate_record_id = ?",
					config.ZoneID, configID, config.IntermediateRecordID,
				).Scan(&count)
				if err == nil && count == 0 {
					log.Printf("[CF Optimize] Cleaning up unused intermediate CNAME record: %s", config.IntermediateRecordName)
					_ = s.client.DeleteRecord(ctx, apiToken, config.ZoneID, config.IntermediateRecordID)
				}
			}

			// 5. Reference count check for origin A record
			if config.OriginRecordID != "" {
				var count int
				err := database.DB.QueryRow(
					"SELECT COUNT(*) FROM cf_optimize WHERE zone_id = ? AND id != ? AND origin_record_id = ?",
					config.ZoneID, configID, config.OriginRecordID,
				).Scan(&count)
				if err == nil && count == 0 {
					log.Printf("[CF Optimize] Cleaning up unused origin A record: %s. Clearing fallback origin first.", config.OriginRecordName)
					_ = s.client.DeleteFallbackOrigin(ctx, apiToken, config.ZoneID)
					time.Sleep(2 * time.Second)
					_ = s.client.DeleteRecord(ctx, apiToken, config.ZoneID, config.OriginRecordID)
				}
			}
		}
	}

	_, err = database.DB.Exec("DELETE FROM cf_optimize WHERE id = ? AND user_id = ?", configID, userID)
	return err
}

// get retrieves a single config by ID with ownership check
func (s *CFOptimizeService) get(userID, configID int64) (*models.CFOptimize, error) {
	var c models.CFOptimize
	err := database.DB.QueryRow(
		`SELECT id, user_id, account_id, zone_id, zone_name, origin_ip, COALESCE(origin_type, 'A'), origin_record_name, origin_record_id,
		        cname_target, cname_record_name, cname_record_id, custom_hostname, custom_hostname_id,
		        status, ssl_status, intermediate_record_name, intermediate_record_id, validation_record_ids,
		        attach_account_id, attach_domain_id, attach_domain_name, attach_validation_record_ids,
		        created_at, updated_at
		 FROM cf_optimize WHERE id = ? AND user_id = ?`, configID, userID,
	).Scan(
		&c.ID, &c.UserID, &c.AccountID, &c.ZoneID, &c.ZoneName, &c.OriginIP, &c.OriginType,
		&c.OriginRecordName, &c.OriginRecordID, &c.CnameTarget, &c.CnameRecordName,
		&c.CnameRecordID, &c.CustomHostname, &c.CustomHostnameID,
		&c.Status, &c.SSLStatus, &c.IntermediateRecordName, &c.IntermediateRecordID, &c.ValidationRecordIDs,
		&c.AttachAccountID, &c.AttachDomainID, &c.AttachDomainName, &c.AttachValidationRecordIDs,
		&c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("config not found")
		}
		return nil, err
	}
	return &c, nil
}

// getAccount retrieves an account by ID with ownership check
func (s *CFOptimizeService) getAccount(userID, accountID int64) (*models.Account, error) {
	var a models.Account
	err := database.DB.QueryRow(
		"SELECT id, user_id, name, provider_type, api_key, created_at, updated_at FROM accounts WHERE id = ? AND user_id = ?",
		accountID, userID,
	).Scan(&a.ID, &a.UserID, &a.Name, &a.ProviderType, &a.APIKey, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// Update updates a CDN optimization configuration
func (s *CFOptimizeService) Update(ctx context.Context, userID, configID int64, req *models.UpdateCFOptimizeRequest) (*models.CFOptimize, error) {
	// 1. Get existing config
	config, err := s.get(userID, configID)
	if err != nil {
		return nil, fmt.Errorf("config not found: %w", err)
	}

	// 2. Get account and verify ownership
	account, err := s.getAccount(userID, config.AccountID)
	if err != nil {
		return nil, fmt.Errorf("account not found: %w", err)
	}
	apiToken := account.APIKey
	zoneID := config.ZoneID
	zoneName := config.ZoneName

	// Normalize inputs
	originIP := strings.TrimSpace(req.OriginIP)
	originType := config.OriginType
	if strings.TrimSpace(req.OriginType) != "" {
		originType = req.OriginType
	}
	originType, err = normalizeOriginType(originType)
	if err != nil {
		return nil, err
	}
	cnameTarget := strings.TrimSpace(req.CnameTarget)
	if cnameTarget == "" {
		cnameTarget = "cloudflare.468123.xyz"
	}
	intermediatePrefix := strings.TrimSpace(req.IntermediatePrefix)

	cleanIntermediate := cleanSubdomain(intermediatePrefix, zoneName)
	var cleanHost string
	if config.IsExternal() {
		// The external hostname lives outside the SaaS zone, so derive a stable
		// label instead of stripping a suffix that is not there.
		cleanHost = sanitizeRecordLabel(config.CustomHostname)
	} else {
		cleanHost = cleanSubdomain(config.CustomHostname, zoneName)
	}
	originRecordName := "origin." + zoneName
	if cleanHost != "" {
		originRecordName = fmt.Sprintf("origin-%s.%s", cleanHost, zoneName)
	}

	originIP, err = normalizeOriginValue(originType, originIP, zoneName, originRecordName, config.CustomHostname)
	if err != nil {
		return nil, err
	}

	oldCnameSeg := getCNAMESegment(config.CnameTarget)
	newCnameSeg := getCNAMESegment(cnameTarget)

	cleanIntermediate = extractBaseIntermediatePrefix(cleanIntermediate, oldCnameSeg, newCnameSeg)
	intermediateRecordName := fmt.Sprintf("%s.%s", cleanIntermediate, zoneName)

	// Fetch all existing records in the zone for smart reuse/updating
	records, err := s.client.ListRecords(ctx, apiToken, zoneID)
	if err != nil {
		return nil, fmt.Errorf("failed to list DNS records: %w", err)
	}

	// 3. Update origin record if type, value or record name changed
	originRecordID := config.OriginRecordID
	originNameChanged := (originRecordName != config.OriginRecordName)
	originTypeChanged := (originType != strings.ToUpper(strings.TrimSpace(config.OriginType)))
	originIPChanged := (originIP != config.OriginIP)

	if originNameChanged || originTypeChanged || originIPChanged {
		log.Printf("[CF Optimize] Origin record changed. Type: %s -> %s, Value: %s -> %s, Name: %s -> %s",
			config.OriginType, originType, config.OriginIP, originIP, config.OriginRecordName, originRecordName)

		if originNameChanged || originTypeChanged {
			// 记录名或类型变化时旧记录无法复用（Cloudflare 记录类型不可变更），删除后重建
			if config.OriginRecordID != "" {
				var count int
				err := database.DB.QueryRow(
					"SELECT COUNT(*) FROM cf_optimize WHERE zone_id = ? AND id != ? AND origin_record_id = ?",
					zoneID, configID, config.OriginRecordID,
				).Scan(&count)
				if err == nil && count == 0 {
					log.Printf("[CF Optimize] Cleaning up old unused origin record: %s. Clearing fallback origin first.", config.OriginRecordName)
					_ = s.client.DeleteFallbackOrigin(ctx, apiToken, zoneID)
					time.Sleep(2 * time.Second)
					_ = s.client.DeleteRecord(ctx, apiToken, zoneID, config.OriginRecordID)
				}
			}

			// Create new origin record
			newRec, err := s.client.CreateRecordWithProxied(ctx, apiToken, zoneID, originType, originRecordName, originIP, 1, true)
			if err != nil {
				return nil, fmt.Errorf("failed to create new origin %s record: %w", originType, err)
			}
			originRecordID = newRec.ID
		} else {
			// Name and type are same, value changed. Update it.
			if originRecordID != "" {
				_, err = s.client.UpdateRecordWithProxied(ctx, apiToken, zoneID, originRecordID, originType, originRecordName, originIP, 1, true)
				if err != nil {
					return nil, fmt.Errorf("failed to update origin %s record: %w", originType, err)
				}
			} else {
				newRec, err := s.client.CreateRecordWithProxied(ctx, apiToken, zoneID, originType, originRecordName, originIP, 1, true)
				if err != nil {
					return nil, fmt.Errorf("failed to create origin %s record: %w", originType, err)
				}
				originRecordID = newRec.ID
			}
		}

		// Also ensure Fallback Origin is set to the new origin record name
		_ = s.client.SetFallbackOrigin(ctx, apiToken, zoneID, originRecordName)
	}

	// 4. Update intermediate CNAME record
	intermediateRecordID := config.IntermediateRecordID
	intermediateChanged := (intermediateRecordName != config.IntermediateRecordName)
	targetChanged := (cnameTarget != config.CnameTarget)
	syncSharedIntermediateTargetID := ""

	if intermediateChanged || targetChanged {
		if intermediateChanged {
			// Prefix changed: we must handle references of the old intermediate CNAME record
			if config.IntermediateRecordID != "" {
				var count int
				err := database.DB.QueryRow(
					"SELECT COUNT(*) FROM cf_optimize WHERE zone_id = ? AND id != ? AND intermediate_record_id = ?",
					zoneID, configID, config.IntermediateRecordID,
				).Scan(&count)
				if err == nil && count == 0 {
					log.Printf("[CF Optimize] Cleaning up old unused intermediate CNAME record: %s", config.IntermediateRecordName)
					_ = s.client.DeleteRecord(ctx, apiToken, zoneID, config.IntermediateRecordID)
				}
			}

			// Create or find the new intermediate CNAME record
			existingNewInter := findRecord(records, intermediateRecordName, "CNAME")
			if existingNewInter != nil {
				log.Printf("[CF Optimize] Reusing existing CNAME record for new intermediate prefix: %s", intermediateRecordName)
				if existingNewInter.Content != cnameTarget {
					updated, err := s.client.UpdateRecordWithProxied(ctx, apiToken, zoneID, existingNewInter.ID, "CNAME", intermediateRecordName, cnameTarget, 1, false)
					if err != nil {
						return nil, fmt.Errorf("failed to update intermediate CNAME record: %w", err)
					}
					intermediateRecordID = updated.ID
					syncSharedIntermediateTargetID = updated.ID
				} else {
					intermediateRecordID = existingNewInter.ID
					syncSharedIntermediateTargetID = existingNewInter.ID
				}
			} else {
				log.Printf("[CF Optimize] Creating new intermediate CNAME record: %s -> %s", intermediateRecordName, cnameTarget)
				newRec, err := s.client.CreateRecordWithProxied(ctx, apiToken, zoneID, "CNAME", intermediateRecordName, cnameTarget, 1, false)
				if err != nil {
					return nil, fmt.Errorf("failed to create intermediate CNAME record: %w", err)
				}
				intermediateRecordID = newRec.ID
			}
		} else {
			// Prefix is same, but target changed. Just update the existing CNAME record content.
			if intermediateRecordID != "" {
				log.Printf("[CF Optimize] CNAME target changed from %s to %s. Updating intermediate record.", config.CnameTarget, cnameTarget)
				_, err = s.client.UpdateRecordWithProxied(ctx, apiToken, zoneID, intermediateRecordID, "CNAME", intermediateRecordName, cnameTarget, 1, false)
				if err != nil {
					return nil, fmt.Errorf("failed to update intermediate CNAME record: %w", err)
				}
				syncSharedIntermediateTargetID = intermediateRecordID
			}
		}
	}

	// 5. Update business CNAME record to point to the new intermediate record if it changed
	cnameRecordID := config.CnameRecordID
	if intermediateChanged && cnameRecordID != "" {
		log.Printf("[CF Optimize] Intermediate prefix changed. Updating business CNAME to point to: %s", intermediateRecordName)
		if config.IsExternal() {
			attach, err := s.loadAttachZone(userID, config.AttachAccountID, config.AttachDomainID, config.AttachDomainName)
			if err != nil {
				return nil, err
			}
			attachRecords, err := attach.provider.ListRecords(ctx, attach.account.APIKey, attach.domainID)
			if err != nil {
				return nil, fmt.Errorf("读取外部域名 %s 的解析记录失败: %w", attach.zoneName, err)
			}
			if _, _, err := attach.ensureRecord(ctx, &attachRecords, config.CnameRecordName, "CNAME", intermediateRecordName); err != nil {
				return nil, fmt.Errorf("failed to update external business CNAME record: %w", err)
			}
		} else {
			_, err = s.client.UpdateRecordWithProxied(ctx, apiToken, zoneID, cnameRecordID, "CNAME", config.CnameRecordName, intermediateRecordName, 1, false)
			if err != nil {
				return nil, fmt.Errorf("failed to update business CNAME record: %w", err)
			}
		}
	}

	// 6. Save changes to DB
	now := time.Now()
	if syncSharedIntermediateTargetID != "" {
		_, err = database.DB.Exec(
			`UPDATE cf_optimize SET cname_target = ?, updated_at = ?
			 WHERE zone_id = ? AND intermediate_record_id = ? AND id != ?`,
			cnameTarget, now, zoneID, syncSharedIntermediateTargetID, configID,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to sync shared intermediate CNAME target: %w", err)
		}
	}

	_, err = database.DB.Exec(
		`UPDATE cf_optimize 
		 SET origin_ip = ?, origin_type = ?, origin_record_name = ?, origin_record_id = ?, cname_target = ?, 
		     intermediate_record_name = ?, intermediate_record_id = ?, updated_at = ? 
		 WHERE id = ? AND user_id = ?`,
		originIP, originType, originRecordName, originRecordID, cnameTarget,
		intermediateRecordName, intermediateRecordID, now,
		configID, userID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to update database: %w", err)
	}

	// Return updated config
	return s.get(userID, configID)
}
