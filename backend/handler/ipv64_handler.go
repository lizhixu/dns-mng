package handler

import (
	"net/http"

	"dns-mng/middleware"
	"dns-mng/models"
	"dns-mng/service"

	"github.com/gin-gonic/gin"
)

type IPv64Handler struct {
	ipv64Service *service.IPv64Service
}

func NewIPv64Handler(ipv64Service *service.IPv64Service) *IPv64Handler {
	return &IPv64Handler{ipv64Service: ipv64Service}
}

// ListAccounts returns all IPv64 accounts for the current user.
func (h *IPv64Handler) ListAccounts(c *gin.Context) {
	userID := middleware.GetUserID(c)
	accounts, err := h.ipv64Service.ListAccounts(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	// Never echo API keys: this response is persisted in api_call_logs and the
	// page only needs the account name/id.
	for i := range accounts {
		accounts[i].APIKey = ""
	}
	if accounts == nil {
		accounts = []models.Account{}
	}
	c.JSON(http.StatusOK, gin.H{"accounts": accounts})
}

// GetAccountInfo returns plan and usage information for an IPv64 account.
func (h *IPv64Handler) GetAccountInfo(c *gin.Context) {
	userID := middleware.GetUserID(c)
	accountID, err := middleware.GetAccountID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid account id"})
		return
	}
	info, err := h.ipv64Service.GetAccountInfo(c.Request.Context(), userID, accountID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, info)
}

// ListDomains returns the IPv64 domains of an account with management metadata.
func (h *IPv64Handler) ListDomains(c *gin.Context) {
	userID := middleware.GetUserID(c)
	accountID, err := middleware.GetAccountID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid account id"})
		return
	}
	domains, err := h.ipv64Service.ListDomains(c.Request.Context(), userID, accountID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if domains == nil {
		domains = []models.IPv64Domain{}
	}
	c.JSON(http.StatusOK, gin.H{"domains": domains})
}

type ipv64CreateDomainRequest struct {
	Name string `json:"name" binding:"required"`
	Zone string `json:"zone" binding:"required"`
}

// CreateDomain registers a new IPv64 DynDNS domain.
func (h *IPv64Handler) CreateDomain(c *gin.Context) {
	userID := middleware.GetUserID(c)
	accountID, err := middleware.GetAccountID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid account id"})
		return
	}
	var req ipv64CreateDomainRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	domain, err := h.ipv64Service.CreateDomain(c.Request.Context(), userID, accountID, req.Name, req.Zone)
	if err != nil {
		c.JSON(zoneErrorStatus(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, domain)
}

// DeleteDomain deletes an IPv64 domain.
func (h *IPv64Handler) DeleteDomain(c *gin.Context) {
	userID := middleware.GetUserID(c)
	accountID, err := middleware.GetAccountID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid account id"})
		return
	}
	domainName := c.Param("domainId")
	if domainName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid domain name"})
		return
	}
	if err := h.ipv64Service.DeleteDomain(c.Request.Context(), userID, accountID, domainName); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "domain deleted"})
}

type ipv64SetResolutionRequest struct {
	UsesProviderDNS bool `json:"uses_provider_dns"`
}

// SetDomainResolution updates the resolution ownership of an IPv64 domain.
func (h *IPv64Handler) SetDomainResolution(c *gin.Context) {
	userID := middleware.GetUserID(c)
	accountID, err := middleware.GetAccountID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid account id"})
		return
	}
	domainName := c.Param("domainId")
	if domainName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid domain name"})
		return
	}
	var req ipv64SetResolutionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.ipv64Service.SetDomainResolution(userID, accountID, domainName, req.UsesProviderDNS); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "resolution updated"})
}

// ResolveToCloudflare delegates an IPv64 domain to Cloudflare.
func (h *IPv64Handler) ResolveToCloudflare(c *gin.Context) {
	userID := middleware.GetUserID(c)
	accountID, err := middleware.GetAccountID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid account id"})
		return
	}
	domainName := c.Param("domainId")
	if domainName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid domain name"})
		return
	}
	var req models.ResolveToCloudflareRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := h.ipv64Service.ResolveToCloudflare(c.Request.Context(), userID, accountID, domainName, req.CloudflareAccountID)
	if err != nil {
		c.JSON(zoneErrorStatus(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}
