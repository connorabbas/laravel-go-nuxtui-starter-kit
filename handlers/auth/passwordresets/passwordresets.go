package passwordresets

import (
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/presenters"
)

type CreatePasswordReset struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *CreatePasswordReset) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Email, rule.Max(255)))
}

type StorePasswordReset struct {
	Token    string `json:"token"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *StorePasswordReset) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Create(r *web.Request) *web.Response {
	const pageComponent = "auth/ResetPassword"
	head.Merge(r, head.Head{Title: "Reset password", Description: "Choose a secure password for your account."})

	query, err := r.Query[CreatePasswordReset]()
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
	form, err := r.Validate[StorePasswordReset]()
	if err != nil {
		return web.Fail(err)
	}

	resetRequest := r.WithContext(models.WithPasswordResetEmailCheck(r.Context()))
	if _, err := auth.ResetPassword[models.User](resetRequest, form.Email, form.Token, form.Password); err != nil {
		if errors.Is(err, models.ErrPasswordResetEmailChanged) {
			return web.Invalid("email", "This password reset token is invalid.")
		}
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
