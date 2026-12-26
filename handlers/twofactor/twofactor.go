package twofactor

import (
	"go.laravel.com/auth"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	appauth "app/handlers/auth"
	"app/models"
	"app/presenters"
)

type DestroyTwoFactor struct {
	CancelSetup bool `json:"cancelSetup"`
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	page := presenters.TwoFactorPage{TwoFactorEnabled: auth.HasTwoFactor(user)}
	revealRecoveryCodes := appauth.ShouldRevealRecoveryCodes(r)
	// Flash keeps setup and recovery credentials out of Inertia browser history.
	if page.TwoFactorEnabled {
		if revealRecoveryCodes {
			inertia.Flash(r, "twoFactorRecoveryCodes", user.TwoFactorCredentials().RecoveryCodes())
		}
	} else {
		pending, err := auth.PendingTwoFactorSetup(r)
		if err != nil {
			return web.Fail(err)
		}
		if pending != nil {
			svg, err := pending.QRCodeSVG()
			if err != nil {
				return web.Fail(err)
			}
			page.IsConfirming = true
			inertia.Flash(r, "twoFactorSetup", presenters.TwoFactorSetup{QRCode: svg, Key: pending.Secret()})
		}
	}

	head.Merge(r, head.Head{Title: "Two-factor authentication", Description: "Manage your two-factor authentication settings."})

	return inertia.RenderPage(page)
}

func Store(r *web.Request) *web.Response {
	if err := auth.EnableTwoFactor(r); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("two-factor.show")
}

func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[DestroyTwoFactor]()
	if err != nil {
		return web.Fail(err)
	}
	if form.CancelSetup && auth.HasTwoFactor(models.CurrentUser(r)) {
		return web.RedirectRoute("two-factor.show")
	}

	if err := auth.DisableTwoFactor(r); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("two-factor.show")
}
