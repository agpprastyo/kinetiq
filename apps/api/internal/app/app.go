package app

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/swagger"

	_ "streampulse/docs/swagger"
	"streampulse/internal/auth"
	"streampulse/internal/observability"
)

// @title StreamPulse Analytics API
// @version 1.0
// @description High-performance Real-Time Product Analytics API
// @host localhost:8080
// @BasePath /
func SetupWithContainer(c *Container) *fiber.App {
	observability.InitLogger()
	app := fiber.New()

	// CORS configuration for web dashboard
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "http://localhost:5173, http://127.0.0.1:5173",
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization, Cookie, X-Request-ID, traceparent",
		AllowCredentials: true,
		AllowMethods:     "GET, POST, HEAD, PUT, DELETE, PATCH, OPTIONS",
	}))

	// Global tracing middleware (Request ID & W3C traceparent)
	app.Use(observability.TraceMiddleware())

	// Swagger UI route
	app.Get("/swagger/*", swagger.HandlerDefault)

	// Health & Metrics Endpoints
	app.Get("/healthz", func(ctx *fiber.Ctx) error {
		return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
			"status": "alive",
		})
	})

	app.Get("/readyz", func(ctx *fiber.Ctx) error {
		cctx, cancel := context.WithTimeout(ctx.UserContext(), 2*time.Second)
		defer cancel()

		// 1. Check PostgreSQL connection
		if err := c.DBPool.Ping(cctx); err != nil {
			return ctx.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"status": "unavailable",
				"error":  "database unavailable: " + err.Error(),
			})
		}

		// 2. Check Redis connection
		if err := c.RedisClient.Ping(cctx).Err(); err != nil {
			return ctx.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"status": "unavailable",
				"error":  "redis unavailable: " + err.Error(),
			})
		}

		return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
			"status": "ready",
			"services": fiber.Map{
				"postgres": "connected",
				"redis":    "connected",
			},
		})
	})

	app.Get("/metrics", observability.MetricsHandler())

	api := app.Group("/api/v1")
	api.Get("/health", func(ctx *fiber.Ctx) error {
		return ctx.JSON(fiber.Map{"status": "ok"})
	})
	api.Get("/healthz", func(ctx *fiber.Ctx) error {
		return ctx.JSON(fiber.Map{"status": "alive"})
	})
	api.Get("/readyz", func(ctx *fiber.Ctx) error {
		cctx, cancel := context.WithTimeout(ctx.UserContext(), 2*time.Second)
		defer cancel()
		if err := c.DBPool.Ping(cctx); err != nil {
			return ctx.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "unavailable", "error": err.Error()})
		}
		if err := c.RedisClient.Ping(cctx).Err(); err != nil {
			return ctx.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "unavailable", "error": err.Error()})
		}
		return ctx.JSON(fiber.Map{"status": "ready"})
	})

	// Public ingestion endpoint authenticated by Project API Key
	api.Post("/ingest", c.IngestionHandler.IngestEvents)

	// Public billing webhooks (Midtrans IPN & Stripe)
	if c.BillingHandler != nil {
		api.Post("/billing/webhook/midtrans", c.BillingHandler.HandleMidtransWebhook)
		api.Post("/billing/webhook/stripe", c.BillingHandler.HandleStripeWebhook)
	}

	// Protected browser session endpoints
	protected := api.Group("", auth.SessionMiddleware(c.AuthClient))
	protected.Post("/projects", c.ProjectHandler.CreateProject)
	protected.Get("/projects", c.ProjectHandler.ListProjects)
	protected.Get("/projects/:projectID", c.ProjectHandler.GetProject)
	protected.Patch("/projects/:projectID", c.ProjectHandler.UpdateProject)
	protected.Delete("/projects/:projectID", c.ProjectHandler.DeleteProject)
	protected.Post("/projects/:projectID/purge-events", c.ProjectHandler.PurgeEvents)
	protected.Post("/projects/:projectID/rotate-key", c.ProjectHandler.RotateKey)
	protected.Get("/projects/:projectID/keys", c.ProjectHandler.ListAPIKeys)
	protected.Post("/projects/:projectID/keys", c.ProjectHandler.CreateAPIKey)
	protected.Delete("/projects/:projectID/keys/:keyID", c.ProjectHandler.RevokeAPIKey)

	// Analytics query endpoints
	protected.Get("/projects/:projectID/analytics/summary", c.AnalyticsHandler.GetSummary)
	protected.Get("/projects/:projectID/analytics/top-events", c.AnalyticsHandler.GetTopEvents)
	protected.Get("/projects/:projectID/analytics/volume", c.AnalyticsHandler.GetVolume)
	protected.Get("/projects/:projectID/analytics/funnel", c.AnalyticsHandler.GetFunnel)
	protected.Get("/projects/:projectID/analytics/breakdown", c.AnalyticsHandler.GetPropertyBreakdown)

	// Real-time live SSE stream
	protected.Get("/projects/:projectID/live", c.LiveHandler.StreamLiveEvents)

	// Data export endpoint
	protected.Get("/projects/:projectID/export", c.ExportHandler.ExportEvents)

	// Alert rules endpoints
	if c.AlertingHandler != nil {
		protected.Get("/projects/:projectID/alerts", c.AlertingHandler.ListRules)
		protected.Post("/projects/:projectID/alerts", c.AlertingHandler.CreateRule)
		protected.Put("/projects/:projectID/alerts/:ruleID", c.AlertingHandler.UpdateRule)
		protected.Delete("/projects/:projectID/alerts/:ruleID", c.AlertingHandler.DeleteRule)
		protected.Post("/projects/:projectID/alerts/:ruleID/test", c.AlertingHandler.TestRule)
	}

	// Protected billing & quota endpoints
	if c.BillingHandler != nil {
		protected.Post("/billing/checkout", c.BillingHandler.CreateCheckout)
		protected.Get("/billing/transactions", c.BillingHandler.ListTransactions)
		protected.Get("/projects/:projectID/quota", c.BillingHandler.GetQuota)
	}

	// Protected Superadmin Mission Control & DLQ endpoints (Role: owner/admin)
	adminGroup := protected.Group("/admin", auth.RequirePlatformAdmin())

	if c.SuperadminHandle != nil {
		adminGroup.Get("/overview", c.SuperadminHandle.GetOverview)
		adminGroup.Get("/tenants", c.SuperadminHandle.ListTenants)
		adminGroup.Patch("/tenants/:orgID/quota", c.SuperadminHandle.OverrideQuota)
		adminGroup.Post("/projects/:projectID/status", c.SuperadminHandle.SetProjectStatus)
		adminGroup.Get("/financials", c.SuperadminHandle.GetFinancials)
		adminGroup.Post("/financials/reconcile/:txID", c.SuperadminHandle.ReconcileTransaction)
		adminGroup.Get("/audit-logs", c.SuperadminHandle.ListAuditLogs)
	}

	if c.DLQHandler != nil {
		adminGroup.Get("/dlq", c.DLQHandler.ListDeadLetters)
		adminGroup.Post("/dlq/replay/:id", c.DLQHandler.ReplayMessage)
		adminGroup.Post("/dlq/replay-all", c.DLQHandler.ReplayAllMessages)
		adminGroup.Delete("/dlq/:id", c.DLQHandler.PurgeMessage)
		adminGroup.Delete("/dlq", c.DLQHandler.PurgeAllMessages)
	}

	return app
}

func Setup() *fiber.App {
	container, err := NewContainer(context.Background())
	if err != nil {
		panic(err)
	}
	return SetupWithContainer(container)
}
