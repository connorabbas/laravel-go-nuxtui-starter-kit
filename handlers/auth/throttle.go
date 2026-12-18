package auth

import (
	"errors"
	"maps"

	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/rate"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/presenters"
)

func ThrottleForm(throttle middleware.Throttle, message string) web.Middleware {
	return throttleResponse(throttle, func(r *web.Request, response *web.Response) *web.Response {
		if limited, ok := errors.AsType[*rate.TooManyAttemptsError](response.Cause()); ok && !r.ExpectsJSON() {
			return web.Fail(limited.On("email", message))
		}
		return response
	})
}

func ThrottleResetLink(throttle middleware.Throttle) web.Middleware {
	return throttleResponse(throttle, func(r *web.Request, response *web.Response) *web.Response {
		return ResetLinkResponse(r, response.Cause())
	})
}

func ThrottleVerificationLink(throttle middleware.Throttle) web.Middleware {
	return throttleResponse(throttle, func(r *web.Request, response *web.Response) *web.Response {
		limited, ok := errors.AsType[*rate.TooManyAttemptsError](response.Cause())
		if !ok || r.ExpectsJSON() {
			return response
		}

		inertia.Flash(r, "message", presenters.Flash{
			ID:           str.UUID(),
			Presentation: presenters.FlashAlert,
			Tone:         presenters.ToneWarning,
			Message:      "Too many verification link attempts. Please wait and try the link again.",
		})
		redirect := web.RedirectRoute("verification.notice")
		maps.Copy(redirect.Header, limited.Header())
		return redirect
	})
}

func throttleResponse(throttle middleware.Throttle, stopped func(*web.Request, *web.Response) *web.Response) web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		called := false
		response := throttle.Handle(r, func(r *web.Request) *web.Response {
			called = true
			return next(r)
		})
		if called {
			return response
		}
		return stopped(r, response)
	})
}
