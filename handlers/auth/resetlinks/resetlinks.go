package resetlinks

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/cache"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	appauth "app/handlers/auth"
	"app/models"
)

type StoreResetLink struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *StoreResetLink) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)))
}

func Create(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Forgot password", Description: "Enter your email and we will send you a reset link."})

	return inertia.Render("auth/ForgotPassword")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreResetLink]()
	if err != nil {
		return web.Fail(err)
	}

	key := "reset-link:email:" + form.Email + "|" + r.IPNetwork()
	if _, err := rate.Attempt(r, key, rate.PerMinute(5)); err != nil {
		return appauth.ResetLinkResponse(r, err)
	}

	// The broker checks the resend cooldown and stores the token separately.
	_, err = cache.Lock("reset-link:issue:"+form.Email, time.Minute).Run(r, func(context.Context) error {
		return auth.SendResetLink[models.User](r, form.Email)
	})
	return appauth.ResetLinkResponse(r, err)
}
