package accountpassword

import (
	"errors"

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

func Edit(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Settings - Password", Description: "Manage your account password."})

	return inertia.Render("settings/password/Edit")
}

type UpdatePassword struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *UpdatePassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdatePassword]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.UpdatePassword(r.WithContext(models.WithCurrentPasswordCheck(r.Context())), form.Password); err != nil {
		if errors.Is(err, models.ErrCurrentPasswordChanged) {
			return web.Invalid("current_password", "Your current password has changed. Please sign in again.")
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "message", presenters.Flash{
		ID:           str.UUID(),
		Presentation: presenters.FlashToast,
		Tone:         presenters.ToneSuccess,
		Message:      "Your password has been updated.",
	})

	return web.RedirectRoute("settings.password.edit")
}
