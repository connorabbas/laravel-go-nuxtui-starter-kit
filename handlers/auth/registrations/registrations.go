package registrations

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/auth/verificationlinks"
	"app/models"
	"app/presenters"
)

const emailTaken = "The email has already been taken."

type StoreRegistration struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *StoreRegistration) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]().Message(emailTaken)),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Create(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Register", Description: "Create an account to get started."})

	return inertia.Render("auth/Register")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreRegistration]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Password: hashed}
	if err := model.Create(r, &user); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("email", emailTaken)
		}
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	if err := verificationlinks.Send(r, &user); err != nil {
		r.Report(err)
		inertia.Flash(r, "message", presenters.Flash{
			ID:           str.UUID(),
			Presentation: presenters.FlashAlert,
			Tone:         presenters.ToneWarning,
			Message:      "Your account was created, but we couldn't send a verification link. Please try resending it.",
		})
	}

	return web.RedirectRoute("verification.notice")
}
