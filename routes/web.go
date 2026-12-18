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
	"app/handlers/auth/verificationlinks"
	"app/handlers/auth/verifications"
	"app/handlers/dashboard"
	"app/handlers/profile"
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

	resetRoutes := route.Middleware(web.MiddlewareFunc(privateLink), auth.RedirectIfAuthenticated{})
	// Laravel's password broker looks up this exact route name for emailed links.
	resetRoutes.Get("/reset-password/{token}", passwordresets.Create).Name("password.reset")
	resetRoutes.Name("auth.").Post("/reset-password", passwordresets.Store).Middleware(appauth.ThrottleForm(
		middleware.ThrottlePerMinute(10).WithBucket("password-reset"),
		"Too many reset attempts. Please try again in :seconds seconds.",
	)).Name("password.update")

	authRoutes.Post("/logout", sessions.Destroy).Middleware(auth.Authenticate{}).Name("logout")
	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show).Middleware(auth.RequireVerifiedEmail{}).Name("dashboard")
		route.Get("/email/verify", verifications.Show).Name("verification.notice")
		route.Post("/email/verification-notification", verificationlinks.Store).Name("verification.send")
		route.Get("/settings", settings.Show).Name("settings")
		route.Get("/settings/profile", profile.Edit).Name("profile.edit")
		route.Patch("/settings/profile", profile.Update).Name("profile.update")
		route.Delete("/settings/profile", profile.Destroy).Name("profile.destroy")
		route.Get("/settings/appearance", appearance.Edit).Name("appearance.edit")
		route.Get("/settings/password", accountpassword.Edit).Name("settings.password.edit")
		route.Put("/settings/password", accountpassword.Update).Name("settings.password.update")
	})
	route.Middleware(auth.Authenticate{}).
		Get("/email/verify/{id}/{hash}", verifications.Update).
		Middleware(appauth.ThrottleVerificationLink(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))).
		Name("verification.verify")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

func privateLink(r *web.Request, next web.Next) *web.Response {
	return next(r).
		WithHeader("Cache-Control", "no-store").
		WithHeader("Referrer-Policy", "same-origin")
}
