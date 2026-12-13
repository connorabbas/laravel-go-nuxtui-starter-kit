package sessions

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	appauth "app/handlers/auth"
)

type login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Password, rule.Required),
	)
}

func Create(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Log in", Description: "Sign in to your account to continue."})

	return inertia.Render("auth/Login")
}

func Store(r *web.Request) *web.Response {
	if _, err := rate.Attempt(r, "login:ip:"+r.IP(), rate.PerMinute(30)); err != nil {
		return loginLimitResponse(r, err)
	}

	form, err := r.Validate[login]()
	if err != nil {
		return web.Fail(err)
	}

	key := "login:credentials:" + form.Email + "|" + r.IP()
	limit := rate.PerMinute(5)
	if _, err := rate.Check(r, key, limit); err != nil {
		return loginLimitResponse(r, err)
	}

	if err := auth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
		if _, failed := errors.AsType[*web.InputError](err); failed {
			if hitErr := rate.Hit(r, key, limit); hitErr != nil {
				return web.Fail(hitErr)
			}
		}
		return web.Fail(err)
	}

	if err := rate.Clear(r, key); err != nil {
		r.Report(err)
	}

	return appauth.RedirectIntended(r)
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.Redirect("/")
}

func loginLimitResponse(r *web.Request, err error) *web.Response {
	if limited, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok && !r.ExpectsJSON() {
		return web.Fail(limited.On("email", "Too many login attempts. Please try again in :seconds seconds."))
	}
	return web.Fail(err)
}
