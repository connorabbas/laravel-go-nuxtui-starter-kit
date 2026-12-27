package twofactorchallenges

import (
	"go.laravel.com/auth"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StoreChallenge struct {
	Code string `json:"code"`
}

func (f *StoreChallenge) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required, rule.Max(64)))
}

func Create(r *web.Request) *web.Response {
	user, err := auth.ChallengedUser[models.User](r)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.RedirectRoute("login")
	}

	head.Merge(r, head.Head{Title: "Two-factor challenge", Description: "Complete two-factor authentication to finish signing in."})

	return inertia.Render("auth/TwoFactorChallenge")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreChallenge]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.CompleteTwoFactorChallenge(r, form.Code); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}
