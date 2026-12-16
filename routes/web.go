package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/accountpassword"
	"app/handlers/appearance"
	appauth "app/handlers/auth"
	"app/handlers/auth/passwordresets"
	"app/handlers/auth/registrations"
	"app/handlers/auth/resetlinks"
	"app/handlers/auth/sessions"
	"app/handlers/dashboard"
	"app/handlers/settings"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")

	authRoutes := route.Name("auth.")
	authRoutes.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login.create")
		route.Post("/login", sessions.Store).Middleware(appauth.ThrottleForm(
			middleware.ThrottlePerMinute(30).WithBucket("login"),
			"Too many login attempts. Please try again in :seconds seconds.",
		)).Name("login.store")
		route.Get("/register", registrations.Create).Name("register.create")
		route.Post("/register", registrations.Store).Middleware(appauth.ThrottleForm(
			middleware.ThrottlePerMinute(10).WithBucket("register"),
			"Too many registration attempts. Please try again in :seconds seconds.",
		)).Name("register.store")
		route.Get("/forgot-password", resetlinks.Create).Name("password.request")
		route.Post("/forgot-password", resetlinks.Store).Middleware(appauth.ThrottleResetLink(
			middleware.ThrottlePerMinute(30).WithBucket("reset-link"),
		)).Name("password.email")
	})

	resetRoutes := route.Middleware(web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		return next(r).
			WithHeader("Cache-Control", "no-store").
			WithHeader("Referrer-Policy", "same-origin")
	}), auth.RedirectIfAuthenticated{})
	// Laravel's password broker looks up this exact route name for emailed links.
	resetRoutes.Get("/reset-password/{token}", passwordresets.Create).Name("password.reset")
	resetRoutes.Name("auth.").Post("/reset-password", passwordresets.Store).Middleware(appauth.ThrottleForm(
		middleware.ThrottlePerMinute(10).WithBucket("password-reset"),
		"Too many reset attempts. Please try again in :seconds seconds.",
	)).Name("password.update")

	authRoutes.Post("/logout", sessions.Destroy).Middleware(auth.Authenticate{}).Name("logout")
	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Get("/settings", settings.Show).Name("settings")
		route.Get("/settings/appearance", appearance.Edit).Name("appearance.edit")
		route.Get("/settings/password", accountpassword.Edit).Name("settings.password.edit")
		route.Put("/settings/password", accountpassword.Update).Name("settings.password.update")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
