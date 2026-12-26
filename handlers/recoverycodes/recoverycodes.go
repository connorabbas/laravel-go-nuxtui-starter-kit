package recoverycodes

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	appauth "app/handlers/auth"
)

func Store(r *web.Request) *web.Response {
	if err := auth.RegenerateRecoveryCodes(r); err != nil {
		return web.Fail(err)
	}

	return appauth.RedirectToRevealRecoveryCodes()
}
