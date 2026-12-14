package passwordresets

import (
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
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

type resetEmail struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *resetEmail) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Email, rule.Max(255)))
}

type newPassword struct {
	Token    string `json:"token"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *newPassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Create(r *web.Request) *web.Response {
	const pageComponent = "auth/ResetPassword"
	head.Merge(r, head.Head{Title: "Reset password", Description: "Choose a secure password for your account."})

	query, err := r.Query[resetEmail]()
	if err != nil {
		if web.StatusOf(err) == http.StatusBadRequest {
			return inertia.Render(pageComponent, inertia.Props{"reset": nil})
		}
		return web.Fail(err)
	}

	var page presenters.ResetPasswordPage
	token := r.PathValue("token")
	if token != "" && query.Email != "" {
		user, err := auth.ValidateResetToken[models.User](r, query.Email, token)
		if err != nil {
			return web.Fail(err)
		}
		if user != nil {
			page.Reset = &presenters.ResetCredentials{Token: token, Email: query.Email}
		}
	}

	return inertia.Render(pageComponent, inertia.Props{"reset": page.Reset})
}

func Store(r *web.Request) *web.Response {
	if _, err := rate.Attempt(r, "password-reset:ip:"+r.IP(), rate.PerMinute(10)); err != nil {
		if limited, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok && !r.ExpectsJSON() {
			return web.Fail(limited.On("email", "Too many reset attempts. Please try again in :seconds seconds."))
		}
		return web.Fail(err)
	}

	form, err := r.Validate[newPassword]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := auth.ResetPassword[models.User](r, form.Email, form.Token, form.Password); err != nil {
		if _, invalid := errors.AsType[*web.InputError](err); invalid || r.ExpectsJSON() {
			return web.Fail(err)
		}

		r.Report(err)
		inertia.Flash(r, "message", presenters.Flash{
			ID:           str.UUID(),
			Presentation: presenters.FlashAlert,
			Tone:         presenters.ToneError,
			Message:      "We couldn't complete your password reset. Please request a new link.",
		})

		return web.RedirectRoute("auth.password.request")
	}

	inertia.Flash(r, "message", presenters.Flash{
		ID:           str.UUID(),
		Presentation: presenters.FlashAlert,
		Tone:         presenters.ToneSuccess,
		Message:      "Your password has been reset.",
	})

	return web.RedirectRoute("auth.login.create")
}
