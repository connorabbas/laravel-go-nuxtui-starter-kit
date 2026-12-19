package feature_test

import (
	"context"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

const (
	accountPasswordPath = "/settings/password"
	updatedPassword     = "updated starter password"
)

func TestAccountPasswordSettingsRequireSignIn(t *testing.T) {
	guest := tests.New(t)
	guest.Get(accountPasswordPath).AssertRedirect(loginPath)
	guest.Put(accountPasswordPath, nil).AssertRedirect(loginPath)
}

func TestAccountPasswordValidatesBeforeChangingCredentials(t *testing.T) {
	for _, test := range []struct {
		name, current, password, confirmation, field string
	}{
		{"missing current password", "", updatedPassword, updatedPassword, "current_password"},
		{"wrong current password", "incorrect", updatedPassword, updatedPassword, "current_password"},
		{"mismatched confirmation", authPassword, updatedPassword, "different password", "password"},
		{"too short", authPassword, "short", "short", "password"},
		{"over bcrypt byte limit", authPassword, strings.Repeat("é", 37), strings.Repeat("é", 37), "password"},
	} {
		t.Run(test.name, func(t *testing.T) {
			browser := tests.New(t)
			createVerifiedAccount(t, browser, authEmail)
			browser.Post(loginPath, loginForm(authEmail, authPassword)).AssertAuthenticated()
			browser.From(accountPasswordPath).
				Put(accountPasswordPath, accountPasswordForm(test.current, test.password, test.confirmation)).
				AssertRedirect(accountPasswordPath).AssertInvalid(test.field).AssertAuthenticated().
				AssertSessionMissingInput("current_password").
				AssertSessionMissingInput("password").
				AssertSessionMissingInput("password_confirmation").
				AssertFlashMissing("message")
			browser.NewBrowser().Post(loginPath, loginForm(authEmail, authPassword)).
				AssertRedirect("/dashboard").AssertAuthenticated()
		})
	}
}

func TestAccountPasswordChangeKeepsCurrentSessionAndRevokesOtherDevices(t *testing.T) {
	desktop := tests.New(t, laraveltest.Env(map[string]string{"SESSION_DRIVER": "database"}))
	createVerifiedAccount(t, desktop, authEmail)
	desktop.Post(loginPath, loginForm(authEmail, authPassword)).AssertAuthenticated()
	desktop.Get(accountPasswordPath).AssertOK().AssertInertia("settings/password/Edit").
		AssertProp("currentRouteName", "settings.password.edit")

	phone := desktop.NewBrowser()
	remember := loginForm(authEmail, authPassword)
	remember.Set("remember", "1")
	phoneLogin := phone.Post(loginPath, remember).AssertAuthenticated().AssertCookiePresent("remember_web")
	rememberOnly := desktop.NewBrowser().WithCookie("remember_web", phoneLogin.Cookie("remember_web").Value)

	desktop.From(accountPasswordPath).
		Put(accountPasswordPath, accountPasswordForm(authPassword, updatedPassword, updatedPassword)).
		AssertRedirect(accountPasswordPath).AssertInertia("settings/password/Edit").AssertAuthenticated().
		AssertFlash("message.presentation", "toast").
		AssertFlash("message.tone", "success").
		AssertFlash("message.message", "Your password has been updated.")
	desktop.Get(accountPasswordPath).AssertOK().AssertAuthenticated().AssertFlashMissing("message")

	phone.Get("/dashboard").AssertRedirect(loginPath).AssertGuest()
	rememberOnly.Get("/dashboard").AssertRedirect(loginPath).AssertCookieExpired("remember_web").AssertGuest()

	guest := desktop.NewBrowser()
	guest.From(loginPath).Post(loginPath, loginForm(authEmail, authPassword)).AssertInvalid("email").AssertGuest()
	guest.Post(loginPath, loginForm(authEmail, updatedPassword)).AssertRedirect("/dashboard").AssertAuthenticated()
}

func TestAccountPasswordChangeRejectsAStalePasswordSnapshot(t *testing.T) {
	provider := &accountTestUsers{}
	browser := tests.New(t, withAccountTestUsers(provider))
	createVerifiedAccount(t, browser, authEmail)
	user := verifiedAccountFromDB(t, browser, authEmail)
	browser.Post(loginPath, loginForm(authEmail, authPassword)).AssertAuthenticated()

	newHash, err := hash.Make(browser.Context(), newPassword)
	if err != nil {
		t.Fatal(err)
	}
	provider.afterFind = func(ctx context.Context, snapshot *models.User) error {
		provider.afterFind = nil
		return model.Update(ctx, &user, db.Values{"password": newHash})
	}

	browser.WithoutRedirects().From(accountPasswordPath).
		Put(accountPasswordPath, accountPasswordForm(authPassword, updatedPassword, updatedPassword)).
		AssertRedirect(accountPasswordPath).
		AssertInvalid("current_password").
		AssertSessionMissingInput("current_password")
	browser.AssertDatabaseHas("users", db.Values{"id": user.ID, "password": newHash})
}

func accountPasswordForm(current, password, confirmation string) url.Values {
	return url.Values{
		"current_password":      {current},
		"password":              {password},
		"password_confirmation": {confirmation},
	}
}
