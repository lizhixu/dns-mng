package models

import "time"

// CFOptimize represents a Cloudflare CDN optimization configuration
type CFOptimize struct {
	ID                     int64  `json:"id"`
	UserID                 int64  `json:"user_id"`
	AccountID              int64  `json:"account_id"`
	ZoneID                 string `json:"zone_id"`
	ZoneName               string `json:"zone_name"`
	OriginIP               string `json:"origin_ip"`
	OriginType             string `json:"origin_type"`
	OriginRecordName       string `json:"origin_record_name"`
	OriginRecordID         string `json:"origin_record_id"`
	CnameTarget            string `json:"cname_target"`
	CnameRecordName        string `json:"cname_record_name"`
	CnameRecordID          string `json:"cname_record_id"`
	CustomHostname         string `json:"custom_hostname"`
	CustomHostnameID       string `json:"custom_hostname_id"`
	Status                 string `json:"status"`
	SSLStatus              string `json:"ssl_status"`
	IntermediateRecordName string `json:"intermediate_record_name"`
	IntermediateRecordID   string `json:"intermediate_record_id"`
	ValidationRecordIDs    string `json:"validation_record_ids"`
	// Attach fields describe where the business hostname lives. When
	// AttachAccountID > 0 the hostname belongs to a zone on another provider
	// account and the business/validation records are written there.
	AttachAccountID           int64     `json:"attach_account_id"`
	AttachDomainID            string    `json:"attach_domain_id"`
	AttachDomainName          string    `json:"attach_domain_name"`
	AttachValidationRecordIDs string    `json:"attach_validation_record_ids"`
	CreatedAt                 time.Time `json:"created_at"`
	UpdatedAt                 time.Time `json:"updated_at"`
}

// IsExternal reports whether the business hostname is served by another account.
func (c *CFOptimize) IsExternal() bool {
	return c.AttachAccountID > 0 && c.AttachDomainID != ""
}

// CreateCFOptimizeRequest is the request for one-click CDN optimization
type CreateCFOptimizeRequest struct {
	AccountID          int64  `json:"account_id" binding:"required"`
	ZoneName           string `json:"zone_name" binding:"required"`
	Hostname           string `json:"hostname"`                     // e.g. "www"; empty means the zone apex
	OriginIP           string `json:"origin_ip" binding:"required"` // e.g. "1.2.3.4"
	OriginType         string `json:"origin_type"`                  // optional, A (default) / AAAA / CNAME
	CnameTarget        string `json:"cname_target"`                 // optional, default "cloudflare.468123.xyz"
	IntermediatePrefix string `json:"intermediate_prefix"`          // optional, default "saas"

	// Optional external attachment. When AttachAccountID is set (and points to a
	// zone outside the SaaS zone), the business CNAME and validation records are
	// created on that account instead of the Cloudflare zone.
	AttachAccountID  int64  `json:"attach_account_id"`
	AttachDomainID   string `json:"attach_domain_id"`
	AttachDomainName string `json:"attach_domain_name"`
}

// UpdateCFOptimizeRequest is the request for updating a CDN optimization configuration
type UpdateCFOptimizeRequest struct {
	OriginIP           string `json:"origin_ip" binding:"required"`
	OriginType         string `json:"origin_type"` // optional, empty keeps current type
	CnameTarget        string `json:"cname_target"`
	IntermediatePrefix string `json:"intermediate_prefix"`
}

// CFOptimizeResponse is the response for a single optimization config
type CFOptimizeResponse struct {
	CFOptimize
	AccountName string `json:"account_name,omitempty"`
}
