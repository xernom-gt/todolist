package router

import (
	"application/handler"

	"github.com/gofiber/fiber/v2"
)

func SetupRouter(app *fiber.App,handler *handler.TodoHandler) {
	api := app.Group("/api")
	todos := api.Group("/todos")
	
	todos.Post("/",handler.Create)
	todos.Get("/",handler.FindAll)
	todos.Get("/today",handler.FindToday)
	todos.Get("/:id",handler.FindById)
	todos.Put("/:id",handler.Update)
	todos.Delete("/:id",handler.Delete)
	
}
