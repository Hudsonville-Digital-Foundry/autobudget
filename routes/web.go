package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"autobudget/handlers/checkins"
	"autobudget/handlers/cushion"
	"autobudget/handlers/forecast"
	"autobudget/handlers/home"
	"autobudget/handlers/logins"
	"autobudget/handlers/members"
	"autobudget/handlers/sessions"
	"autobudget/handlers/setasides"
	"autobudget/handlers/setasidetrials"
	"autobudget/handlers/settings"
	"autobudget/handlers/setup"
	"autobudget/handlers/setuppreviews"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Get("/start", setup.Create).Name("setup")
		route.Post("/start", setup.Store)
		route.Post("/start/preview", setuppreviews.Store).Middleware(middleware.ThrottlePerMinute(60).WithBucket("setup-preview"))
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/", home.Show).Name("home")
		route.Post("/logout", sessions.Destroy)

		route.Get("/set-asides", setasides.Index)
		route.Post("/set-asides", setasides.Store)
		route.Put("/set-asides/{setAside}", setasides.Update)
		route.Delete("/set-asides/{setAside}", setasides.Destroy)
		route.Post("/set-aside-trials", setasidetrials.Store)

		route.Get("/forecast", forecast.Show)

		route.Get("/check-ins", checkins.Index)
		route.Post("/check-ins", checkins.Store)

		route.Post("/members", members.Store)
		route.Put("/members/{member}", members.Update)
		route.Delete("/members/{member}", members.Destroy)
		route.Put("/cushion", cushion.Update)

		route.Get("/settings", settings.Show)
		route.Post("/settings/logins", logins.Store)
		route.Delete("/settings/logins/{user}", logins.Destroy)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
