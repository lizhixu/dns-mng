package service

import (
	"database/sql"
	"fmt"
	"regexp"
	"strings"
	"time"

	"dns-mng/database"
	"dns-mng/models"
)

// ZoneConfigError marks suffix configuration problems that the user can fix in
// the suffix settings page. Handlers map it to HTTP 400 instead of 500 while the
// message stays user facing.
type ZoneConfigError struct {
	message string
}

func (e *ZoneConfigError) Error() string { return e.message }

func newZoneConfigError(format string, args ...interface{}) error {
	return &ZoneConfigError{message: fmt.Sprintf(format, args...)}
}

// providerZonePattern matches a lowercase DNS zone such as "ipv64.net" or
// "cc.cd". It requires at least two labels.
var providerZonePattern = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]*[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]*[a-z0-9])?)+$`)

// SupportedZoneProviders lists the free-subdomain providers that use the
// provider_zones configuration table.
var SupportedZoneProviders = []string{"dnshe", "ipv64"}

type providerZoneSeed struct {
	zone               string
	supportsCloudflare bool
}

// providerZoneSeeds is the built-in default suffix list. It is inserted per user
// the first time that user opens the suffix settings, so later edits (including
// deletions) are preserved.
var providerZoneSeeds = map[string][]providerZoneSeed{
	"dnshe": {
		{zone: "cc.cd", supportsCloudflare: true},
		{zone: "de5.net", supportsCloudflare: true},
		{zone: "bot.cd", supportsCloudflare: true},
		{zone: "ccwu.cc", supportsCloudflare: true},
		{zone: "bbroot.com", supportsCloudflare: true},
		{zone: "ddns.ge", supportsCloudflare: true},
	},
	"ipv64": {
		{zone: "ipv64.net", supportsCloudflare: true},
		{zone: "ipv64.de", supportsCloudflare: true},
		{zone: "any64.de", supportsCloudflare: false},
		{zone: "api64.de", supportsCloudflare: false},
		{zone: "dns64.de", supportsCloudflare: false},
		{zone: "dyndns64.de", supportsCloudflare: false},
		{zone: "dynipv6.de", supportsCloudflare: false},
		{zone: "eth64.de", supportsCloudflare: false},
		{zone: "home64.de", supportsCloudflare: true},
		{zone: "iot64.de", supportsCloudflare: false},
		{zone: "lan64.de", supportsCloudflare: false},
		{zone: "nas64.de", supportsCloudflare: false},
		{zone: "root64.de", supportsCloudflare: false},
		{zone: "route64.de", supportsCloudflare: false},
		{zone: "srv64.de", supportsCloudflare: false},
		{zone: "tcp64.de", supportsCloudflare: false},
		{zone: "udp64.de", supportsCloudflare: false},
		{zone: "vpn64.de", supportsCloudflare: false},
		{zone: "wan64.de", supportsCloudflare: false},
	},
}

// ProviderZoneService manages the per-user suffix list for free-subdomain
// providers and the per-suffix Cloudflare delegation capability.
type ProviderZoneService struct{}

func NewProviderZoneService() *ProviderZoneService {
	return &ProviderZoneService{}
}

// IsSupportedZoneProvider reports whether providerType participates in the
// suffix configuration.
func IsSupportedZoneProvider(providerType string) bool {
	for _, p := range SupportedZoneProviders {
		if p == providerType {
			return true
		}
	}
	return false
}

// seedDefaultsIfEmpty inserts the built-in suffix list once per user and
// provider. A marker row records that seeding already happened so a user who
// deletes every suffix does not get the defaults back on the next request.
func (s *ProviderZoneService) seedDefaultsIfEmpty(userID int64, providerType string) error {
	seeds, ok := providerZoneSeeds[providerType]
	if !ok {
		return nil
	}
	var seeded int
	if err := database.DB.QueryRow(
		`SELECT COUNT(*) FROM provider_zone_seeds WHERE user_id = ? AND provider_type = ?`, userID, providerType,
	).Scan(&seeded); err != nil {
		return fmt.Errorf("check provider zone seed for %s: %w", providerType, err)
	}
	if seeded > 0 {
		return nil
	}

	now := time.Now()
	tx, err := database.DB.Begin()
	if err != nil {
		return fmt.Errorf("begin provider zone seed: %w", err)
	}
	res, err := tx.Exec(
		`INSERT OR IGNORE INTO provider_zone_seeds (user_id, provider_type, seeded_at) VALUES (?, ?, ?)`,
		userID, providerType, now,
	)
	if err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("mark provider zone seed: %w", err)
	}
	if affected, err := res.RowsAffected(); err == nil && affected == 0 {
		// Another request seeded this provider first.
		_ = tx.Rollback()
		return nil
	}

	// Existing rows mean the user already has a curated list (or an older
	// version seeded defaults); only mark it and leave the rows untouched.
	var count int
	if err := tx.QueryRow(
		`SELECT COUNT(*) FROM provider_zones WHERE user_id = ? AND provider_type = ?`, userID, providerType,
	).Scan(&count); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("count provider zones for %s: %w", providerType, err)
	}
	if count == 0 {
		for _, seed := range seeds {
			if _, err := tx.Exec(
				`INSERT OR IGNORE INTO provider_zones (user_id, provider_type, zone, supports_cloudflare, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
				userID, providerType, seed.zone, seed.supportsCloudflare, now, now,
			); err != nil {
				_ = tx.Rollback()
				return fmt.Errorf("seed provider zone %s: %w", seed.zone, err)
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit provider zone seed: %w", err)
	}
	return nil
}

// List returns the user's configured zones, optionally filtered by provider
// type. Defaults are seeded on first use so the settings page is never empty.
func (s *ProviderZoneService) List(userID int64, providerType string) ([]models.ProviderZone, error) {
	if providerType != "" && !IsSupportedZoneProvider(providerType) {
		return nil, fmt.Errorf("unsupported provider type: %s", providerType)
	}
	for _, p := range SupportedZoneProviders {
		if providerType != "" && p != providerType {
			continue
		}
		if err := s.seedDefaultsIfEmpty(userID, p); err != nil {
			return nil, err
		}
	}

	query := `SELECT id, provider_type, zone, supports_cloudflare, created_at, updated_at FROM provider_zones WHERE user_id = ?`
	args := []interface{}{userID}
	if providerType != "" {
		query += ` AND provider_type = ?`
		args = append(args, providerType)
	}
	query += ` ORDER BY provider_type ASC, zone ASC`

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]models.ProviderZone, 0)
	for rows.Next() {
		var item models.ProviderZone
		if err := rows.Scan(&item.ID, &item.ProviderType, &item.Zone, &item.SupportsCloudflare, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

// Get returns a single zone setting owned by the user.
func (s *ProviderZoneService) Get(userID, id int64) (*models.ProviderZone, error) {
	var item models.ProviderZone
	err := database.DB.QueryRow(
		`SELECT id, provider_type, zone, supports_cloudflare, created_at, updated_at
		 FROM provider_zones WHERE id = ? AND user_id = ?`, id, userID,
	).Scan(&item.ID, &item.ProviderType, &item.Zone, &item.SupportsCloudflare, &item.CreatedAt, &item.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("zone setting not found")
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// Create adds a new suffix for a provider.
func (s *ProviderZoneService) Create(userID int64, req *models.CreateProviderZoneRequest) (*models.ProviderZone, error) {
	providerType := strings.ToLower(strings.TrimSpace(req.ProviderType))
	zone := strings.ToLower(strings.TrimSpace(req.Zone))
	if !IsSupportedZoneProvider(providerType) {
		return nil, fmt.Errorf("unsupported provider type: %s", providerType)
	}
	if !providerZonePattern.MatchString(zone) {
		return nil, fmt.Errorf("invalid suffix: %s", zone)
	}

	now := time.Now()
	res, err := database.DB.Exec(
		`INSERT INTO provider_zones (user_id, provider_type, zone, supports_cloudflare, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		userID, providerType, zone, req.SupportsCloudflare, now, now,
	)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return nil, fmt.Errorf("suffix %s already exists for %s", zone, providerType)
		}
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.Get(userID, id)
}

// Update changes the suffix name and/or Cloudflare capability.
func (s *ProviderZoneService) Update(userID, id int64, req *models.UpdateProviderZoneRequest) (*models.ProviderZone, error) {
	current, err := s.Get(userID, id)
	if err != nil {
		return nil, err
	}

	zone := current.Zone
	if req.Zone != nil {
		zone = strings.ToLower(strings.TrimSpace(*req.Zone))
		if !providerZonePattern.MatchString(zone) {
			return nil, fmt.Errorf("invalid suffix: %s", zone)
		}
	}
	supports := current.SupportsCloudflare
	if req.SupportsCloudflare != nil {
		supports = *req.SupportsCloudflare
	}

	_, err = database.DB.Exec(
		`UPDATE provider_zones SET zone = ?, supports_cloudflare = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
		zone, supports, time.Now(), id, userID,
	)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return nil, fmt.Errorf("suffix %s already exists for %s", zone, current.ProviderType)
		}
		return nil, err
	}
	return s.Get(userID, id)
}

// Delete removes a suffix configuration.
func (s *ProviderZoneService) Delete(userID, id int64) error {
	res, err := database.DB.Exec(`DELETE FROM provider_zones WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return fmt.Errorf("zone setting not found")
	}
	return nil
}

// IsAllowedZone reports whether a suffix is configured for the provider.
func (s *ProviderZoneService) IsAllowedZone(userID int64, providerType, zone string) (bool, error) {
	zone = strings.ToLower(strings.TrimSpace(zone))
	var count int
	err := database.DB.QueryRow(
		`SELECT COUNT(*) FROM provider_zones WHERE user_id = ? AND provider_type = ? AND zone = ?`,
		userID, providerType, zone,
	).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// SupportsCloudflare reports whether a configured suffix may be delegated to
// Cloudflare. A suffix that is not configured yields an error so callers can
// tell "not allowed" apart from "not configured".
func (s *ProviderZoneService) SupportsCloudflare(userID int64, providerType, zone string) (bool, error) {
	zone = strings.ToLower(strings.TrimSpace(zone))
	var supports bool
	err := database.DB.QueryRow(
		`SELECT supports_cloudflare FROM provider_zones WHERE user_id = ? AND provider_type = ? AND zone = ?`,
		userID, providerType, zone,
	).Scan(&supports)
	if err == sql.ErrNoRows {
		return false, newZoneConfigError("suffix %s is not configured for %s", zone, providerType)
	}
	if err != nil {
		return false, err
	}
	return supports, nil
}

// FindZoneForDomain returns the longest configured suffix matching a full
// domain name. It is used when a provider response does not expose the zone.
func (s *ProviderZoneService) FindZoneForDomain(userID int64, providerType, domainName string) (string, bool, error) {
	zones, err := s.List(userID, providerType)
	if err != nil {
		return "", false, err
	}
	domainName = strings.ToLower(strings.TrimSpace(domainName))
	best := ""
	for _, item := range zones {
		if domainName == item.Zone || strings.HasSuffix(domainName, "."+item.Zone) {
			if len(item.Zone) > len(best) {
				best = item.Zone
			}
		}
	}
	return best, best != "", nil
}