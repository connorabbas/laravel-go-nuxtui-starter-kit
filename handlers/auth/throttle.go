package auth

import (
	"errors"

	"go.laravel.com/middleware"
	"go.laravel.com/rate"
	"go.laravel.com/web"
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
