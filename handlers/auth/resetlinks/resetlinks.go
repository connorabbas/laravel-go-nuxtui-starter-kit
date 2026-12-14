package resetlinks

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/cache"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/presenters"
)

type requestLink struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *requestLink) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)))
}

func Create(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Forgot password", Description: "Enter your email and we will send you a reset link."})

	return inertia.Render("auth/ForgotPassword")
}

func Store(r *web.Request) *web.Response {
	ip := r.IP()
	if _, err := rate.Attempt(r, "reset-link:ip:"+ip, rate.PerMinute(30)); err != nil {
		return linkResponse(r, err)
	}

	form, err := r.Validate[requestLink]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := rate.Attempt(r, "reset-link:email:"+form.Email+"|"+ip, rate.PerMinute(5)); err != nil {
		return linkResponse(r, err)
	}

	// The broker checks the resend cooldown and stores the token separately.
	_, err = cache.Lock("reset-link:issue:"+form.Email, time.Minute).Run(r, func(context.Context) error {
		return auth.SendResetLink[models.User](r, form.Email)
	})
	return linkResponse(r, err)
}

func linkResponse(r *web.Request, err error) *web.Response {
	if err != nil {
		if _, limited := errors.AsType[*rate.TooManyAttemptsError](err); !limited {
			r.Report(err)
		}
	}

	inertia.Flash(r, "message", presenters.Flash{
		ID:           str.UUID(),
		Presentation: presenters.FlashAlert,
		Tone:         presenters.ToneInfo,
		Message:      "If that email has an account, we’ve sent it a reset link.",
	})

	return web.RedirectRoute("auth.password.request")
}
