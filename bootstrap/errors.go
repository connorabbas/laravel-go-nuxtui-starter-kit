package bootstrap

import (
	"errors"
	"net/http"
	"net/url"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/str"
	"go.laravel.com/web"

	appauth "app/handlers/auth"
	"app/presenters"
)

func verificationLinkHeaders(r *web.Request, next web.Next) *web.Response {
	response := next(r)
	if r.RouteIs("verification.verify") {
		response.WithHeader("Cache-Control", "no-store").
			WithHeader("Referrer-Policy", "same-origin")
	}
	return response
}

func renderError(r *web.Request, err error) *web.Response {
	if errors.Is(err, middleware.ErrCSRFTokenMismatch) && r.HasSession() &&
		r.Header.Get("X-Inertia") != "" && !r.ExpectsJSON() {
		inertia.Flash(r, "message", presenters.Flash{
			ID:           str.UUID(),
			Presentation: presenters.FlashAlert,
			Tone:         presenters.ToneWarning,
			Message:      "The page expired. Please try again.",
		})

		return expiredFormRedirect(r).WithStatus(http.StatusSeeOther)
	}

	return appauth.RenderGuestRedirect(r, err)
}

func respondToError(r *web.Request, response *web.Response, _ error) *web.Response {
	if response.Status < 500 || response.Status >= 600 || config.From(r).App.Debug ||
		!r.HasSession() || r.Header.Get("X-Inertia") == "" || r.ExpectsJSON() {
		return nil
	}

	switch r.Method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return web.JSON(map[string]string{
			"errorToast": "An unexpected error occurred. Please try again.",
		}).WithStatus(response.Status)
	default:
		return nil
	}
}

func expiredFormRedirect(r *web.Request) *web.Response {
	for _, target := range []string{r.Referer(), r.Session().PreviousURL()} {
		location, err := url.Parse(target)
		if err == nil && location.User == nil && strings.EqualFold(location.Scheme+"://"+location.Host, r.Root()) {
			return web.Redirect(location.String())
		}
	}

	return web.RedirectRoute("auth.login.create")
}
