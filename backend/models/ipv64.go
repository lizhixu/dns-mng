package models

// IPv64Domain is a domain shown on the IPv64 management page. It carries the
// fields the IPv64 API v2 exposes in addition to the generic domain data.
type IPv64Domain struct {
	Name        string `json:"name"`
	Kind        string `json:"kind"`
	Zone        string `json:"zone"`
	Wildcard    bool   `json:"wildcard"`
	Active      bool   `json:"active"`
	UpdateCount int    `json:"update_count"`
	CreatedAt   string `json:"created_at,omitempty"`
	UpdatedAt   string `json:"updated_at,omitempty"`
	// UsesProviderDNS reports whether the domain still uses IPv64's own DNS.
	// It is persisted in domain_cache.uses_dnshe_dns, the column shared by all
	// free-subdomain providers (DNSHE, IPv64).
	UsesProviderDNS *bool `json:"uses_provider_dns,omitempty"`
}

// IPv64AccountInfo is the account plan and usage summary shown on the IPv64
// management page. The account email is deliberately not exposed.
type IPv64AccountInfo struct {
	Plan            string `json:"plan"`
	PlanValidUntil  string `json:"plan_valid_until,omitempty"`
	DomainsUsed     int    `json:"domains_used"`
	DomainsLimit    *int   `json:"domains_limit"`
	Updates24hUsed  int    `json:"updates_24h_used"`
	Updates24hLimit *int   `json:"updates_24h_limit"`
	OwnDomainsUsed  int    `json:"own_domains_used"`
	OwnDomainsLimit *int   `json:"own_domains_limit"`
}
