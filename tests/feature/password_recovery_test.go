package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/webtest"

	"app/tests"
)

const (
	forgotPasswordPath = "/forgot-password"
	resetPasswordPath  = "/reset-password"
	recoveryNotice     = "If that email has an account, we've sent it a reset link."
	newPassword        = "a new test password"
)

func TestPasswordRecoveryQueuesALinkAndRevokesOtherCredentials(t *testing.T) {
	desktop := tests.New(t, laraveltest.Env(map[string]string{
		"CACHE_STORE":    "database",
		"SESSION_DRIVER": "database",
	}))
	emails := mailtest.New(desktop)
	desktop.Post(registerPath, registrationForm(authEmail)).AssertRedirect("/dashboard")

	phone := desktop.NewBrowser()
	remember := loginForm(authEmail, authPassword)
	remember.Set("remember", "1")
	phone.Post(loginPath, remember).AssertCookiePresent("remember_web").AssertAuthenticated()

	desktop.Get(forgotPasswordPath).AssertRedirect("/dashboard")
	desktop.Post(forgotPasswordPath, nil).AssertRedirect("/dashboard")
	guest := desktop.NewBrowser()
	guest.Get(forgotPasswordPath).AssertOK().AssertInertia("auth/ForgotPassword")
	guest.Post(forgotPasswordPath, url.Values{"email": {"  Taylor@Example.COM  "}}).
		AssertRedirect(forgotPasswordPath).AssertFlash("message.message", recoveryNotice)
	emails.AssertQueuedTimes[auth.ResetPasswordEmail](1)
	link := queuedResetLink(t, emails, authEmail)
	token := strings.TrimPrefix(link.Path, resetPasswordPath+"/")

	desktop.WithoutRedirects().Get(link.RequestURI()).AssertRedirect("/dashboard").
		AssertHeader("Referrer-Policy", "same-origin").AssertHeader("Cache-Control", "no-store")
	desktop.Post(resetPasswordPath, nil).AssertRedirect("/dashboard")

	form := resetPasswordForm(token, newPassword)
	guest.Get(link.RequestURI()).AssertOK().AssertInertia("auth/ResetPassword").
		AssertProp("reset", map[string]string{"token": token, "email": authEmail}).
		AssertHeader("Referrer-Policy", "same-origin").AssertHeader("Cache-Control", "no-store")

	form.Set("password_confirmation", "different password")
	guest.From(link.RequestURI()).Post(resetPasswordPath, form).
		AssertRedirect(link.RequestURI()).AssertInvalid("password").
		AssertSessionHasInput("email", authEmail).
		AssertSessionMissingInput("token").
		AssertSessionMissingInput("password").
		AssertSessionMissingInput("password_confirmation").
		AssertProp("reset.token", token)

	form.Set("password_confirmation", newPassword)
	guest.From(link.RequestURI()).Post(resetPasswordPath, form).
		AssertRedirect(loginPath).AssertInertia("auth/Login").AssertGuest().
		AssertFlash("message.presentation", "alert").AssertFlash("message.tone", "success").
		AssertFlash("message.message", "Your password has been reset.")
	guest.Get(loginPath).AssertFlashMissing("message")

	guest.Get(link.RequestURI()).AssertInertia("auth/ResetPassword").AssertProp("reset", nil)
	guest.From(link.RequestURI()).Post(resetPasswordPath, form).
		AssertRedirect(link.RequestURI()).AssertInvalid("email").AssertProp("reset", nil)

	desktop.Get("/dashboard").AssertRedirect(loginPath).AssertGuest()
	phone.SetCookie(laraveltest.Config().Session.Cookie, "")
	phone.Get("/dashboard").AssertRedirect(loginPath).AssertCookieExpired("remember_web").AssertGuest()
	guest.From(loginPath).Post(loginPath, loginForm(authEmail, authPassword)).AssertInvalid("email").AssertGuest()
	guest.Post(loginPath, loginForm(authEmail, newPassword)).AssertRedirect("/dashboard").AssertAuthenticated()
}

func TestPasswordRecoveryUsesTheSameNoticeAndExpiresOrReplacesLinks(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	client.Post(registerPath, registrationForm(authEmail)).AssertRedirect("/dashboard")
	guest := client.NewBrowser()

	guest.From(forgotPasswordPath).Post(forgotPasswordPath, url.Values{"email": {"not-an-email"}}).
		AssertRedirect(forgotPasswordPath).AssertInvalid("email").AssertFlashMissing("message")
	guest.Post(forgotPasswordPath, url.Values{"email": {"unknown@example.com"}}).
		AssertRedirect(forgotPasswordPath).AssertFlash("message.message", recoveryNotice)
	emails.AssertQueuedTimes[auth.ResetPasswordEmail](0)

	email := url.Values{"email": {authEmail}}
	for range 2 {
		guest.Post(forgotPasswordPath, email).AssertRedirect(forgotPasswordPath).
			AssertFlash("message.message", recoveryNotice)
	}
	emails.AssertQueuedTimes[auth.ResetPasswordEmail](1)
	first := queuedResetLink(t, emails, authEmail)
	guest.Get(first.Path).AssertInertia("auth/ResetPassword").AssertProp("reset", nil)
	guest.Get(first.Path+"?email=malformed").AssertInertia("auth/ResetPassword").AssertProp("reset", nil)
	guest.Get(resetPasswordPath+"/invalid?email="+url.QueryEscape(authEmail)).
		AssertInertia("auth/ResetPassword").AssertProp("reset", nil)
	guest.PostJSON(resetPasswordPath, map[string]string{
		"token": "invalid", "email": authEmail, "password": newPassword, "password_confirmation": newPassword,
	}).AssertUnprocessable().AssertInvalid("email")

	guest.Travel(time.Minute + time.Second)
	guest.Post(forgotPasswordPath, email).AssertFlash("message.message", recoveryNotice)
	emails.AssertQueuedTimes[auth.ResetPasswordEmail](2)
	replacement := queuedResetLink(t, emails, authEmail)
	guest.Get(first.RequestURI()).AssertInertia("auth/ResetPassword").AssertProp("reset", nil)
	guest.Get(replacement.RequestURI()).AssertProp("reset.email", authEmail)

	guest.Travel(time.Hour + time.Second)
	guest.Get(replacement.RequestURI()).AssertInertia("auth/ResetPassword").AssertProp("reset", nil)
}

func TestPasswordRecoveryRatesAreIndependent(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	guest := client.NewBrowser()

	for range 5 {
		guest.Post(forgotPasswordPath, url.Values{"email": {authEmail}}).
			AssertRedirect(forgotPasswordPath).AssertFlash("message.message", recoveryNotice)
	}
	client.Post(registerPath, registrationForm(authEmail)).AssertRedirect("/dashboard")
	guest.Post(forgotPasswordPath, url.Values{"email": {"TAYLOR@example.com"}}).
		AssertRedirect(forgotPasswordPath).AssertFlash("message.message", recoveryNotice)
	emails.AssertQueuedTimes[auth.ResetPasswordEmail](0)

	for range 24 {
		guest.From(forgotPasswordPath).Post(forgotPasswordPath, nil).AssertInvalid("email")
	}
	client.NewBrowser().Post(registerPath, registrationForm("other@example.com")).AssertRedirect("/dashboard")
	guest.Post(forgotPasswordPath, url.Values{"email": {"other@example.com"}}).
		AssertRedirect(forgotPasswordPath).AssertFlash("message.message", recoveryNotice)
	emails.AssertQueuedTimes[auth.ResetPasswordEmail](0)

	for range 10 {
		guest.PostJSON(resetPasswordPath, nil).AssertUnprocessable()
	}
	guest.PostJSON(resetPasswordPath, nil).AssertTooManyRequests()
	guest.From(resetPasswordPath).Post(resetPasswordPath, nil).
		AssertInvalidMessage("email", "Too many reset attempts.")
	guest.WithIP("192.0.2.2").Post(forgotPasswordPath, url.Values{"email": {authEmail}}).
		AssertRedirect(forgotPasswordPath).AssertFlash("message.message", recoveryNotice)
	emails.AssertQueuedTimes[auth.ResetPasswordEmail](1)
}

func TestResetLinkIPLimitKeepsTheGenericNoticeForJSON(t *testing.T) {
	client := tests.New(t)
	for range 30 {
		client.PostJSON(forgotPasswordPath, nil).AssertUnprocessable()
	}
	client.PostJSON(forgotPasswordPath, nil).
		AssertRedirect(forgotPasswordPath).AssertFlash("message.message", recoveryNotice)
}

func TestPasswordRecoveryQueuesOneUsableLinkForConcurrentRequests(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"CACHE_STORE": "database"}))
	emails := mailtest.New(client)
	client.Post(registerPath, registrationForm(authEmail)).AssertRedirect("/dashboard")

	form := url.Values{"email": {authEmail}}
	start := make(chan struct{})
	responses := make(chan *webtest.Response, 2)
	for _, ip := range []string{"192.0.2.1", "192.0.2.2"} {
		browser := client.NewBrowser().WithIP(ip)
		go func() {
			<-start
			responses <- browser.Post(forgotPasswordPath, form)
		}()
	}
	close(start)

	for range 2 {
		response := <-responses
		response.AssertRedirect(forgotPasswordPath).AssertFlash("message.message", recoveryNotice)
	}
	emails.AssertQueuedTimes[auth.ResetPasswordEmail](1)
	link := queuedResetLink(t, emails, authEmail)
	client.NewBrowser().Get(link.RequestURI()).AssertInertia("auth/ResetPassword").
		AssertProp("reset.email", authEmail)
}

func TestPasswordRecoveryAllowsOnlyOneConcurrentTokenConsumer(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"CACHE_STORE": "database"}))
	emails := mailtest.New(client)
	client.Post(registerPath, registrationForm(authEmail)).AssertRedirect("/dashboard")
	client.NewBrowser().Post(forgotPasswordPath, url.Values{"email": {authEmail}}).
		AssertRedirect(forgotPasswordPath)
	link := queuedResetLink(t, emails, authEmail)
	token := strings.TrimPrefix(link.Path, resetPasswordPath+"/")

	type submission struct {
		password string
		response *webtest.Response
	}
	submissions := make(chan submission, 2)
	start := make(chan struct{})
	for _, password := range []string{newPassword, "another proposed password"} {
		browser := client.NewBrowser().From(link.RequestURI()).WithoutRedirects()
		go func() {
			<-start
			response := browser.Post(resetPasswordPath, resetPasswordForm(token, password))
			submissions <- submission{password: password, response: response}
		}()
	}
	close(start)

	winner, loser := <-submissions, <-submissions
	if location, err := url.Parse(winner.response.Header.Get("Location")); err != nil || location.Path != loginPath {
		winner, loser = loser, winner
	}
	winner.response.AssertRedirect(loginPath)
	loser.response.AssertRedirect(link.RequestURI()).AssertInvalid("email")

	guest := client.NewBrowser().From(loginPath)
	guest.Post(loginPath, loginForm(authEmail, loser.password)).AssertInvalid("email")
	guest.Post(loginPath, loginForm(authEmail, winner.password)).AssertRedirect("/dashboard").AssertAuthenticated()
}

func queuedResetLink(t *testing.T, emails *mailtest.Fake, recipient string) *url.URL {
	t.Helper()
	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) == 0 {
		t.Fatal("no password reset mail was queued")
	}
	last := sent[len(sent)-1]
	link, err := url.Parse(last.Mailable.URL)
	if err != nil || !link.IsAbs() || !strings.HasPrefix(link.Path, resetPasswordPath+"/") ||
		link.Path == resetPasswordPath+"/" || link.Query().Get("email") != recipient || !last.HasTo(recipient) {
		t.Fatal("queued reset mail did not contain a reset link for its intended recipient")
	}

	return link
}

func resetPasswordForm(token, password string) url.Values {
	return url.Values{
		"token":                 {token},
		"email":                 {authEmail},
		"password":              {password},
		"password_confirmation": {password},
	}
}
