package auth

import "go.laravel.com/web"

const revealRecoveryCodesKey = "auth.reveal_recovery_codes"

func RedirectToRevealRecoveryCodes() *web.Response {
	return web.RedirectRoute("two-factor.show").With(revealRecoveryCodesKey, true)
}

func ShouldRevealRecoveryCodes(r *web.Request) bool {
	reveal := r.Session().ValueOr(revealRecoveryCodesKey, false)
	r.Session().Forget(revealRecoveryCodesKey)
	return reveal
}
