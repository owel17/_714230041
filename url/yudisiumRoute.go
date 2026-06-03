package url

import (
	"portal-informasi-akademik/controller"

	"github.com/gofiber/fiber/v2"
)

// YudisiumRoute defines all routes for yudisium and kelulusan module
func YudisiumRoute(app *fiber.App) {
	// Yudisium endpoints
	app.Get("/yudisium", controller.GetAllYudisium)
	app.Get("/yudisium/:npm", controller.GetYudisiumByNPM)
	app.Post("/yudisium", controller.CreateYudisium)
	app.Put("/yudisium/:id", controller.UpdateYudisium)
	app.Delete("/yudisium/:id", controller.DeleteYudisium)
	
	// Kelulusan endpoints
	app.Get("/kelulusan/wisudawan", controller.GetWisudawan)
}
