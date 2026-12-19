package feature_test

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/queue"

	"app/database/factories"
	"app/tests"
)

const (
	profilePath         = "/settings/profile"
	profilePage         = "settings/profile/Edit"
	profileSaved        = "Profile information has been saved."
	profileSendWarning  = "Your profile was saved, but we couldn't send a verification link. You can resend it from this page."
	profileResendPath   = verificationSendPath + "?source=profile"
	updatedProfileEmail = "new-address@example.com"
)

func TestProfileRequiresSignInAndIsTheDefaultSettingsPage(t *testing.T) {
	client := tests.New(t)
	guest := client.NewBrowser().WithoutRedirects()
	guest.Get(profilePath).AssertRedirect(loginPath)
	guest.Patch(profilePath, nil).AssertRedirect(loginPath)
	guest.PatchJSON(profilePath, nil).AssertUnauthorized()

	user := client.Create(factories.User.State(factories.Unverified))
	client.ActingAs(&user).Get("/settings").
		AssertRedirect(profilePath).AssertInertia(profilePage).
		AssertProp("name", user.Name).
		AssertProp("email", user.Email).
		AssertProp("emailVerified", false).
		AssertPropMissing("auth.user.email").
		AssertPropMissing("auth.user.emailVerified")
}

func TestProfileValidationAndSavingAnUnchangedEmail(t *testing.T) {
	client := tests.New(t).FreezeSecond()
	emails := mailtest.New(client)
	createVerifiedAccount(t, client, authEmail)
	user := verifiedAccountFromDB(t, client, authEmail)
	other := client.Create(factories.User)
	client.Post(loginPath, loginForm(authEmail, authPassword)).AssertAuthenticated()

	client.From(profilePath).Patch(profilePath, profileForm("", "not-an-email")).
		AssertRedirect(profilePath).AssertInvalid("name", "email").AssertFlashMissing("message")
	client.From(profilePath).Patch(profilePath, profileForm(strings.Repeat("a", 256), "")).
		AssertRedirect(profilePath).AssertInvalid("name", "email")
	client.From(profilePath).Patch(profilePath, profileForm("Changed", "  "+strings.ToUpper(other.Email)+"  ")).
		AssertRedirect(profilePath).AssertInvalidMessage("email", "The email has already been taken.").
		AssertProp("name", user.Name).AssertFlashMissing("message")

	form := profileForm("  New Name  ", "  "+strings.ToUpper(authEmail)+"  ")
	form.Set("id", other.AuthIdentifier())
	form.Set("password", "a password that must not be saved")
	client.Patch(profilePath, form).
		AssertRedirect(profilePath).AssertInertia(profilePage).
		AssertProp("name", "New Name").AssertProp("auth.user.name", "New Name").
		AssertProp("email", authEmail).AssertProp("emailVerified", true).
		AssertFlash("message.presentation", "toast").AssertFlash("message.tone", "success").
		AssertFlash("message.message", profileSaved)
	client.Get(profilePath).AssertFlashMissing("message")

	after := verifiedAccountFromDB(t, client, authEmail)
	if !after.EmailVerifiedAt.Equal(*user.EmailVerifiedAt) || after.Password != user.Password {
		t.Fatal("profile save changed the verification timestamp or password")
	}
	client.AssertDatabaseHas("users", db.Values{"id": other.ID, "name": other.Name, "email": other.Email})
	emails.AssertQueuedTimes[auth.VerificationEmail](0)
}

func TestProfileEmailChangeRequiresReverificationAndUpdatesLoginAndRecovery(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	client.Post(registerPath, registrationForm(authEmail)).AssertRedirect(verificationNoticePath)
	oldLink := queuedVerificationLink(t, emails, authEmail)
	client.Get(oldLink.RequestURI()).AssertRedirect("/dashboard")
	phone := client.NewBrowser()
	phone.Post(loginPath, loginForm(authEmail, authPassword)).AssertAuthenticated()
	phone.Get("/dashboard").AssertOK()

	client.Patch(profilePath, profileForm("New Name", "  "+strings.ToUpper(updatedProfileEmail)+"  ")).
		AssertRedirect(profilePath).AssertProp("email", updatedProfileEmail).
		AssertProp("emailVerified", false).AssertFlash("message.message", profileSaved)
	client.AssertDatabaseHas("users", db.Values{"email": updatedProfileEmail, "email_verified_at": nil})
	emails.AssertQueuedTimes[auth.VerificationEmail](2)
	newLink := queuedVerificationLink(t, emails, updatedProfileEmail)

	phone.GetJSON("/dashboard").AssertForbidden()
	phone.Get("/dashboard?tab=intended").AssertRedirect(verificationNoticePath)
	client.Get(oldLink.RequestURI()).AssertRedirect(verificationNoticePath).
		AssertFlash("message.presentation", "alert").AssertFlash("message.tone", "warning")

	guest := client.NewBrowser()
	guest.From(loginPath).Post(loginPath, loginForm(authEmail, authPassword)).AssertInvalid("email").AssertGuest()
	guest.Post(forgotPasswordPath, url.Values{"email": {authEmail}}).AssertFlash("message.message", recoveryNotice)
	emails.AssertQueuedTimes[auth.ResetPasswordEmail](0)
	guest.Post(forgotPasswordPath, url.Values{"email": {updatedProfileEmail}}).AssertFlash("message.message", recoveryNotice)
	resetLink := queuedResetLink(t, emails, updatedProfileEmail)
	guest.Get(resetLink.RequestURI()).AssertProp("reset.email", updatedProfileEmail)
	guest.WithoutRedirects().Post(loginPath, loginForm(updatedProfileEmail, authPassword)).
		AssertRedirect("/dashboard").AssertAuthenticated()
	guest.Get("/dashboard").AssertRedirect(verificationNoticePath)

	phone.Get(newLink.RequestURI()).AssertRedirect("/dashboard?tab=intended").
		AssertFlash("message.presentation", "alert").
		AssertFlash("message.message", "Your email address has been verified.")
	phone.Get("/dashboard").AssertOK().AssertFlashMissing("message")
	client.Get("/dashboard").AssertOK()
	client.Get(oldLink.RequestURI()).AssertRedirect(profilePath).AssertInertia(profilePage).
		AssertProp("emailVerified", true).
		AssertFlash("message.presentation", "alert").AssertFlash("message.tone", "warning")
	client.Get(profilePath).AssertFlashMissing("message")
}

func TestProfileResendUsesSavedEmailAndSharesTheAutomaticSendLimit(t *testing.T) {
	client := tests.New(t).FreezeSecond()
	emails := mailtest.New(client)
	client.Post(registerPath, registrationForm(authEmail)).AssertRedirect(verificationNoticePath)
	for range 5 {
		client.Post(profileResendPath, url.Values{"email": {"unsaved@example.com"}}).
			AssertRedirect(profilePath).AssertInertia(profilePage).AssertProp("email", authEmail).
			AssertFlash("message.presentation", "alert").AssertFlash("message.tone", "success").
			AssertFlash("message.message", verificationSent)
	}
	queuedVerificationLink(t, emails, authEmail)
	client.Get(profilePath).AssertFlashMissing("message")

	client.Patch(profilePath, profileForm("Changed", updatedProfileEmail)).
		AssertRedirect(profilePath).AssertProp("email", updatedProfileEmail).
		AssertProp("emailVerified", false).
		AssertFlash("message.presentation", "alert").AssertFlash("message.tone", "warning").
		AssertFlash("message.message", profileSendWarning)
	client.Post(profileResendPath, nil).AssertRedirect(profilePath).
		AssertFlash("message.message", "Too many verification emails requested. Please wait and try again.")
	client.PostJSON(profileResendPath, nil).AssertTooManyRequests().AssertHeaderPresent("Retry-After")
	client.Post(verificationSendPath+"?source=https://elsewhere.example", nil).
		AssertRedirect(verificationNoticePath)
	emails.AssertQueuedTimes[auth.VerificationEmail](6)
}

func TestProfileEmailChangeAndResendWhenTheQueueIsUnavailable(t *testing.T) {
	queueError := errors.New("profile verification queue unavailable")
	client := tests.New(t,
		laraveltest.Queue("unavailable"),
		laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
			options.QueueConnections = map[string]queue.Connection{
				"unavailable": {Driver: failingVerificationQueue{Driver: queue.DiscardDriver, err: queueError}},
			}
		}),
	)
	createVerifiedAccount(t, client, authEmail)
	client.Post(loginPath, loginForm(authEmail, authPassword)).AssertAuthenticated()
	client.Post(profileResendPath, nil).AssertRedirect(profilePath).AssertFlashMissing("message")

	client.Patch(profilePath, profileForm("Changed", updatedProfileEmail)).
		AssertRedirect(profilePath).AssertProp("email", updatedProfileEmail).
		AssertProp("emailVerified", false).
		AssertFlash("message.presentation", "alert").AssertFlash("message.tone", "warning").
		AssertFlash("message.message", profileSendWarning)
	client.AssertReported(queueError)
	client.AssertDatabaseHas("users", db.Values{"email": updatedProfileEmail, "email_verified_at": nil})

	client.Post(profileResendPath, nil).AssertRedirect(profilePath).
		AssertFlash("message.presentation", "alert").AssertFlash("message.tone", "warning").
		AssertFlash("message.message", "We couldn't send a verification link. Please try again.")
	client.PostJSON(profileResendPath, nil).AssertStatus(http.StatusInternalServerError)
	client.Get(profilePath).AssertFlashMissing("message")
}

func profileForm(name, email string) url.Values {
	return url.Values{"name": {name}, "email": {email}}
}
