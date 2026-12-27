package twofactorconfirmations

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	appauth "app/handlers/auth"
)

type StoreConfirmation struct {
	Code string `json:"code"`
}

func (f *StoreConfirmation) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required, rule.Size(6)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreConfirmation]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.ConfirmTwoFactor(r, form.Code); err != nil {
		return web.Fail(err)
	}

	return appauth.RedirectToRevealRecoveryCodes()
}
