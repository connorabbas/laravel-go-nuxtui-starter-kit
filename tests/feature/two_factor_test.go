package feature_test

import (
	"net/url"
	"slices"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

const (
	twoFactorPath           = "/settings/two-factor"
	twoFactorConfirmPath    = twoFactorPath + "/confirm"
	recoveryCodesPath       = twoFactorPath + "/recovery-codes"
	revealRecoveryCodesPath = recoveryCodesPath + "/reveal"
	twoFactorChallengePath  = "/two-factor-challenge"
	confirmPasswordPath     = "/confirm-password"
)

func TestTwoFactorSettingsRequireRecentPasswordConfirmation(t *testing.T) {
	browser := tests.New(t, laraveltest.Env(map[string]string{"SESSION_LIFETIME": "240"}))
	createVerifiedAccount(t, browser, authEmail)
	browser.Get(twoFactorPath).AssertRedirect(loginPath)
	browser.Post(twoFactorPath, nil).AssertRedirect(loginPath)
	browser.Post(revealRecoveryCodesPath, nil).AssertRedirect(loginPath)
	browser.Get(confirmPasswordPath).AssertRedirect(loginPath)

	browser.Post(loginPath, loginForm(authEmail, authPassword)).AssertAuthenticated()
	browser.Get(twoFactorPath).AssertRedirect(confirmPasswordPath).AssertInertia("auth/ConfirmPassword").
		AssertFlashMissing("twoFactorSetup").AssertFlashMissing("twoFactorRecoveryCodes")
	browser.From(twoFactorPath).Post(twoFactorPath, nil).AssertRedirect(confirmPasswordPath)
	browser.From(twoFactorPath).Post(twoFactorConfirmPath, nil).AssertRedirect(confirmPasswordPath)
	browser.From(twoFactorPath).Post(recoveryCodesPath, nil).AssertRedirect(confirmPasswordPath)
	browser.From(twoFactorPath).Post(revealRecoveryCodesPath, nil).AssertRedirect(confirmPasswordPath)
	browser.From(twoFactorPath).Delete(twoFactorPath).AssertRedirect(confirmPasswordPath)

	browser.From(confirmPasswordPath).Post(confirmPasswordPath, url.Values{"password": {"incorrect"}}).
		AssertRedirect(confirmPasswordPath).AssertInvalid("password").AssertSessionMissingInput("password")
	browser.From(confirmPasswordPath).Post(confirmPasswordPath, url.Values{"password": {authPassword}}).
		AssertRedirect(twoFactorPath).AssertInertia("settings/TwoFactor").
		AssertProp("twoFactorEnabled", false).AssertProp("isConfirming", false)

	browser.Travel(3*time.Hour + time.Minute)
	browser.Get(twoFactorPath).AssertRedirect(confirmPasswordPath)
}

func TestTwoFactorEnrollmentAndRecoveryCodeManagement(t *testing.T) {
	browser := tests.New(t)
	createVerifiedAccount(t, browser, authEmail)
	user := verifiedAccountFromDB(t, browser, authEmail)
	browser.Post(loginPath, loginForm(authEmail, authPassword)).AssertAuthenticated()
	browser.Get(twoFactorPath).AssertRedirect(confirmPasswordPath)
	browser.Post(confirmPasswordPath, url.Values{"password": {authPassword}}).AssertRedirect(twoFactorPath)

	browser.Post(twoFactorPath, nil).AssertRedirect(twoFactorPath).AssertProp("isConfirming", true)
	cancelSetup := map[string]bool{"cancelSetup": true}
	browser.DeleteJSON(twoFactorPath, cancelSetup).AssertRedirect(twoFactorPath).AssertProp("isConfirming", false).
		AssertFlashMissing("twoFactorSetup")

	start := browser.Post(twoFactorPath, nil).AssertRedirect(twoFactorPath).
		AssertInertia("settings/TwoFactor").AssertProp("twoFactorEnabled", false).AssertProp("isConfirming", true).
		AssertPropMissing("setup").AssertFlashMissing("twoFactorRecoveryCodes")
	code := start.TwoFactorCode()
	browser.Refresh(&user)
	if auth.HasTwoFactor(&user) {
		t.Fatal("starting setup enabled two-factor authentication before confirmation")
	}
	browser.Get(twoFactorPath).AssertHeader("Cache-Control", "no-store").
		AssertProp("isConfirming", true).AssertSee(`\u003csvg`)

	browser.From(twoFactorPath).Post(twoFactorConfirmPath, url.Values{"code": {"wrong!"}}).
		AssertInvalid("code").AssertSessionMissingInput("code")
	confirmed := browser.From(twoFactorPath).Post(twoFactorConfirmPath, url.Values{"code": {code}}).
		AssertRedirect(twoFactorPath).AssertAuthenticatedAs(&user).
		AssertProp("twoFactorEnabled", true).AssertProp("isConfirming", false).AssertFlashMissing("twoFactorSetup")
	browser.Refresh(&user)
	if !auth.HasTwoFactor(&user) {
		t.Fatal("confirmed enrollment did not persist")
	}
	codes := user.TwoFactorCredentials().RecoveryCodes()
	if len(codes) != 8 {
		t.Fatalf("expected eight recovery codes, got %d", len(codes))
	}
	confirmed.AssertFlash("twoFactorRecoveryCodes", codes).AssertPropMissing("recoveryCodes")

	browser.DeleteJSON(twoFactorPath, cancelSetup).AssertRedirect(twoFactorPath).
		AssertProp("twoFactorEnabled", true).AssertFlashMissing("twoFactorRecoveryCodes")
	browser.Refresh(&user)
	if !auth.HasTwoFactor(&user) || !slices.Equal(user.TwoFactorCredentials().RecoveryCodes(), codes) {
		t.Fatal("stale setup cancellation changed confirmed two-factor credentials")
	}

	browser.Get(twoFactorPath).AssertFlashMissing("twoFactorRecoveryCodes")
	browser.Post(revealRecoveryCodesPath, nil).AssertRedirect(twoFactorPath).
		AssertFlash("twoFactorRecoveryCodes", codes).AssertPropMissing("recoveryCodes")
	browser.Get(twoFactorPath).AssertFlashMissing("twoFactorRecoveryCodes")

	regenerated := browser.Post(recoveryCodesPath, nil).AssertRedirect(twoFactorPath)
	browser.Refresh(&user)
	newCodes := user.TwoFactorCredentials().RecoveryCodes()
	for _, oldCode := range codes {
		if slices.Contains(newCodes, oldCode) {
			t.Fatal("regeneration kept an old recovery code")
		}
	}
	regenerated.AssertFlash("twoFactorRecoveryCodes", newCodes)
	browser.Get(twoFactorPath).AssertFlashMissing("twoFactorRecoveryCodes")

	browser.Delete(twoFactorPath).AssertRedirect(twoFactorPath).AssertAuthenticatedAs(&user).
		AssertProp("twoFactorEnabled", false).AssertFlashMissing("twoFactorRecoveryCodes")
	browser.Refresh(&user)
	if auth.HasTwoFactor(&user) {
		t.Fatal("two-factor credentials remained after disabling")
	}
	browser.NewBrowser().Post(loginPath, loginForm(authEmail, authPassword)).
		AssertRedirect("/dashboard").AssertAuthenticatedAs(&user)
}

func TestTwoFactorChallengeCompletesIntendedLoginAndRememberMe(t *testing.T) {
	browser := tests.New(t)
	user := enrollTwoFactorAccount(t, browser)
	browser.Get(twoFactorChallengePath).AssertRedirect(loginPath)
	browser.Post(twoFactorChallengePath, url.Values{"code": {"123456"}}).AssertRedirect(loginPath).AssertGuest()
	browser.Get("/dashboard?tab=intended").AssertRedirect(loginPath)

	form := loginForm(authEmail, authPassword)
	form.Set("remember", "1")
	browser.Post(loginPath, form).AssertRedirect(twoFactorChallengePath).
		AssertInertia("auth/TwoFactorChallenge").AssertGuest().AssertCookieMissing("remember_web")
	browser.Get(twoFactorChallengePath).AssertOK().AssertProp("auth.user", nil)
	browser.From(twoFactorChallengePath).Post(twoFactorChallengePath, url.Values{"code": {"wrong!"}}).
		AssertInvalid("code").AssertSessionMissingInput("code").AssertGuest()

	code := user.TwoFactorCredentials().CurrentCode(browser.Context())
	browser.From(twoFactorChallengePath).Post(twoFactorChallengePath, url.Values{"code": {code}}).
		AssertRedirect("/dashboard?tab=intended").AssertAuthenticatedAs(&user).AssertCookiePresent("remember_web")
}

func TestTwoFactorRecoveryCodesCanOnlyBeUsedOnce(t *testing.T) {
	client := tests.New(t)
	user := enrollTwoFactorAccount(t, client)
	codes := user.TwoFactorCredentials().RecoveryCodes()
	form := url.Values{"code": {codes[0]}}

	client.Post(loginPath, loginForm(authEmail, authPassword)).AssertRedirect(twoFactorChallengePath)
	client.From(twoFactorChallengePath).Post(twoFactorChallengePath, form).AssertAuthenticatedAs(&user)
	client.Refresh(&user)
	if remaining := user.TwoFactorCredentials().RecoveryCodes(); !slices.Equal(remaining, codes[1:]) {
		t.Fatal("successful recovery did not remove the used code")
	}

	other := client.NewBrowser()
	other.Post(loginPath, loginForm(authEmail, authPassword)).AssertRedirect(twoFactorChallengePath)
	other.From(twoFactorChallengePath).Post(twoFactorChallengePath, form).
		AssertInvalid("code").AssertGuest()
}

func TestExpiredTwoFactorChallengeSendsTheUserBackToLogin(t *testing.T) {
	browser := tests.New(t)
	enrollTwoFactorAccount(t, browser)
	browser.Post(loginPath, loginForm(authEmail, authPassword)).AssertRedirect(twoFactorChallengePath)
	browser.Travel(11 * time.Minute)

	browser.Get(twoFactorChallengePath).AssertRedirect(loginPath).AssertGuest().
		AssertInertia("auth/Login").
		AssertFlash("message.message", "Your login has expired. Please log in again.")
	browser.Get(loginPath).AssertFlashMissing("message")
}

func enrollTwoFactorAccount(t *testing.T, browser *laraveltest.Client) models.User {
	t.Helper()
	createVerifiedAccount(t, browser, authEmail)
	user := verifiedAccountFromDB(t, browser, authEmail)
	credentials, err := auth.GenerateTwoFactorCredentials(browser.Context())
	if err != nil {
		t.Fatal(err)
	}
	user.TwoFactor = new(crypt.NewEncrypted(credentials))
	if err := model.Save(browser.Context(), &user); err != nil {
		t.Fatal(err)
	}
	return user
}
