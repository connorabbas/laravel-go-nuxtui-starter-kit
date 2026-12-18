package verificationlinks

import (
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/models"
	"app/presenters"
)

type resendSource struct {
	Source string `json:"source"`
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	destination := web.RedirectRoute("verification.notice")
	source, _ := r.Query[resendSource]()
	fromProfile := source.Source == "profile"
	if fromProfile {
		destination = web.RedirectRoute("profile.edit")
	}
	if user.HasVerifiedEmail() {
		if r.ExpectsJSON() {
			return web.NoContent()
		}
		if fromProfile {
			return destination
		}
		return web.RedirectRoute("dashboard")
	}

	if err := Send(r, user); err != nil {
		message := "We couldn't send a verification link. Please try again."
		if _, limited := errors.AsType[*rate.TooManyAttemptsError](err); limited {
			if r.ExpectsJSON() {
				return web.Fail(err)
			}
			message = "Too many verification emails requested. Please wait and try again."
		} else if r.ExpectsJSON() {
			return web.Fail(err)
		} else {
			r.Report(err)
		}

		inertia.Flash(r, "message", presenters.Flash{
			ID:           str.UUID(),
			Presentation: presenters.FlashAlert,
			Tone:         presenters.ToneWarning,
			Message:      message,
		})
		return destination
	}

	if r.ExpectsJSON() {
		return web.NoContent().WithStatus(http.StatusAccepted)
	}

	inertia.Flash(r, "message", presenters.Flash{
		ID:           str.UUID(),
		Presentation: presenters.FlashAlert,
		Tone:         presenters.ToneSuccess,
		Message:      "A new verification link has been sent to your email address.",
	})
	return destination
}

func Send(r *web.Request, user *models.User) error {
	if _, err := rate.Attempt(r, "verification-send:"+user.AuthIdentifier(), rate.PerMinute(6)); err != nil {
		return err
	}
	return auth.SendVerificationLink(r, user)
}
