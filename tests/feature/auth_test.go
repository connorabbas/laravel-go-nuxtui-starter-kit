package feature_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const (
	authEmail    = "taylor@example.com"
	authPassword = "a test password"
	loginPath    = "/login"
	registerPath = "/register"
	logoutPath   = "/logout"
)

func TestRegistrationSignsInAnUnverifiedUser(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	sessionCookie := laraveltest.Config().Session.Cookie
	guest := client.Get(registerPath).AssertOK().AssertInertia("auth/Register").
		AssertProp("currentRouteName", "registered-user.create")
	registered := client.From(registerPath).Post(registerPath, registrationForm("  Taylor@Example.COM  ")).
		AssertRedirect(verificationNoticePath).
		AssertAuthenticated().
		AssertCookieMissing("remember_web")

	user, err := model.Query[models.User]().WhereEq("email", authEmail).First(client.Context())
	if err != nil {
		t.Fatalf("find registered user: %v", err)
	}
	if user.EmailVerifiedAt != nil || !hash.Check(authPassword, user.Password) {
		t.Fatal("registration must store a password hash and leave email unverified")
	}
	if guest.Cookie(sessionCookie).Value == registered.Cookie(sessionCookie).Value {
		t.Fatal("registration kept the guest's session ID")
	}

	client.Get("/dashboard").AssertRedirect(verificationNoticePath).AssertInertia("auth/VerifyEmail").
		AssertProp("auth.user", map[string]string{"id": user.AuthIdentifier(), "name": "Taylor"})
	emails.AssertQueuedTimes[auth.VerificationEmail](1)
	link := queuedVerificationLink(t, emails, authEmail)
	client.Get(link.RequestURI()).AssertRedirect("/dashboard").AssertInertia("Dashboard")
	for _, path := range []string{loginPath, registerPath} {
		client.Get(path).AssertRedirect("/dashboard")
		client.Post(path, nil).AssertRedirect("/dashboard")
	}
	client.Get("/").AssertOK().AssertInertia("Welcome")

	client.NewBrowser().From(registerPath).Post(registerPath, registrationForm("TAYLOR@example.com")).
		AssertRedirect(registerPath).AssertInvalid("email").AssertGuest()
	client.AssertDatabaseCount("users", 1)
}

func TestRegistrationReturnsFieldErrorsWithoutFlashingPasswords(t *testing.T) {
	client := tests.New(t)
	form := registrationForm("invalid-email")
	form.Set("name", strings.Repeat("a", 256))
	form.Set("password_confirmation", "different password")

	client.From(registerPath).Post(registerPath, form).
		AssertRedirect(registerPath).
		AssertInvalid("name", "email", "password").
		AssertSessionMissingInput("password").
		AssertSessionMissingInput("password_confirmation").
		AssertGuest()

	form = registrationForm(authEmail)
	form.Set("password", strings.Repeat("é", 37))
	form.Set("password_confirmation", form.Get("password"))
	client.From(registerPath).Post(registerPath, form).AssertInvalid("password")
	client.PostJSON(registerPath, map[string]string{"email": "bad"}).
		AssertUnprocessable().AssertInvalid("email")
	client.AssertDatabaseMissing("users", db.Values{"email": authEmail})
}

func TestLoginReturnsToIntendedDashboardAndLogoutRotatesSession(t *testing.T) {
	client := tests.New(t)
	createVerifiedAccount(t, client, authEmail)

	browser := client.NewBrowser()
	browser.GetJSON("/dashboard").AssertUnauthorized()
	browser.Post(logoutPath, nil).AssertRedirect(loginPath)
	browser.Get("/dashboard?tab=intended").AssertRedirect(loginPath)
	guest := browser.Get(loginPath).AssertOK().AssertInertia("auth/Login").
		AssertProp("currentRouteName", "login")
	sessionCookie := laraveltest.Config().Session.Cookie
	login := browser.Post(loginPath, loginForm(" Taylor@Example.COM ", authPassword)).
		AssertRedirect("/dashboard?tab=intended").
		AssertAuthenticated().
		AssertCookieMissing("remember_web")
	if guest.Cookie(sessionCookie).Value == login.Cookie(sessionCookie).Value {
		t.Fatal("login kept the guest's session ID")
	}

	browser.Get(logoutPath).AssertStatus(http.StatusMethodNotAllowed)
	browser.WithHeader("Sec-Fetch-Site", "cross-site").Post(logoutPath, nil).AssertForbidden()
	browser.Get("/dashboard").AssertOK().AssertAuthenticated()
	logout := browser.Post(logoutPath, nil).AssertRedirect("/").AssertGuest()
	logout.AssertInertia("Welcome").AssertProp("auth.user", nil)
	if login.Cookie(sessionCookie).Value == logout.Cookie(sessionCookie).Value ||
		login.Cookie("XSRF-TOKEN").Value == logout.Cookie("XSRF-TOKEN").Value {
		t.Fatal("logout kept the session ID or CSRF token")
	}

	stale := client.NewBrowser().WithCookie(sessionCookie, login.Cookie(sessionCookie).Value)
	stale.Get("/dashboard").AssertRedirect(loginPath)
	browser.Get("/dashboard").AssertRedirect(loginPath)
}

func TestRememberMeRestoresTheSessionAndLogoutRevokesOtherRememberCookies(t *testing.T) {
	desktop := tests.New(t)
	createVerifiedAccount(t, desktop, authEmail)
	desktop.Post(loginPath, loginForm(authEmail, authPassword)).AssertAuthenticated()
	phone := desktop.NewBrowser()
	form := loginForm(authEmail, authPassword)
	form.Set("remember", "1")
	phone.Post(loginPath, form).AssertRedirect("/dashboard").AssertCookiePresent("remember_web")

	sessionCookie := laraveltest.Config().Session.Cookie
	phone.SetCookie(sessionCookie, "")
	phone.Get("/dashboard").AssertOK().AssertAuthenticated()
	desktop.Post(logoutPath, nil).AssertRedirect("/")

	phone.SetCookie(sessionCookie, "")
	phone.Get("/dashboard").AssertRedirect(loginPath).AssertCookieExpired("remember_web").AssertGuest()
}

func TestLoginLimitsAttemptsForTheNormalizedEmail(t *testing.T) {
	client := tests.New(t)
	createVerifiedAccount(t, client, authEmail)
	guest := client.NewBrowser().From(loginPath)
	const invalidCredentials = "These credentials do not match our records."

	guest.Post(loginPath, loginForm("unknown@example.com", "incorrect")).
		AssertInvalidMessage("email", invalidCredentials)
	guest.Post(loginPath, loginForm(authEmail, "")).AssertInvalid("password")
	invalidRemember := loginForm(authEmail, authPassword)
	invalidRemember.Set("remember", "sometimes")
	guest.Post(loginPath, invalidRemember).AssertInvalid("remember").AssertGuest()
	for range 4 {
		guest.Post(loginPath, loginForm("Taylor@Example.COM", "incorrect")).
			AssertRedirect(loginPath).AssertInvalidMessage("email", invalidCredentials).
			AssertSessionMissingInput("password").AssertGuest()
	}

	guest.Post(loginPath, loginForm(authEmail, authPassword)).AssertRedirect("/dashboard")
	guest.Post(logoutPath, nil).AssertRedirect("/")

	for range 5 {
		guest.WithIP("2001:db8:1::1").Post(loginPath, loginForm(authEmail, "incorrect")).
			AssertInvalidMessage("email", invalidCredentials)
	}
	guest.WithIP("2001:db8:1::2").Post(loginPath, loginForm("TAYLOR@example.com", authPassword)).
		AssertRedirect(loginPath).AssertInvalidMessage("email", "Too many login attempts.").AssertGuest()
	guest.WithIP("2001:db8:1::2").PostJSON(loginPath, map[string]string{"email": authEmail, "password": authPassword}).
		AssertTooManyRequests().AssertHeaderPresent("Retry-After").
		AssertInvalidMessage("email", "Too many login attempts.").AssertGuest()

	guest.Travel(time.Minute + time.Second)
	guest.WithIP("2001:db8:1::2").Post(loginPath, loginForm(authEmail, authPassword)).
		AssertRedirect("/dashboard").AssertAuthenticated()
}

func TestLoginAndRegistrationHaveSeparateIPLimits(t *testing.T) {
	client := tests.New(t)
	for range 30 {
		client.PostJSON(loginPath, nil).AssertUnprocessable()
	}
	client.PostJSON(loginPath, nil).AssertTooManyRequests().AssertHeader("X-RateLimit-Remaining", "0")
	client.From(loginPath).Post(loginPath, nil).AssertInvalidMessage("email", "Too many login attempts.")

	for range 10 {
		client.PostJSON(registerPath, nil).AssertUnprocessable()
	}
	client.PostJSON(registerPath, nil).AssertTooManyRequests().AssertHeader("X-RateLimit-Remaining", "0")
	client.From(registerPath).Post(registerPath, nil).AssertInvalidMessage("email", "Too many registration attempts.")
	client.WithIP("192.0.2.2").PostJSON(registerPath, nil).AssertUnprocessable()
	client.WithIP("192.0.2.2").PostJSON(loginPath, nil).AssertUnprocessable()
}

func registrationForm(email string) url.Values {
	return url.Values{
		"name":                  {"Taylor"},
		"email":                 {email},
		"password":              {authPassword},
		"password_confirmation": {authPassword},
	}
}

func loginForm(email, password string) url.Values {
	return url.Values{"email": {email}, "password": {password}}
}

func createVerifiedAccount(t *testing.T, client *laraveltest.Client, email string) {
	t.Helper()
	password, err := hash.Make(client.Context(), authPassword)
	if err != nil {
		t.Fatal(err)
	}
	client.Create(factories.User.State(func(_ *factory.Faker, user *models.User) {
		user.Email = email
		user.Password = password
	}))
}
