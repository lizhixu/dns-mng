package main

import (
	"log"

	"dns-mng/config"
	"dns-mng/database"
	"dns-mng/handler"
	"dns-mng/middleware"
	"dns-mng/provider"
	"dns-mng/provider/aliyun"
	"dns-mng/provider/cloudflare"
	"dns-mng/provider/desec"
	"dns-mng/provider/dnshe"
	"dns-mng/provider/dynu"
	"dns-mng/provider/huaweicloud"
	"dns-mng/provider/hurricane"
	"dns-mng/provider/ipv64"
	"dns-mng/provider/ndjp"
	"dns-mng/provider/tencentcloud"
	"dns-mng/provider/vps8"
	"dns-mng/service"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load config
	cfg := config.Load()

	// Init database
	database.InitWithConfig(cfg.DBType, cfg.DBPath, cfg.DBURL, cfg.DBAuthToken)
	defer database.Close()

	// Register providers
	provider.Register(dynu.New())
	provider.Register(tencentcloud.New())
	provider.Register(aliyun.New())
	provider.Register(huaweicloud.New())
	provider.Register(cloudflare.New())
	provider.Register(ndjp.New())
	provider.Register(desec.New())
	provider.Register(dnshe.New())
	provider.Register(hurricane.New())
	provider.Register(ipv64.New())
	provider.Register(vps8.New())

	// Init services
	userService := service.NewUserService(cfg)
	accountService := service.NewAccountService()
	domainCacheService := service.NewDomainCacheService()
	dnsService := service.NewDNSService(accountService, domainCacheService)
	acmeService := service.NewAcmeService(dnsService)
	logService := service.NewLogService()
	schedulerLogService := service.NewSchedulerLogService()
	notificationService := service.NewNotificationService()
	emailService := service.NewEmailService()

	ddnsTokenService := service.NewDDNSTokenService()
	backupService := service.NewBackupService(accountService, domainCacheService, ddnsTokenService, emailService, notificationService)
	cfOptimizeService := service.NewCFOptimizeService()
	providerZoneService := service.NewProviderZoneService()
	dnsheService := service.NewDNSHEService(accountService, domainCacheService, providerZoneService)
	dnsheAutoRenewService := service.NewDNSHEAutoRenewService(dnsheService)
	ipv64Service := service.NewIPv64Service(accountService, domainCacheService, providerZoneService)
	whoisService := service.NewWHOISService()

	// Start scheduler for domain expiry notifications
	schedulerService := service.NewSchedulerService(notificationService, emailService, schedulerLogService, dnsheAutoRenewService)
	schedulerService.Start()
	defer schedulerService.Stop()

	// Init handlers
	authHandler := handler.NewAuthHandler(userService, logService)
	accountHandler := handler.NewAccountHandler(accountService, logService)
	dnsHandler := handler.NewDNSHandler(dnsService, logService)
	providerHandler := handler.NewProviderHandler()
	logHandler := handler.NewLogHandler(logService)
	schedulerLogHandler := handler.NewSchedulerLogHandler(schedulerLogService, schedulerService)
	dnsCheckHandler := handler.NewDNSCheckHandler()
	domainCacheHandler := handler.NewDomainCacheHandler(dnsService, logService)
	notificationHandler := handler.NewNotificationHandler(notificationService, emailService, logService)
	acmeHandler := handler.NewAcmeHandler(acmeService)
	ddnsHandler := handler.NewDDNSHandler(dnsService, accountService, logService, ddnsTokenService)
	ddnsTokenHandler := handler.NewDDNSTokenHandler(ddnsTokenService, logService)
	backupHandler := handler.NewBackupHandler(backupService)
	cfOptimizeHandler := handler.NewCFOptimizeHandler(cfOptimizeService)
	dnsheHandler := handler.NewDNSHEHandler(dnsheService, dnsheAutoRenewService, logService, schedulerLogService)
	ipv64Handler := handler.NewIPv64Handler(ipv64Service)
	providerZoneHandler := handler.NewProviderZoneHandler(providerZoneService)
	whoisHandler := handler.NewWHOISHandler(whoisService, logService)

	// Setup router
	r := gin.Default()
	r.Use(middleware.CORSMiddleware())
	// Recover the real client IP when behind a reverse proxy / CDN (e.g.
	// Cloudflare). Must run before APILogger so logged IPs are the real
	// client, not the proxy node.
	r.Use(middleware.RealIP())
	// Add API logger middleware to record all API calls
	r.Use(middleware.APILogger(logService))

	// Public routes
	api := r.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}
		api.GET("/providers", providerHandler.List)

		// DDNS API (public, token-based authentication)
		api.GET("/ddns/update", ddnsHandler.UpdateDDNS)

		// External ACME DNS-01 API (HTTP Basic Auth with system user)
		acme := api.Group("/acme")
		acme.Use(middleware.BasicAuthMiddleware(userService))
		{
			acme.POST("/dns01/present", acmeHandler.Present)
			acme.POST("/dns01/cleanup", acmeHandler.Cleanup)
		}
	}

	// Protected routes
	protected := api.Group("")
	protected.Use(middleware.AuthMiddleware(cfg))
	{
		// User profile
		protected.GET("/user/profile", authHandler.GetProfile)
		protected.PUT("/user/password", authHandler.UpdatePassword)

		// API call logs
		protected.GET("/api-logs", logHandler.GetAPICallLogs)

		// Login logs
		protected.GET("/login-logs", logHandler.GetLoginLogs)

		// Scheduler logs
		protected.GET("/scheduler-logs", schedulerLogHandler.GetSchedulerLogs)
		protected.GET("/scheduler-logs/:taskName", schedulerLogHandler.GetSchedulerLogsByTask)
		protected.POST("/scheduler/trigger", schedulerLogHandler.TriggerManualCheck)

		// All domains
		protected.GET("/domains", dnsHandler.ListAllDomains)
		protected.GET("/domains/refresh", dnsHandler.RefreshAllDomains)

		// Accounts
		protected.GET("/accounts", accountHandler.List)
		protected.GET("/accounts/options", accountHandler.Options)
		protected.POST("/accounts", accountHandler.Create)
		protected.PUT("/accounts/:id", accountHandler.Update)
		protected.DELETE("/accounts/:id", accountHandler.Delete)

		// DNS
		protected.GET("/accounts/:id/domains", dnsHandler.ListDomains)
		protected.GET("/accounts/:id/domains/refresh", dnsHandler.RefreshDomains)
		protected.GET("/accounts/:id/domains/:domainId", dnsHandler.GetDomain)
		protected.PUT("/accounts/:id/domains/:domainId/cache", domainCacheHandler.UpdateDomainCache)

		// Domain cache batch operations
		protected.POST("/cache/batch", domainCacheHandler.BatchUpdateDomainCache)
		protected.DELETE("/cache/batch", domainCacheHandler.BatchDeleteDomainCache)
		protected.GET("/cache/stats", domainCacheHandler.GetCacheStats)
		protected.POST("/domains/batch-soft-delete", domainCacheHandler.BatchSoftDeleteDomains)
		protected.POST("/domains/batch-restore", domainCacheHandler.BatchRestoreDomains)

		// Notification settings
		protected.GET("/accounts/:id/domains/:domainId/notification", notificationHandler.GetNotificationSetting)
		protected.PUT("/accounts/:id/domains/:domainId/notification", notificationHandler.UpdateNotificationSetting)
		protected.GET("/notifications", notificationHandler.GetAllNotificationSettings)

		// Email configuration
		protected.GET("/email/config", notificationHandler.GetEmailConfig)
		protected.PUT("/email/config", notificationHandler.UpdateEmailConfig)
		protected.POST("/email/test", notificationHandler.TestEmailConfig)

		// Message center
		protected.GET("/messages", notificationHandler.ListMessages)
		protected.GET("/messages/unread-count", notificationHandler.GetUnreadCount)
		protected.PUT("/messages/:id/read", notificationHandler.MarkMessageRead)
		protected.PUT("/messages/read-all", notificationHandler.MarkAllMessagesRead)
		protected.DELETE("/messages/:id", notificationHandler.DeleteMessage)

		protected.GET("/accounts/:id/domains/:domainId/records", dnsHandler.ListRecords)
		protected.POST("/accounts/:id/domains/:domainId/records", dnsHandler.CreateRecord)
		protected.PUT("/accounts/:id/domains/:domainId/records/:recordId", dnsHandler.UpdateRecord)
		protected.DELETE("/accounts/:id/domains/:domainId/records/:recordId", dnsHandler.DeleteRecord)

		// DDNS Token Management (user-level, one token per user)
		protected.GET("/ddns-token", ddnsTokenHandler.GetToken)
		protected.PUT("/ddns-token", ddnsTokenHandler.UpdateToken)
		protected.DELETE("/ddns-token", ddnsTokenHandler.DeleteToken)

		// DNS Check
		protected.POST("/dns/check", dnsCheckHandler.CheckDNS)

		// WHOIS Lookup
		protected.GET("/whois/config", whoisHandler.GetConfig)
		protected.PUT("/whois/config", whoisHandler.UpdateConfig)
		protected.GET("/whois/query", whoisHandler.Query)

		// Backup & Restore
		protected.GET("/backup/export", backupHandler.Export)
		protected.POST("/backup/export", backupHandler.ExportPost)
		protected.POST("/backup/import", backupHandler.Import)

		// CF Optimize (CDN优选)
		protected.POST("/cf-optimize", cfOptimizeHandler.Create)
		protected.PUT("/cf-optimize/:id", cfOptimizeHandler.Update)
		protected.GET("/cf-optimize", cfOptimizeHandler.List)
		protected.GET("/cf-optimize/:id/refresh", cfOptimizeHandler.Refresh)
		protected.DELETE("/cf-optimize/:id", cfOptimizeHandler.Delete)

		// DNSHE management
		protected.GET("/dnshe/accounts", dnsheHandler.ListAccounts)
		protected.GET("/dnshe/accounts/:id/quota", dnsheHandler.GetQuota)
		protected.POST("/dnshe/accounts/:id/register", dnsheHandler.RegisterSubdomain)
		protected.POST("/dnshe/accounts/:id/delete", dnsheHandler.DeleteSubdomain)
		protected.PUT("/dnshe/accounts/:id/domains/:domainId/resolution", dnsheHandler.SetDomainResolution)
		protected.POST("/dnshe/accounts/:id/domains/:domainId/resolve-to-cloudflare", dnsheHandler.ResolveToCloudflare)
		protected.GET("/dnshe/auto-renew", dnsheHandler.GetAutoRenewConfig)
		protected.PUT("/dnshe/auto-renew", dnsheHandler.UpdateAutoRenewConfig)
		protected.POST("/dnshe/auto-renew/trigger", dnsheHandler.TriggerAutoRenew)

		// IPv64 management
		protected.GET("/ipv64/accounts", ipv64Handler.ListAccounts)
		protected.GET("/ipv64/accounts/:id/info", ipv64Handler.GetAccountInfo)
		protected.GET("/ipv64/accounts/:id/domains", ipv64Handler.ListDomains)
		protected.POST("/ipv64/accounts/:id/domains", ipv64Handler.CreateDomain)
		protected.DELETE("/ipv64/accounts/:id/domains/:domainId", ipv64Handler.DeleteDomain)
		protected.PUT("/ipv64/accounts/:id/domains/:domainId/resolution", ipv64Handler.SetDomainResolution)
		protected.POST("/ipv64/accounts/:id/domains/:domainId/resolve-to-cloudflare", ipv64Handler.ResolveToCloudflare)

		// Provider suffix settings (DNSHE / IPv64 registration zones and CF capability)
		protected.GET("/provider-zones", providerZoneHandler.List)
		protected.POST("/provider-zones", providerZoneHandler.Create)
		protected.PUT("/provider-zones/:id", providerZoneHandler.Update)
		protected.DELETE("/provider-zones/:id", providerZoneHandler.Delete)
	}

	log.Printf("Server starting on :%s", cfg.ServerPort)
	if err := r.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
