package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/categories"
	"app/handlers/contents"
)

// API routes answer under /api, and their errors are always JSON.
func API(route *routing.Router, cfg *config.Config) {
	route.Get("/contents", contents.Index)
	route.Get("/contents/{content}", contents.Show)
	route.Put("/contents/{content}", contents.Update)

	route.Get("/categories", categories.Index)
}
