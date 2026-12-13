package auth

import (
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"
)

const intendedURL = "auth.intended"

func RenderGuestRedirect(r *web.Request, err error) *web.Response {
	if !errors.Is(err, auth.ErrUnauthenticated) || !r.HasSession() || r.ExpectsJSON() {
		return nil
	}

	if r.Method == http.MethodGet {
		r.Session().Put(intendedURL, r.FullURL())
	}

	return web.RedirectRoute("auth.login.create")
}

func RedirectIntended(r *web.Request) *web.Response {
	if target, ok := r.Session().Pull[string](intendedURL); ok && target != "" {
		return web.Redirect(target)
	}

	return web.RedirectRoute("dashboard")
}
