package models

import "time"

// Domain represents a DNS domain from any provider
type Domain struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	UnicodeName string `json:"unicode_name,omitempty"`
	State       string `json:"state,omitempty"`
	Group       string `json:"group,omitempty"`
	IPv4Address string `json:"ipv4_address,omitempty"`
	IPv6Address string `json:"ipv6_address,omitempty"`
	TTL         int    `json:"ttl,omitempty"`
	CreatedOn   string `json:"created_on,omitempty"`
	UpdatedOn   string `json:"updated_on,omitempty"`
	AccountID   int64  `json:"account_id,omitempty"`
	AccountName string `json:"account_name,omitempty"`
	// Cached fields from domain_cache
	RenewalDate string `json:"renewal_date,omitempty"`
	RenewalURL  string `json:"renewal_url,omitempty"`
	CacheSynced bool   `json:"cache_synced,omitempty"`
	// UsesDNSHEDNS indicates whether the domain still uses its provider's own
	// DNS resolution. Shared by the free-subdomain providers (DNSHE, IPv64);
	// nil for other providers.
	UsesDNSHEDNS *bool `json:"uses_dnshe_dns,omitempty"`
	// Notification settings from notification_settings table (nil if not configured)
	NotifyDaysBefore *int  `json:"notify_days_before,omitempty"`
	NotifyEnabled    *bool `json:"notify_enabled,omitempty"`
}

// DomainCache represents cached domain data with renewal info
type DomainCache struct {
	ID                int64      `json:"id"`
	UserID            int64      `json:"user_id"`
	AccountID         int64      `json:"account_id"`
	DomainID          string     `json:"domain_id"`
	DomainName        string     `json:"domain_name"`
	RenewalDate       string     `json:"renewal_date,omitempty"`
	RenewalURL        string     `json:"renewal_url,omitempty"`
	UsesDNSHEDNS      bool       `json:"uses_dnshe_dns"`
	DeletedAt         *time.Time `json:"deleted_at,omitempty"`
	LastSyncAt        *time.Time `json:"last_sync_at,omitempty"`
	ProviderUpdatedOn *time.Time `json:"provider_updated_on,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

// UpdateDomainCacheRequest is the request body for updating domain cache
// NotifyDaysBefore and NotifyEnabled are pointers so callers can distinguish
// "field not provided" (nil) from an explicit value. Automatic refresh paths
// omit them entirely and must not touch notification_settings.
type UpdateDomainCacheRequest struct {
	RenewalDate      string `json:"renewal_date"`
	RenewalURL       string `json:"renewal_url"`
	NotifyDaysBefore *int   `json:"notify_days_before"`
	NotifyEnabled    *bool  `json:"notify_enabled"`
	UsesDNSHEDNS     *bool  `json:"uses_dnshe_dns,omitempty"`
}

// BatchCacheItem represents a single item in batch cache operations
type BatchCacheItem struct {
	AccountID   int64  `json:"account_id"`
	DomainID    string `json:"domain_id"`
	DomainName  string `json:"domain_name"`
	RenewalDate string `json:"renewal_date"`
	RenewalURL  string `json:"renewal_url"`
}

// BatchCacheRequest is the request body for batch updating domain cache
type BatchCacheRequest struct {
	Items []BatchCacheItem `json:"items"`
}

// BatchCacheDeleteItem represents a single item in batch delete operations
type BatchCacheDeleteItem struct {
	AccountID   int64  `json:"account_id"`
	AccountName string `json:"account_name,omitempty"`
	DomainID    string `json:"domain_id"`
	DomainName  string `json:"domain_name,omitempty"`
}

// BatchCacheDeleteRequest is the request body for batch deleting domain cache
type BatchCacheDeleteRequest struct {
	Items []BatchCacheDeleteItem `json:"items"`
}

// CacheStats represents statistics about cached domains
type CacheStats struct {
	TotalCached     int `json:"total_cached"`
	WithRenewalDate int `json:"with_renewal_date"`
	PermanentFree   int `json:"permanent_free"`
	WithRenewalURL  int `json:"with_renewal_url"`
}

// BatchSoftDeleteRequest is the request body for batch soft deleting domains
type BatchSoftDeleteRequest struct {
	Items []BatchCacheDeleteItem `json:"items"`
}

// BatchRestoreRequest is the request body for batch restoring domains
type BatchRestoreRequest struct {
	Items []BatchCacheDeleteItem `json:"items"`
}

// RefreshDomainsResponse represents the response from refresh domains API
type RefreshDomainsResponse struct {
	Domains         []Domain               `json:"domains"`
	DomainsToDelete []BatchCacheDeleteItem `json:"domains_to_delete"`
	RestoredDomains []string               `json:"restored_domains"`
	CacheTimestamp  string                 `json:"cache_timestamp"`
	HasChanges      bool                   `json:"has_changes"`
}

// DNSHEAutoRenewConfig represents the DNSHE auto-renew configuration for a user
type DNSHEAutoRenewConfig struct {
	UserID     int64      `json:"user_id"`
	Enabled    bool       `json:"enabled"`
	DaysBefore int        `json:"days_before"`
	LastRunAt  *time.Time `json:"last_run_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

// UpdateDNSHEAutoRenewConfigRequest is the request body for updating DNSHE auto-renew config
type UpdateDNSHEAutoRenewConfigRequest struct {
	Enabled    *bool `json:"enabled,omitempty"`
	DaysBefore *int  `json:"days_before,omitempty"`
}

// ResolveToCloudflareRequest is the request body for resolving a DNSHE domain to Cloudflare
type ResolveToCloudflareRequest struct {
	CloudflareAccountID int64 `json:"cloudflare_account_id" binding:"required"`
}

// ResolveToCloudflareResult is the result of resolving a DNSHE domain to Cloudflare
type ResolveToCloudflareResult struct {
	DomainName  string   `json:"domain_name"`
	ZoneName    string   `json:"zone_name"`
	NameServers []string `json:"name_servers"`
}
