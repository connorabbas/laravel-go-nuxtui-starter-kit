package verifications

import (
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/str"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/models"
	"app/presenters"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.HasVerifiedEmail() {
		return auth.RedirectIntendedRoute("dashboard")
	}

	head.Merge(r, head.Head{Title: "Verify your email", Description: "Check your inbox for a verification link."})

	page := presenters.VerifyEmailPage{Email: user.Email}
	return inertia.Render("auth/VerifyEmail", inertia.Props{"email": page.Email})
}

func Update(r *web.Request) *web.Response {
	if r.Method == http.MethodHead {
		return web.NoContent()
	}

	user := models.CurrentUser(r)
	ctx, written := models.ObserveEmailVerification(r.Context())
	verified, err := auth.VerifyEmail[models.User](r.WithContext(ctx))
	switch {
	case errors.Is(err, urls.ErrExpired), errors.Is(err, urls.ErrInvalidSignature),
		errors.Is(err, auth.ErrInvalidVerificationLink):
		if r.ExpectsJSON() {
			return web.Fail(err)
		}
		inertia.Flash(r, "message", presenters.Flash{
			ID:           str.UUID(),
			Presentation: presenters.FlashAlert,
			Tone:         presenters.ToneWarning,
			Message:      "That verification link has expired or is invalid. Please request a new one.",
		})
		if user.HasVerifiedEmail() {
			return web.RedirectRoute("profile.edit")
		}
		return web.RedirectRoute("verification.notice")
	case err != nil:
		return web.Fail(err)
	}

	if written() && verified.HasVerifiedEmail() && verified.Email == user.Email {
		inertia.Flash(r, "message", presenters.Flash{
			ID:           str.UUID(),
			Presentation: presenters.FlashAlert,
			Tone:         presenters.ToneSuccess,
			Message:      "Your email address has been verified.",
		})
	}
	return auth.RedirectIntendedRoute("dashboard")
}
