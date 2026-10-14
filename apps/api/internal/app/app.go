package app

import (
	"context"

	"github.com/gofiber/fiber/v2"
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

	// Global tracing middleware (Request ID & W3C traceparent)
	app.Use(observability.TraceMiddleware())

	// Swagger UI route
	app.Get("/swagger/*", swagger.HandlerDefault)

	api := app.Group("/api/v1")
	api.Get("/health", func(ctx *fiber.Ctx) error {
		return ctx.JSON(fiber.Map{"status": "ok"})
	})

	// Public ingestion endpoint authenticated by Project API Key
	api.Post("/ingest", c.IngestionHandler.IngestEvents)

	// Protected browser session endpoints
	protected := api.Group("", auth.SessionMiddleware(c.AuthClient))
	protected.Post("/projects", c.ProjectHandler.CreateProject)
	protected.Get("/projects", c.ProjectHandler.ListProjects)
	protected.Get("/projects/:projectID", c.ProjectHandler.GetProject)

	// Analytics query endpoints
	protected.Get("/projects/:projectID/analytics/summary", c.AnalyticsHandler.GetSummary)
	protected.Get("/projects/:projectID/analytics/top-events", c.AnalyticsHandler.GetTopEvents)
	protected.Get("/projects/:projectID/analytics/volume", c.AnalyticsHandler.GetVolume)
	protected.Get("/projects/:projectID/analytics/funnel", c.AnalyticsHandler.GetFunnel)

	return app
}

func Setup() *fiber.App {
	container, err := NewContainer(context.Background())
	if err != nil {
		panic(err)
	}
	return SetupWithContainer(container)
}
