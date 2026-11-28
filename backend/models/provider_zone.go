package models

import "time"

// ProviderZone describes a registrable suffix (root domain) for a free-subdomain
// provider such as DNSHE or IPv64. SupportsCloudflare controls whether domains
// registered under this suffix may be delegated to Cloudflare.
type ProviderZone struct {
	ID                 int64     `json:"id"`
	ProviderType       string    `json:"provider_type"`
	Zone               string    `json:"zone"`
	SupportsCloudflare bool      `json:"supports_cloudflare"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// CreateProviderZoneRequest is the request body for adding a provider suffix.
type CreateProviderZoneRequest struct {
	ProviderType       string `json:"provider_type" binding:"required"`
	Zone               string `json:"zone" binding:"required"`
	SupportsCloudflare bool   `json:"supports_cloudflare"`
}

// UpdateProviderZoneRequest is the request body for updating a provider suffix.
// Pointer fields allow partial updates.
type UpdateProviderZoneRequest struct {
	Zone               *string `json:"zone"`
	SupportsCloudflare *bool   `json:"supports_cloudflare"`
}

// AccountOption is a sanitized account entry for dropdowns. It never contains
// the API key, so it is safe to use in endpoints recorded by APILogger.
type AccountOption struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	ProviderType string `json:"provider_type"`
}
