package route

import (
	"github.com/gofiber/fiber/v2"
	fiberSwagger "github.com/swaggo/fiber-swagger"

	_ "golang-clean-architecture/docs" // Import for swagger docs
)

// SetupSwaggerRoute setup swagger documentation route
func (c *RouteConfig) SetupSwaggerRoute() {
	// Health check endpoint (required for monitoring)
	c.App.Get("/health", func(ctx *fiber.Ctx) error {
		return ctx.JSON(fiber.Map{
			"status":  "UP",
			"service": "golang-clean-architecture",
		})
	})

	// Swagger UI and docs - this automatically serves doc.json from generated docs
	c.App.Get("/swagger/*", fiberSwagger.WrapHandler)
}
