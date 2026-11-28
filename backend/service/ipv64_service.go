package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"dns-mng/models"
	"dns-mng/provider/cloudflare"
	"dns-mng/provider/ipv64"
)

// IPv64DefaultZones is the built-in free-suffix list offered by IPv64.net and
// used as the default seed for the suffix settings page. Runtime validation
// reads the per-user configuration instead, so users may add or remove
// suffixes and toggle their Cloudflare delegation capability.
var IPv64DefaultZones = []string{
	"ipv64.net", "ipv64.de", "any64.de", "api64.de", "dns64.de",
	"dyndns64.de", "dynipv6.de", "eth64.de", "home64.de", "iot64.de",
	"lan64.de", "nas64.de", "root64.de", "route64.de", "srv64.de",
	"tcp64.de", "udp64.de", "vpn64.de", "wan64.de",
}

var ipv64NamePattern = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{1,62}[a-z0-9])$`)

// IPv64Service provides IPv64-specific operations (account usage, domain
// registration/deletion, resolution ownership, Cloudflare delegation) that are
// not part of the generic DNSProvider interface.
type IPv64Service struct {
	accountService     *AccountService
	domainCacheService *DomainCacheService
	zoneService        *ProviderZoneService
	client             *ipv64.V2Client
}

func NewIPv64Service(accountService *AccountService, domainCacheService *DomainCacheService, zoneService *ProviderZoneService) *IPv64Service {
	return &IPv64Service{
		accountService:     accountService,
		domainCacheService: domainCacheService,
		zoneService:        zoneService,
		client:             ipv64.NewV2Client(),
	}
}

// ListAccounts returns all IPv64 accounts for the user.
func (s *IPv64Service) ListAccounts(userID int64) ([]models.Account, error) {
	accounts, err := s.accountService.List(userID)
	if err != nil {
		return nil, err
	}
	var result []models.Account
	for _, acc := range accounts {
		if acc.ProviderType == "ipv64" {
			result = append(result, acc)
		}
	}
	return result, nil
}

// getAccount fetches the account and verifies it is an IPv64 account.
func (s *IPv64Service) getAccount(userID, accountID int64) (*models.Account, error) {
	account, err := s.accountService.Get(userID, accountID)
	if err != nil {
		return nil, fmt.Errorf("account not found: %w", err)
	}
	if account.ProviderType != "ipv64" {
		return nil, fmt.Errorf("account %d is not an IPv64 account", accountID)
	}
	return account, nil
}

// GetAccountInfo returns the plan and usage information for an IPv64 account.
func (s *IPv64Service) GetAccountInfo(ctx context.Context, userID, accountID int64) (*models.IPv64AccountInfo, error) {
	account, err := s.getAccount(userID, accountID)
	if err != nil {
		return nil, err
	}
	me, err := s.client.GetMe(ctx, account.APIKey)
	if err != nil {
		return nil, err
	}

	info := &models.IPv64AccountInfo{
		Plan:            me.Plan.Name,
		DomainsUsed:     me.Usage.DynDNSDomains.Used,
		DomainsLimit:    me.Usage.DynDNSDomains.Limit,
		Updates24hUsed:  me.Usage.DynDNSUpdates24h.Used,
		Updates24hLimit: me.Usage.DynDNSUpdates24h.Limit,
		OwnDomainsUsed:  me.Usage.OwnDomains.Used,
		OwnDomainsLimit: me.Usage.OwnDomains.Limit,
	}
	if me.Plan.ValidUntil != nil {
		info.PlanValidUntil = *me.Plan.ValidUntil
	}
	return info, nil
}

// ListDomains returns the account's domains together with the cached
// resolution-ownership flag.
func (s *IPv64Service) ListDomains(ctx context.Context, userID, accountID int64) ([]models.IPv64Domain, error) {
	account, err := s.getAccount(userID, accountID)
	if err != nil {
		return nil, err
	}
	domains, err := s.client.ListDomains(ctx, account.APIKey)
	if err != nil {
		return nil, err
	}

	cacheFlags := make(map[string]bool)
	if s.domainCacheService != nil {
		if caches, err := s.domainCacheService.GetCacheByUser(userID); err == nil {
			for _, c := range caches {
				if c.AccountID == accountID {
					cacheFlags[c.DomainID] = c.UsesDNSHEDNS
				}
			}
		}
	}

	result := make([]models.IPv64Domain, 0, len(domains))
	for _, d := range domains {
		uses := true
		if v, ok := cacheFlags[d.Name]; ok {
			uses = v
		}
		item := models.IPv64Domain{
			Name:            d.Name,
			Kind:            d.Kind,
			Zone:            d.Zone,
			Wildcard:        d.Wildcard,
			Active:          d.Active,
			UpdateCount:     d.UpdateCount,
			UsesProviderDNS: &uses,
		}
		if d.CreatedAt != nil {
			item.CreatedAt = *d.CreatedAt
		}
		if d.UpdatedAt != nil {
			item.UpdatedAt = *d.UpdatedAt
		}
		result = append(result, item)
	}
	return result, nil
}

// CreateDomain registers a new DynDNS domain (name.zone).
func (s *IPv64Service) CreateDomain(ctx context.Context, userID, accountID int64, name, zone string) (*models.IPv64Domain, error) {
	account, err := s.getAccount(userID, accountID)
	if err != nil {
		return nil, err
	}

	name = strings.ToLower(strings.TrimSpace(name))
	zone = strings.ToLower(strings.TrimSpace(zone))
	if !ipv64NamePattern.MatchString(name) {
		return nil, fmt.Errorf("invalid domain name: 3-64 lowercase letters, digits or hyphens (no leading/trailing hyphen)")
	}
	if s.zoneService != nil {
		allowed, err := s.zoneService.IsAllowedZone(userID, "ipv64", zone)
		if err != nil {
			return nil, err
		}
		if !allowed {
			return nil, newZoneConfigError("unsupported IPv64 zone %s, add it in suffix settings first", zone)
		}
	} else if !isIPv64DefaultZone(zone) {
		return nil, fmt.Errorf("unsupported IPv64 zone: %s", zone)
	}

	fullName := name + "." + zone
	detail, err := s.client.CreateDomain(ctx, account.APIKey, fullName)
	if err != nil {
		return nil, err
	}

	// Create the cache entry immediately so the new domain shows up in the
	// "All Domains" list without waiting for the next refresh.
	if s.domainCacheService != nil {
		if _, err := s.domainCacheService.UpsertCache(userID, accountID, fullName, fullName, &models.UpdateDomainCacheRequest{}); err != nil {
			return nil, fmt.Errorf("domain created but cache update failed: %w", err)
		}
	}

	uses := true
	item := &models.IPv64Domain{
		Name:            fullName,
		Kind:            detail.Kind,
		Zone:            detail.Zone,
		Wildcard:        detail.Wildcard,
		Active:          detail.Active,
		UpdateCount:     detail.UpdateCount,
		UsesProviderDNS: &uses,
	}
	if detail.CreatedAt != nil {
		item.CreatedAt = *detail.CreatedAt
	}
	if detail.UpdatedAt != nil {
		item.UpdatedAt = *detail.UpdatedAt
	}
	return item, nil
}

// DeleteDomain deletes an IPv64 domain and soft-deletes its cache entry.
func (s *IPv64Service) DeleteDomain(ctx context.Context, userID, accountID int64, domainName string) error {
	account, err := s.getAccount(userID, accountID)
	if err != nil {
		return err
	}
	if domainName == "" {
		return fmt.Errorf("invalid domain name")
	}
	if err := s.client.DeleteDomain(ctx, account.APIKey, domainName); err != nil {
		return err
	}
	if s.domainCacheService != nil {
		_ = s.domainCacheService.DeleteCache(userID, accountID, domainName)
	}
	return nil
}

// SetDomainResolution updates whether the domain still uses IPv64's own DNS.
func (s *IPv64Service) SetDomainResolution(userID, accountID int64, domainName string, usesProviderDNS bool) error {
	if _, err := s.getAccount(userID, accountID); err != nil {
		return err
	}
	if domainName == "" {
		return fmt.Errorf("invalid domain name")
	}
	_, err := s.domainCacheService.UpsertCache(userID, accountID, domainName, domainName, &models.UpdateDomainCacheRequest{
		UsesDNSHEDNS: &usesProviderDNS,
	})
	return err
}

// ResolveToCloudflare delegates an IPv64 domain to Cloudflare by replacing the
// domain's apex NS records with the nameservers assigned to a Cloudflare zone.
func (s *IPv64Service) ResolveToCloudflare(ctx context.Context, userID, ipv64AccountID int64, domainName string, cfAccountID int64) (*models.ResolveToCloudflareResult, error) {
	account, err := s.getAccount(userID, ipv64AccountID)
	if err != nil {
		return nil, err
	}
	if domainName == "" {
		return nil, fmt.Errorf("invalid domain name")
	}

	detail, err := s.client.GetDomain(ctx, account.APIKey, domainName)
	if err != nil {
		return nil, fmt.Errorf("get domain: %w", err)
	}

	// Reject suffixes that are not configured to support Cloudflare delegation
	// before creating any Cloudflare zone or DNS record.
	zoneName := strings.ToLower(strings.TrimSpace(detail.Zone))
	if zoneName == "" && s.zoneService != nil {
		if zone, ok, err := s.zoneService.FindZoneForDomain(userID, "ipv64", domainName); err == nil && ok {
			zoneName = zone
		}
	}
	if zoneName == "" {
		return nil, fmt.Errorf("could not determine IPv64 zone for %s", domainName)
	}
	if s.zoneService != nil {
		supported, err := s.zoneService.SupportsCloudflare(userID, "ipv64", zoneName)
		if err != nil {
			return nil, err
		}
		if !supported {
			return nil, newZoneConfigError("suffix %s is not configured to support Cloudflare delegation", zoneName)
		}
	}

	// 1. Cloudflare account and zone
	cfAccount, err := s.accountService.Get(userID, cfAccountID)
	if err != nil {
		return nil, fmt.Errorf("cloudflare account not found: %w", err)
	}
	if cfAccount.ProviderType != "cloudflare" {
		return nil, fmt.Errorf("account %d is not a Cloudflare account", cfAccountID)
	}
	cfClient := cloudflare.NewClient()

	cfAccountIDStr, err := cfClient.GetAccountID(ctx, cfAccount.APIKey)
	if err != nil {
		return nil, fmt.Errorf("get cloudflare account id: %w", err)
	}

	zone, err := cfClient.GetZoneByName(ctx, cfAccount.APIKey, domainName)
	if err != nil {
		// Zone not found, create a new one.
		zone, err = cfClient.CreateZone(ctx, cfAccount.APIKey, cfAccountIDStr, domainName)
		if err != nil {
			return nil, fmt.Errorf("create cloudflare zone: %w", err)
		}
	}
	if len(zone.NameServers) == 0 {
		return nil, fmt.Errorf("cloudflare zone %s has no nameservers assigned", domainName)
	}

	// 2. Create the new NS records first (safer than deleting first).
	newNSSet := make(map[string]bool, len(zone.NameServers))
	for _, ns := range zone.NameServers {
		newNSSet[strings.ToLower(ns)] = true
	}
	existingNSSet := make(map[string]bool)
	for _, r := range detail.Records {
		if strings.EqualFold(r.Type, "NS") && r.Prefix == "" {
			existingNSSet[strings.ToLower(r.Content)] = true
		}
	}
	createdNSSet := make([]string, 0, len(zone.NameServers))
	for _, ns := range zone.NameServers {
		if existingNSSet[strings.ToLower(ns)] {
			continue
		}
		if err := s.client.CreateRecord(ctx, account.APIKey, domainName, "NS", "", ns); err != nil {
			// Roll back NS records created by this attempt so a partial failure
			// does not leave the domain with a half-applied delegation.
			for _, createdNS := range createdNSSet {
				_ = s.client.DeleteRecord(ctx, account.APIKey, domainName, "NS", "", createdNS)
			}
			return nil, fmt.Errorf("create NS record %s: %w", ns, err)
		}
		createdNSSet = append(createdNSSet, ns)
	}

	// 3. Delete apex NS records that are not part of the new set.
	for _, r := range detail.Records {
		if !strings.EqualFold(r.Type, "NS") || r.Prefix != "" {
			continue
		}
		if newNSSet[strings.ToLower(r.Content)] {
			continue
		}
		// Non-fatal: the new NS records are already in place, a stale record
		// only delays delegation convergence.
		_ = s.client.DeleteRecord(ctx, account.APIKey, domainName, "NS", "", r.Content)
	}

	// 4. Mark the domain as delegated to a third party so it is filtered from
	// the "All Domains" list (the Cloudflare entry is shown instead).
	uses := false
	if s.domainCacheService != nil {
		_, _ = s.domainCacheService.UpsertCache(userID, ipv64AccountID, domainName, domainName, &models.UpdateDomainCacheRequest{
			UsesDNSHEDNS: &uses,
		})
	}

	return &models.ResolveToCloudflareResult{
		DomainName:  domainName,
		ZoneName:    zone.Name,
		NameServers: zone.NameServers,
	}, nil
}

func isIPv64DefaultZone(zone string) bool {
	for _, z := range IPv64DefaultZones {
		if z == zone {
			return true
		}
	}
	return false
}
