package url

import (
	"portal-informasi-akademik/controller"

	"github.com/gofiber/fiber/v2"
)

// StartupRoute defines all routes for startup and business incubation module
func StartupRoute(app *fiber.App) {
	// Startup endpoints
	app.Get("/startup", controller.GetAllStartup)
	app.Get("/startup/:id", controller.GetStartupByID)
	app.Post("/startup", controller.CreateStartup)
	app.Put("/startup/:id", controller.UpdateStartup)
	app.Delete("/startup/:id", controller.DeleteStartup)
	
	// Pendanaan endpoint
	app.Post("/startup/pendanaan", controller.CreatePendanaan)
	
	// Mentoring endpoint
	app.Get("/startup/mentoring/:id", controller.GetMentoringLog)
}
