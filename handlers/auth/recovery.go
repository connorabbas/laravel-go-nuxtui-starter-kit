package auth

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/presenters"
)

func ResetLinkResponse(r *web.Request, err error) *web.Response {
	if err != nil {
		if _, limited := errors.AsType[*rate.TooManyAttemptsError](err); !limited {
			r.Report(err)
		}
	}

	inertia.Flash(r, "message", presenters.Flash{
		ID:           str.UUID(),
		Presentation: presenters.FlashAlert,
		Tone:         presenters.ToneInfo,
		Message:      "If that email has an account, we've sent it a reset link.",
	})

	return web.RedirectRoute("auth.password.request")
}
