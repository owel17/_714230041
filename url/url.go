package url

import (
	"github.com/gofiber/fiber/v2"
)

// SetupRoutes initializes all application routes
func SetupRoutes(app *fiber.App) {
	// Register yudisium routes
	YudisiumRoute(app)
	// Register startup routes
	StartupRoute(app)
}
