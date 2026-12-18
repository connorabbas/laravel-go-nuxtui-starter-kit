package feature_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const accountDeleted = "Your account has been deleted."

func TestProfileDeletionRequiresSignInAndCurrentPassword(t *testing.T) {
	browser := tests.New(t)
	browser.NewBrowser().Delete(profilePath).AssertRedirect(loginPath)
	browser.NewBrowser().DeleteJSON(profilePath).AssertUnauthorized()

	createVerifiedAccount(t, browser, authEmail)
	user := verifiedAccountFromDB(t, browser, authEmail)
	browser.Post(loginPath, loginForm(authEmail, authPassword)).AssertAuthenticated()

	for _, password := range []string{"", "incorrect password"} {
		deleteProfile(browser, url.Values{"password": {password}}).
			AssertRedirect(profilePath).AssertInvalid("password").AssertAuthenticated().
			AssertSessionMissingInput("password").AssertFlashMissing("message")
		browser.AssertModelExists(&user)
	}
}

func TestProfileDeletionEndsAllSessionsAndInvalidatesPriorLinks(t *testing.T) {
	browser := tests.New(t, laraveltest.Env(map[string]string{"SESSION_DRIVER": "database"}))
	emails := mailtest.New(browser)
	other := browser.Create(factories.User)
	browser.NewBrowser().Post(registerPath, registrationForm(authEmail)).AssertRedirect(verificationNoticePath)
	verifyLink := queuedVerificationLink(t, emails, authEmail)
	user, err := model.Query[models.User]().WhereEq("email", authEmail).First(browser.Context())
	if err != nil {
		t.Fatal(err)
	}

	guest := browser.NewBrowser()
	guest.Post(forgotPasswordPath, url.Values{"email": {authEmail}}).AssertRedirect(forgotPasswordPath)
	resetLink := queuedResetLink(t, emails, authEmail)
	guest.Get(resetLink.RequestURI()).AssertProp("reset.email", authEmail)

	remember := loginForm(authEmail, authPassword)
	remember.Set("remember", "1")
	phone := browser.NewBrowser()
	phone.Post(loginPath, loginForm(authEmail, authPassword)).AssertAuthenticated()
	phone.Get(profilePath).AssertOK().AssertAuthenticated()

	login := browser.WithoutRedirects().Post(loginPath, remember).
		AssertAuthenticated().AssertCookiePresent("remember_web")
	rememberOnly := browser.NewBrowser().WithCookie("remember_web", login.Cookie("remember_web").Value)
	removed := deleteProfile(browser.WithoutRedirects(), url.Values{
		"password": {authPassword},
		"id":       {other.AuthIdentifier()},
	}).AssertRedirect("/").AssertGuest().AssertCookieExpired("remember_web")

	sessionCookie := laraveltest.Config().Session.Cookie
	before, after := login.Request.Session(), removed.Request.Session()
	if before.ID() == after.ID() {
		t.Error("account deletion kept the session ID")
	}
	if before.Token() == after.Token() {
		t.Error("account deletion kept the CSRF token")
	}
	login.AssertCookie(sessionCookie, before.ID()).AssertCookie("XSRF-TOKEN", before.Token())
	removed.AssertCookie(sessionCookie, after.ID()).AssertCookie("XSRF-TOKEN", after.Token())

	browser.AssertModelMissing(&user).AssertModelExists(&other)
	browser.AssertDatabaseMissing("sessions", db.Values{"user_id": user.ID})
	browser.Get("/").
		AssertInertia("Welcome").AssertProp("auth.user", nil).
		AssertSeeHTML(`"clearHistory":true`).
		AssertFlash("message.presentation", "alert").
		AssertFlash("message.tone", "success").
		AssertFlash("message.message", accountDeleted)
	browser.Get("/").AssertFlashMissing("message")

	browser.Get(profilePath).AssertRedirect(loginPath).AssertGuest()
	phone.Get(profilePath).AssertRedirect(loginPath).AssertGuest()
	rememberOnly.Get(profilePath).AssertRedirect(loginPath).AssertCookieExpired("remember_web").AssertGuest()
	browser.NewBrowser().ActingAs(&other).Get(verifyLink.RequestURI()).
		AssertFlash("message.tone", "warning")
	guest.Get(resetLink.RequestURI()).AssertProp("reset", nil)
	token := strings.TrimPrefix(resetLink.Path, resetPasswordPath+"/")
	guest.From(resetLink.RequestURI()).Post(resetPasswordPath, resetPasswordForm(token, newPassword)).
		AssertInvalid("email")
}

func TestProfileDeletionRejectsAStalePasswordSnapshot(t *testing.T) {
	provider := &profileDeletionUsers{}
	browser := tests.New(t, withProfileDeletionUsers(provider))
	createVerifiedAccount(t, browser, authEmail)
	user := verifiedAccountFromDB(t, browser, authEmail)
	browser.Post(loginPath, loginForm(authEmail, authPassword)).AssertAuthenticated()

	newHash, err := hash.Make(browser.Context(), newPassword)
	if err != nil {
		t.Fatal(err)
	}
	provider.afterFind = func(ctx context.Context, snapshot *models.User) error {
		provider.afterFind = nil
		_, err := model.Query[models.User]().WhereEq("id", snapshot.ID).Update(ctx, db.Values{"password": newHash})
		return err
	}
	deleteProfile(browser.WithoutRedirects(), url.Values{"password": {authPassword}}).
		AssertRedirect(profilePath).AssertInvalid("password").AssertAuthenticated().
		AssertSessionMissingInput("password")
	browser.AssertDatabaseHas("users", db.Values{"id": user.ID, "password": newHash})
	browser.Get(loginPath).AssertFlashMissing("message")
}

func TestProfileDeletionKeepsSessionWhenTheDeleteFails(t *testing.T) {
	browser := tests.New(t)
	createVerifiedAccount(t, browser, authEmail)
	user := verifiedAccountFromDB(t, browser, authEmail)
	browser.Post(loginPath, loginForm(authEmail, authPassword)).AssertAuthenticated()

	for _, statement := range []string{
		`CREATE FUNCTION reject_profile_delete() RETURNS trigger LANGUAGE plpgsql AS $$
		 BEGIN RAISE EXCEPTION 'profile delete unavailable'; END; $$`,
		`CREATE TRIGGER reject_profile_delete BEFORE DELETE ON users
		 FOR EACH ROW EXECUTE FUNCTION reject_profile_delete()`,
	} {
		if _, err := db.Exec(browser.Context(), statement); err != nil {
			t.Fatal(err)
		}
	}
	deleteProfile(browser, url.Values{"password": {authPassword}}).
		AssertStatus(http.StatusInternalServerError).AssertAuthenticated()
	browser.AssertModelExists(&user)
	browser.Get(profilePath).AssertOK().AssertAuthenticated().AssertFlashMissing("message")
}

func TestProfileDeletionClearsLocalSessionWhenRememberTokenRotationFails(t *testing.T) {
	provider := &profileDeletionUsers{}
	browser := tests.New(t, withProfileDeletionUsers(provider))
	createVerifiedAccount(t, browser, authEmail)
	user := verifiedAccountFromDB(t, browser, authEmail)
	remember := loginForm(authEmail, authPassword)
	remember.Set("remember", "1")
	browser.Post(loginPath, remember).AssertAuthenticated().AssertCookiePresent("remember_web")
	provider.rememberError = errors.New("remember-token update unavailable")

	deleteProfile(browser, url.Values{"password": {authPassword}}).
		AssertRedirect("/").AssertReported(provider.rememberError).
		AssertGuest().AssertCookieExpired("remember_web").
		AssertFlash("message.message", accountDeleted)
	browser.AssertModelMissing(&user)
	browser.Get(profilePath).AssertRedirect(loginPath)
}

func deleteProfile(browser *laraveltest.Client, form url.Values) *webtest.Response {
	request := httptest.NewRequest(http.MethodDelete, profilePath, strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return browser.From(profilePath).Do(request)
}

type profileDeletionUsers struct {
	models.Users
	afterFind     func(context.Context, *models.User) error
	rememberError error
}

func (users *profileDeletionUsers) Find(ctx context.Context, id string) (*models.User, error) {
	user, err := users.Users.Find(ctx, id)
	if err == nil && user != nil && users.afterFind != nil {
		err = users.afterFind(ctx, user)
	}
	return user, err
}

func (users *profileDeletionUsers) UpdateRememberToken(ctx context.Context, user *models.User, token string) error {
	if users.rememberError != nil {
		return users.rememberError
	}
	return users.Users.UpdateRememberToken(ctx, user, token)
}

func withProfileDeletionUsers(provider *profileDeletionUsers) laraveltest.Option {
	return laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Users = []laravel.UserProvider{laravel.Users[models.User](provider)}
	})
}
