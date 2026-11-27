package ipv64

// API v2 client used by the IPv64 management page. The generic DNSProvider
// implementation keeps using the legacy api.php endpoint, while the dedicated
// page needs account usage information and richer domain metadata that only
// API v2 exposes.
//
// Reference: https://ipv64.net/api_v2_docs

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const apiV2BaseURL = "https://ipv64.net/api/v2"

// V2Client talks to the IPv64.net REST API v2.
type V2Client struct {
	httpClient *http.Client
}

func NewV2Client() *V2Client {
	return &V2Client{
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// V2Usage is a used/limit pair. Limit is nil when the plan is unlimited.
type V2Usage struct {
	Used  int  `json:"used"`
	Limit *int `json:"limit"`
}

// V2Me is the account information returned by GET /me.
type V2Me struct {
	ID       int64   `json:"id"`
	Email    string  `json:"email"`
	Username *string `json:"username"`
	Plan     struct {
		ID         int     `json:"id"`
		Name       string  `json:"name"`
		ValidUntil *string `json:"valid_until"`
	} `json:"plan"`
	Usage struct {
		DynDNSDomains    V2Usage `json:"dyndns_domains"`
		OwnDomains       V2Usage `json:"own_domains"`
		DynDNSUpdates24h V2Usage `json:"dyndns_updates_24h"`
	} `json:"usage"`
}

// V2Domain is a domain entry returned by GET /domains.
type V2Domain struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Kind        string  `json:"kind"`
	Zone        string  `json:"zone"`
	Wildcard    bool    `json:"wildcard"`
	Ignore      string  `json:"ignore"`
	IPv6Prefix  *string `json:"ipv6_prefix"`
	Active      bool    `json:"active"`
	UpdateToken string  `json:"update_token"`
	UpdateCount int     `json:"update_count"`
	CreatedAt   *string `json:"created_at"`
	UpdatedAt   *string `json:"updated_at"`
}

// V2Record is a DNS record returned by GET /domains/{domain}/records.
type V2Record struct {
	ID         int64   `json:"id"`
	DomainID   int64   `json:"domain_id"`
	Domain     string  `json:"domain"`
	Prefix     string  `json:"prefix"`
	FQDN       string  `json:"fqdn"`
	Type       string  `json:"type"`
	Content    string  `json:"content"`
	TTL        int     `json:"ttl"`
	State      string  `json:"state"`
	PendingDNS bool    `json:"pending_dns"`
	Token      string  `json:"token"`
	UpdatedAt  *string `json:"updated_at"`
}

// V2DomainDetail is a domain including its records.
type V2DomainDetail struct {
	V2Domain
	Records []V2Record `json:"records"`
}

type v2Envelope[T any] struct {
	Data T `json:"data"`
}

type v2Problem struct {
	Title  string `json:"title"`
	Detail string `json:"detail"`
	Code   string `json:"code"`
}

func (c *V2Client) do(ctx context.Context, apiKey, method, path string, query url.Values, body any, out any) error {
	target := apiV2BaseURL + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}

	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode request: %w", err)
		}
		reader = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, target, reader)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if out == nil || len(respBody) == 0 {
			return nil
		}
		if err := json.Unmarshal(respBody, out); err != nil {
			return fmt.Errorf("parse response: %w", err)
		}
		return nil
	}

	var problem v2Problem
	if err := json.Unmarshal(respBody, &problem); err == nil && (problem.Detail != "" || problem.Title != "") {
		detail := problem.Detail
		if detail == "" {
			detail = problem.Title
		}
		if problem.Code != "" {
			return fmt.Errorf("%s (%s, HTTP %d)", detail, problem.Code, resp.StatusCode)
		}
		return fmt.Errorf("%s (HTTP %d)", detail, resp.StatusCode)
	}

	// Fallback: truncate unexpected bodies so they cannot leak into error
	// messages or logs beyond what is useful for debugging.
	text := strings.TrimSpace(string(respBody))
	if len(text) > 200 {
		text = text[:200] + "..."
	}
	return fmt.Errorf("API error (HTTP %d): %s", resp.StatusCode, text)
}

// GetMe returns account, plan and usage information.
func (c *V2Client) GetMe(ctx context.Context, apiKey string) (*V2Me, error) {
	var resp v2Envelope[V2Me]
	if err := c.do(ctx, apiKey, http.MethodGet, "/me", nil, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ListDomains returns all domains of the account.
func (c *V2Client) ListDomains(ctx context.Context, apiKey string) ([]V2Domain, error) {
	var resp v2Envelope[[]V2Domain]
	if err := c.do(ctx, apiKey, http.MethodGet, "/domains", nil, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetDomain returns a domain including its DNS records.
func (c *V2Client) GetDomain(ctx context.Context, apiKey, domainName string) (*V2DomainDetail, error) {
	var resp v2Envelope[V2DomainDetail]
	path := "/domains/" + url.PathEscape(domainName)
	if err := c.do(ctx, apiKey, http.MethodGet, path, nil, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// CreateDomain creates a DynDNS domain.
func (c *V2Client) CreateDomain(ctx context.Context, apiKey, domainName string) (*V2DomainDetail, error) {
	var resp v2Envelope[V2DomainDetail]
	if err := c.do(ctx, apiKey, http.MethodPost, "/domains", nil, map[string]any{"name": domainName}, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// DeleteDomain deletes a domain and all its records.
func (c *V2Client) DeleteDomain(ctx context.Context, apiKey, domainName string) error {
	path := "/domains/" + url.PathEscape(domainName)
	return c.do(ctx, apiKey, http.MethodDelete, path, nil, nil, nil)
}

// CreateRecord adds a DNS record to a domain.
func (c *V2Client) CreateRecord(ctx context.Context, apiKey, domainName, recordType, prefix, content string) error {
	path := "/domains/" + url.PathEscape(domainName) + "/records"
	body := map[string]string{
		"type":    recordType,
		"prefix":  prefix,
		"content": content,
	}
	return c.do(ctx, apiKey, http.MethodPost, path, nil, body, nil)
}

// DeleteRecord deletes a DNS record identified by type/prefix/content.
func (c *V2Client) DeleteRecord(ctx context.Context, apiKey, domainName, recordType, prefix, content string) error {
	path := "/domains/" + url.PathEscape(domainName) + "/records"
	query := url.Values{}
	query.Set("type", recordType)
	query.Set("content", content)
	if prefix != "" {
		query.Set("prefix", prefix)
	}
	return c.do(ctx, apiKey, http.MethodDelete, path, query, nil, nil)
}
