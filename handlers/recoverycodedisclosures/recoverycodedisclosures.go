package recoverycodedisclosures

import (
	"go.laravel.com/web"

	appauth "app/handlers/auth"
)

func Store(r *web.Request) *web.Response {
	return appauth.RedirectToRevealRecoveryCodes()
}
