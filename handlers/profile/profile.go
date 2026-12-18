package profile

import (
	"context"
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/auth/verificationlinks"
	"app/models"
	"app/presenters"
)

const emailTaken = "The email has already been taken."
const incorrectPassword = "The provided password does not match your current password."

type UpdateProfile struct {
	Name  string `json:"name"`
	Email string `json:"email" transform:"lowercase"`
}

func (f *UpdateProfile) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255),
			model.Unique[models.User]().Ignore(models.CurrentUser(r)).Message(emailTaken)),
	), nil
}

type DeleteProfile struct {
	Password string `json:"password"`
}

func (f *DeleteProfile) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Password, rule.Required, auth.CurrentPassword.Message(incorrectPassword)),
	)
}

func Edit(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Settings - Profile", Description: "Update your name and email address."})

	user := models.CurrentUser(r)
	page := presenters.ProfilePage{Name: user.Name, Email: user.Email, EmailVerified: user.HasVerifiedEmail()}
	return inertia.Render("settings/profile/Edit", inertia.Props{
		"name":          page.Name,
		"email":         page.Email,
		"emailVerified": page.EmailVerified,
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateProfile]()
	if err != nil {
		return web.Fail(err)
	}

	userID := models.CurrentUser(r).ID
	var user models.User
	var emailChanged bool
	err = db.Transaction(r, func(ctx context.Context) error {
		current, err := model.Query[models.User]().WhereEq("id", userID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}

		user = current
		emailChanged = user.Email != form.Email
		values := db.Values{"name": form.Name}
		if emailChanged {
			values["email"] = form.Email
			values["email_verified_at"] = nil
		}
		return model.Update(ctx, &user, values)
	})
	if db.IsUniqueViolation(err) {
		return web.Invalid("email", emailTaken)
	}
	if err != nil {
		return web.Fail(err)
	}

	message := presenters.Flash{
		ID:           str.UUID(),
		Presentation: presenters.FlashToast,
		Tone:         presenters.ToneSuccess,
		Message:      "Profile information has been saved.",
	}
	if emailChanged {
		if err := verificationlinks.Send(r, &user); err != nil {
			if _, limited := errors.AsType[*rate.TooManyAttemptsError](err); !limited {
				r.Report(err)
			}
			message.Presentation = presenters.FlashAlert
			message.Tone = presenters.ToneWarning
			message.Message = "Your profile was saved, but we couldn't send a verification link. You can resend it from this page."
		}
	}

	inertia.Flash(r, "message", message)
	return web.RedirectRoute("profile.edit")
}

func Destroy(r *web.Request) *web.Response {
	if _, err := r.Validate[DeleteProfile](); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	deleted, err := model.Query[models.User]().
		WhereEq("id", user.ID).
		WhereEq("password", user.AuthPassword()).
		Delete(r)
	if err != nil {
		return web.Fail(err)
	}
	if deleted == 0 {
		return web.Invalid("password", incorrectPassword)
	}

	if err := auth.Logout(r); err != nil {
		r.Report(err)
		if err := auth.LogoutCurrentDevice(r); err != nil {
			return web.Fail(err)
		}
	}
	r.Session().DestroyOtherSessions(user.AuthIdentifier())
	inertia.ClearHistory(r)
	inertia.Flash(r, "message", presenters.Flash{
		ID:           str.UUID(),
		Presentation: presenters.FlashAlert,
		Tone:         presenters.ToneSuccess,
		Message:      "Your account has been deleted.",
	})

	return web.RedirectRoute("home")
}
