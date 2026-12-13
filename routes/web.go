package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/auth/registrations"
	"app/handlers/auth/sessions"
	"app/handlers/dashboard"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")

	authRoutes := route.Name("auth.")
	authRoutes.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login.create")
		route.Post("/login", sessions.Store).Name("login.store")
		route.Get("/register", registrations.Create).Name("register.create")
		route.Post("/register", registrations.Store).Name("register.store")
	})

	authRoutes.Post("/logout", sessions.Destroy).Middleware(auth.Authenticate{}).Name("logout")
	route.Get("/dashboard", dashboard.Show).Middleware(auth.Authenticate{}).Name("dashboard")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
