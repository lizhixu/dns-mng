package handler

import (
	"errors"
	"net/http"
	"strconv"

	"dns-mng/middleware"
	"dns-mng/models"
	"dns-mng/service"

	"github.com/gin-gonic/gin"
)

// zoneErrorStatus maps suffix configuration errors to 400 so the UI can show the
// message as a user error instead of a server fault.
func zoneErrorStatus(err error) int {
	var zoneErr *service.ZoneConfigError
	if errors.As(err, &zoneErr) {
		return http.StatusBadRequest
	}
	return http.StatusInternalServerError
}

// ProviderZoneHandler exposes the per-user suffix configuration for
// free-subdomain providers (DNSHE, IPv64).
type ProviderZoneHandler struct {
	zoneService *service.ProviderZoneService
}

func NewProviderZoneHandler(zoneService *service.ProviderZoneService) *ProviderZoneHandler {
	return &ProviderZoneHandler{zoneService: zoneService}
}

func (h *ProviderZoneHandler) List(c *gin.Context) {
	userID := middleware.GetUserID(c)
	provider := c.Query("provider")
	if provider != "" && !service.IsSupportedZoneProvider(provider) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported provider type: " + provider})
		return
	}
	zones, err := h.zoneService.List(userID, provider)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if zones == nil {
		zones = []models.ProviderZone{}
	}
	c.JSON(http.StatusOK, zones)
}

func (h *ProviderZoneHandler) Create(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var req models.CreateProviderZoneRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	zone, err := h.zoneService.Create(userID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, zone)
}

func (h *ProviderZoneHandler) Update(c *gin.Context) {
	userID := middleware.GetUserID(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid zone id"})
		return
	}
	var req models.UpdateProviderZoneRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	zone, err := h.zoneService.Update(userID, id, &req)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "zone setting not found" {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, zone)
}

func (h *ProviderZoneHandler) Delete(c *gin.Context) {
	userID := middleware.GetUserID(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid zone id"})
		return
	}
	if err := h.zoneService.Delete(userID, id); err != nil {
		status := http.StatusBadRequest
		if err.Error() == "zone setting not found" {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "zone deleted"})
}
