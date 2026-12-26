package passwordconfirmations

import (
	"go.laravel.com/auth"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type StorePasswordConfirmation struct {
	Password string `json:"password"`
}

func (f *StorePasswordConfirmation) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required))
}

func Create(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Confirm password", Description: "Confirm your password to continue."})

	return inertia.Render("auth/ConfirmPassword")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StorePasswordConfirmation]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.ConfirmPassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}
