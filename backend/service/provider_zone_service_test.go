package service

import (
	"dns-mng/database"
	"dns-mng/models"
	"path/filepath"
	"testing"
)

func setupProviderZoneTest(t *testing.T) *ProviderZoneService {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	database.InitWithConfig("sqlite", dbPath, "", "")
	t.Cleanup(func() { database.DB.Close() })

	if _, err := database.DB.Exec(`INSERT INTO users (id, username, password_hash) VALUES (1, 'u', 'x')`); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	return NewProviderZoneService()
}

func zoneNames(zones []models.ProviderZone) []string {
	names := make([]string, 0, len(zones))
	for _, z := range zones {
		names = append(names, z.Zone)
	}
	return names
}

func TestProviderZoneSeedsDefaultsOnce(t *testing.T) {
	svc := setupProviderZoneTest(t)

	dnshe, err := svc.List(1, "dnshe")
	if err != nil {
		t.Fatalf("list dnshe: %v", err)
	}
	if len(dnshe) != len(providerZoneSeeds["dnshe"]) {
		t.Fatalf("dnshe defaults = %d, want %d", len(dnshe), len(providerZoneSeeds["dnshe"]))
	}
	for _, z := range dnshe {
		if !z.SupportsCloudflare {
			t.Fatalf("dnshe default %s should support Cloudflare", z.Zone)
		}
	}

	ipv64, err := svc.List(1, "ipv64")
	if err != nil {
		t.Fatalf("list ipv64: %v", err)
	}
	if len(ipv64) != len(providerZoneSeeds["ipv64"]) {
		t.Fatalf("ipv64 defaults = %d, want %d", len(ipv64), len(providerZoneSeeds["ipv64"]))
	}

	// Second call must not duplicate rows.
	again, err := svc.List(1, "dnshe")
	if err != nil {
		t.Fatalf("list dnshe again: %v", err)
	}
	if len(again) != len(dnshe) {
		t.Fatalf("second list changed row count: %d -> %d", len(dnshe), len(again))
	}
}

// Deleting every suffix must stay deleted: the seed marker prevents the built-in
// defaults from being re-inserted on the next list request.
func TestProviderZoneDeleteAllDoesNotReseed(t *testing.T) {
	svc := setupProviderZoneTest(t)

	zones, err := svc.List(1, "dnshe")
	if err != nil {
		t.Fatalf("list dnshe: %v", err)
	}
	for _, z := range zones {
		if err := svc.Delete(1, z.ID); err != nil {
			t.Fatalf("delete %s: %v", z.Zone, err)
		}
	}

	after, err := svc.List(1, "dnshe")
	if err != nil {
		t.Fatalf("list after delete: %v", err)
	}
	if len(after) != 0 {
		t.Fatalf("deleted suffixes were re-seeded: %v", zoneNames(after))
	}
}

func TestProviderZoneCRUDAndCapability(t *testing.T) {
	svc := setupProviderZoneTest(t)

	created, err := svc.Create(1, &models.CreateProviderZoneRequest{
		ProviderType:       "ipv64",
		Zone:               "Example.NET",
		SupportsCloudflare: true,
	})
	if err != nil {
		t.Fatalf("create zone: %v", err)
	}
	if created.Zone != "example.net" {
		t.Fatalf("zone not normalized: %q", created.Zone)
	}

	allowed, err := svc.IsAllowedZone(1, "ipv64", "example.net")
	if err != nil || !allowed {
		t.Fatalf("IsAllowedZone = %v, %v; want true, nil", allowed, err)
	}
	if allowed, _ := svc.IsAllowedZone(1, "ipv64", "other.net"); allowed {
		t.Fatalf("unconfigured suffix reported as allowed")
	}

	supported, err := svc.SupportsCloudflare(1, "ipv64", "example.net")
	if err != nil || !supported {
		t.Fatalf("SupportsCloudflare = %v, %v; want true, nil", supported, err)
	}

	disabled := false
	if _, err := svc.Update(1, created.ID, &models.UpdateProviderZoneRequest{SupportsCloudflare: &disabled}); err != nil {
		t.Fatalf("update zone: %v", err)
	}
	if supported, _ := svc.SupportsCloudflare(1, "ipv64", "example.net"); supported {
		t.Fatalf("SupportsCloudflare still true after disabling")
	}

	if _, err := svc.SupportsCloudflare(1, "ipv64", "unconfigured.net"); err == nil {
		t.Fatalf("SupportsCloudflare should fail for an unconfigured suffix")
	}

	// Duplicate suffix for the same provider must be rejected.
	if _, err := svc.Create(1, &models.CreateProviderZoneRequest{
		ProviderType: "ipv64",
		Zone:         "example.net",
	}); err == nil {
		t.Fatalf("duplicate suffix was accepted")
	}

	// Other users keep their own namespace.
	if _, err := database.DB.Exec(`INSERT INTO users (id, username, password_hash) VALUES (2, 'u2', 'x')`); err != nil {
		t.Fatalf("seed second user: %v", err)
	}
	if allowed, _ := svc.IsAllowedZone(2, "ipv64", "example.net"); allowed {
		t.Fatalf("zone leaked across users")
	}

	if err := svc.Delete(1, created.ID); err != nil {
		t.Fatalf("delete zone: %v", err)
	}
	if err := svc.Delete(1, created.ID); err == nil {
		t.Fatalf("second delete should report not found")
	}
}

func TestProviderZoneFindLongestSuffix(t *testing.T) {
	svc := setupProviderZoneTest(t)

	if _, err := svc.Create(1, &models.CreateProviderZoneRequest{ProviderType: "dnshe", Zone: "sub.example.com"}); err != nil {
		t.Fatalf("create nested zone: %v", err)
	}
	if _, err := svc.Create(1, &models.CreateProviderZoneRequest{ProviderType: "dnshe", Zone: "example.com"}); err != nil {
		t.Fatalf("create parent zone: %v", err)
	}

	zone, ok, err := svc.FindZoneForDomain(1, "dnshe", "host.sub.example.com")
	if err != nil {
		t.Fatalf("find zone: %v", err)
	}
	if !ok || zone != "sub.example.com" {
		t.Fatalf("FindZoneForDomain = %q, %v; want sub.example.com, true", zone, ok)
	}

	if zone, ok, _ := svc.FindZoneForDomain(1, "dnshe", "nomatch.invalid"); ok {
		t.Fatalf("unexpected match %q", zone)
	}
}
