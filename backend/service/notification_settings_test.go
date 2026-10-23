package service

import (
	"dns-mng/database"
	"dns-mng/models"
	"path/filepath"
	"testing"
	"time"
)

// Guards the regression introduced by commit 38d8a00: UpsertCache treated a request
// that omitted the notify fields as "user disabled notifications", so every domain
// refresh wiped notification_settings.enabled and all expiry reminders stopped.
func TestUpsertCacheKeepsNotificationState(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	database.InitWithConfig("sqlite", dbPath, "", "")
	defer database.DB.Close()

	if _, err := database.DB.Exec(`INSERT INTO users (id, username, password_hash) VALUES (1, 'u', 'x')`); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if _, err := database.DB.Exec(`INSERT INTO accounts (id, user_id, name, provider_type, api_key) VALUES (1, 1, 'a', 'cloudflare', 'k')`); err != nil {
		t.Fatalf("seed account: %v", err)
	}

	now := time.Now()
	if _, err := database.DB.Exec(
		`INSERT INTO notification_settings (user_id, domain_id, account_id, days_before, enabled, created_at, updated_at) VALUES (1, 'd1', 1, 15, 1, ?, ?)`,
		now, now,
	); err != nil {
		t.Fatalf("seed notification_settings: %v", err)
	}

	readEnabled := func() (enabled, days int) {
		if err := database.DB.QueryRow(
			`SELECT enabled, days_before FROM notification_settings WHERE user_id = 1 AND account_id = 1 AND domain_id = 'd1'`,
		).Scan(&enabled, &days); err != nil {
			t.Fatalf("read setting: %v", err)
		}
		return enabled, days
	}

	svc := NewDomainCacheService()
	refresh := func() {
		t.Helper()
		if _, err := svc.UpsertCache(1, 1, "d1", "d1.example.com", &models.UpdateDomainCacheRequest{
			RenewalDate: "2027-01-01",
			RenewalURL:  "https://example.com/renew",
		}); err != nil {
			t.Fatalf("refresh upsert: %v", err)
		}
	}

	// A refresh carries no notify fields and must leave the setting untouched.
	refresh()
	if enabled, days := readEnabled(); enabled != 1 || days != 15 {
		t.Fatalf("refresh wiped notification state: enabled=%d days=%d, want enabled=1 days=15", enabled, days)
	}

	// An explicit disable must still apply, and survive the next refresh.
	disabled, defaultDays := false, DefaultNotifyDaysBefore
	if _, err := svc.UpsertCache(1, 1, "d1", "d1.example.com", &models.UpdateDomainCacheRequest{
		NotifyDaysBefore: &defaultDays,
		NotifyEnabled:    &disabled,
	}); err != nil {
		t.Fatalf("explicit disable: %v", err)
	}
	if enabled, _ := readEnabled(); enabled != 0 {
		t.Fatalf("explicit disable ignored: enabled=%d, want 0", enabled)
	}
	refresh()
	if enabled, _ := readEnabled(); enabled != 0 {
		t.Fatalf("refresh re-enabled an intentionally disabled setting: enabled=%d", enabled)
	}

	// An explicit enable with a custom window must apply as sent.
	turnedOn, customDays := true, 7
	if _, err := svc.UpsertCache(1, 1, "d1", "d1.example.com", &models.UpdateDomainCacheRequest{
		NotifyDaysBefore: &customDays,
		NotifyEnabled:    &turnedOn,
	}); err != nil {
		t.Fatalf("explicit enable: %v", err)
	}
	if enabled, days := readEnabled(); enabled != 1 || days != 7 {
		t.Fatalf("explicit enable wrong: enabled=%d days=%d, want enabled=1 days=7", enabled, days)
	}
	refresh()
	if enabled, days := readEnabled(); enabled != 1 || days != 7 {
		t.Fatalf("refresh changed an enabled setting: enabled=%d days=%d, want enabled=1 days=7", enabled, days)
	}

	// A domain discovered by a refresh must not silently get a notification row.
	if _, err := svc.UpsertCache(1, 1, "d2", "d2.example.com", &models.UpdateDomainCacheRequest{RenewalDate: "2027-03-01"}); err != nil {
		t.Fatalf("new domain upsert: %v", err)
	}
	var count int
	if err := database.DB.QueryRow(`SELECT COUNT(*) FROM notification_settings WHERE domain_id = 'd2'`).Scan(&count); err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 0 {
		t.Fatalf("refresh created notification settings for an unreviewed domain: count=%d", count)
	}
}
