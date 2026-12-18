package feature_test

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const (
	verificationNoticePath = "/email/verify"
	verificationSendPath   = "/email/verification-notification"
	verificationSent       = "A new verification link has been sent to your email address."
)

func TestUnverifiedDashboardAccessAndVerificationResend(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	guest := client.NewBrowser().WithoutRedirects()
	guest.Get(verificationNoticePath).AssertRedirect(loginPath)
	guest.Post(verificationSendPath, nil).AssertRedirect(loginPath)
	guest.GetJSON("/dashboard").AssertUnauthorized()

	client.Post(registerPath, registrationForm(authEmail)).AssertRedirect(verificationNoticePath)
	client.WithoutRedirects().Get("/dashboard?tab=intended").AssertRedirect(verificationNoticePath)
	visit := client.WithHeader("X-Inertia", "true").WithoutRedirects()
	target := "/dashboard?tab=intended"
	response := visit.Get(target)
	if version := response.Header.Get("X-Inertia-Version"); version != "" {
		response = visit.WithHeader("X-Inertia-Version", version).Get(target)
	}
	response.AssertRedirect(verificationNoticePath)
	client.GetJSON("/dashboard").AssertForbidden()
	client.Get("/settings").AssertRedirect("/settings/appearance").AssertAuthenticated()
	client.Get("/settings/password").AssertOK().AssertAuthenticated()

	client.From("https://elsewhere.example/settings").
		Post(verificationSendPath, url.Values{"email": {"different@example.com"}}).
		AssertRedirect(verificationNoticePath).AssertInertia("auth/VerifyEmail").
		AssertProp("email", authEmail).AssertFlash("message.presentation", "alert").
		AssertFlash("message.message", verificationSent)
	client.Get(verificationNoticePath).AssertFlashMissing("message")
	emails.AssertQueuedTimes[auth.VerificationEmail](2)
	link := queuedVerificationLink(t, emails, authEmail)

	client.Get(link.RequestURI()).AssertRedirect("/dashboard?tab=intended").AssertInertia("Dashboard").
		AssertFlash("message.presentation", "toast").AssertFlash("message.tone", "success")
	user := verifiedAccountFromDB(t, client, authEmail)
	client.Travel(time.Minute)
	client.Get(link.RequestURI()).AssertRedirect("/dashboard").AssertFlashMissing("message")
	if after := verifiedAccountFromDB(t, client, authEmail); !after.EmailVerifiedAt.Equal(*user.EmailVerifiedAt) {
		t.Fatal("reopening the link changed the verification timestamp")
	}
	client.Get(verificationNoticePath).AssertRedirect("/dashboard")
	client.Post(verificationSendPath, nil).AssertRedirect("/dashboard").AssertFlashMissing("message")
	client.PostJSON(verificationSendPath, nil).AssertNoContent()
	emails.AssertQueuedTimes[auth.VerificationEmail](2)
}

func TestGuestReturnsToExactSignedVerificationLinkAfterLogin(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	client.Post(registerPath, registrationForm(authEmail)).AssertRedirect(verificationNoticePath)
	link := queuedVerificationLink(t, emails, authEmail)
	client.Post(logoutPath, nil).AssertRedirect("/").AssertGuest()

	client.WithoutRedirects().Get(link.RequestURI()).AssertRedirect(loginPath).
		AssertHeader("Cache-Control", "no-store").AssertHeader("Referrer-Policy", "same-origin")
	client.WithoutRedirects().Post(loginPath, loginForm(authEmail, authPassword)).
		AssertRedirect(link.RequestURI()).AssertHeader("Location", link.String())
	client.WithoutRedirects().Get(link.RequestURI()).AssertRedirect("/dashboard").
		AssertHeader("Cache-Control", "no-store").AssertHeader("Referrer-Policy", "same-origin")
	client.Get("/dashboard").AssertOK().AssertInertia("Dashboard").
		AssertFlash("message.message", "Your email address has been verified.")
	verifiedAccountFromDB(t, client, authEmail)
}

func TestSignedVerificationLinkKeepsPrivacyHeadersOnInertiaReload(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	client.Post(registerPath, registrationForm(authEmail)).AssertRedirect(verificationNoticePath)
	link := queuedVerificationLink(t, emails, authEmail)

	client.WithHeader("X-Inertia", "true").WithHeader("X-Inertia-Version", "stale-assets").
		Get(link.RequestURI()).AssertStatus(http.StatusConflict).
		AssertHeader("X-Inertia-Location", link.String()).
		AssertHeader("Cache-Control", "no-store").AssertHeader("Referrer-Policy", "same-origin")
	client.AssertDatabaseHas("users", db.Values{"email": authEmail, "email_verified_at": nil})
}

func TestHeadDoesNotVerifyEmailOrConsumeIntendedDashboard(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	client.Post(registerPath, registrationForm(authEmail)).AssertRedirect(verificationNoticePath)
	link := queuedVerificationLink(t, emails, authEmail)
	browser := client.WithoutRedirects()
	browser.Get("/dashboard?tab=intended").AssertRedirect(verificationNoticePath)

	browser.Head(link.RequestURI()).AssertNoContent()
	client.AssertDatabaseHas("users", db.Values{"email": authEmail, "email_verified_at": nil})
	browser.Get(link.RequestURI()).AssertRedirect("/dashboard?tab=intended")
	verifiedAccountFromDB(t, client, authEmail)
}

func TestVerificationRejectsTamperedExpiredAndOtherAccountsLinks(t *testing.T) {
	client := tests.New(t).FreezeSecond()
	emails := mailtest.New(client)
	owner := client.Create(factories.User.State(factories.Unverified))
	other := client.Create(factories.User.State(factories.Unverified))
	ownerBrowser := client.ActingAs(&owner)
	ownerBrowser.PostJSON(verificationSendPath, nil).AssertAccepted()
	link := queuedVerificationLink(t, emails, owner.Email)

	otherBrowser := client.NewBrowser().ActingAs(&other)
	otherBrowser.GetJSON(link.RequestURI()).AssertForbidden()
	otherBrowser.Get(link.RequestURI()).AssertRedirect(verificationNoticePath).
		AssertFlash("message.tone", "warning")

	tampered := link.RequestURI() + "&changed=1"
	ownerBrowser.GetJSON(tampered).AssertForbidden().
		AssertHeader("Cache-Control", "no-store").AssertHeader("Referrer-Policy", "same-origin")
	ownerBrowser.Get(tampered).AssertRedirect(verificationNoticePath).AssertFlash("message.tone", "warning")
	ownerBrowser.Travel(time.Hour + time.Second)
	ownerBrowser.GetJSON(link.RequestURI()).AssertForbidden()
	ownerBrowser.Get(link.RequestURI()).AssertRedirect(verificationNoticePath).
		AssertFlash("message.tone", "warning")

	for _, user := range []models.User{owner, other} {
		client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email_verified_at": nil})
	}
}

func TestVerificationSendAndLinkVisitLimitsAreIndependent(t *testing.T) {
	browser := tests.New(t).FreezeSecond()
	emails := mailtest.New(browser)
	browser.Post(registerPath, registrationForm(authEmail)).AssertRedirect(verificationNoticePath)
	for range 5 {
		browser.PostJSON(verificationSendPath, nil).AssertAccepted()
	}
	browser.PostJSON(verificationSendPath, nil).AssertTooManyRequests().AssertHeaderPresent("Retry-After")
	browser.Post(verificationSendPath, nil).AssertRedirect(verificationNoticePath).
		AssertFlash("message.tone", "warning")
	emails.AssertQueuedTimes[auth.VerificationEmail](6)
	link := queuedVerificationLink(t, emails, authEmail)
	browser.WithoutRedirects().Get(link.RequestURI()).AssertRedirect("/dashboard")
	verifiedAccountFromDB(t, browser, authEmail)

	for range 5 {
		browser.WithoutRedirects().Get(link.RequestURI()).AssertRedirect("/dashboard")
	}
	browser.GetJSON(link.RequestURI()).AssertTooManyRequests().AssertHeaderPresent("Retry-After").
		AssertHeader("Cache-Control", "no-store")
	browser.WithoutRedirects().Get(link.RequestURI()).AssertRedirect(verificationNoticePath).
		AssertHeader("Cache-Control", "no-store").AssertHeader("Referrer-Policy", "same-origin")
	browser.Get(verificationNoticePath).AssertRedirect("/dashboard").AssertInertia("Dashboard").
		AssertFlash("message.presentation", "alert").AssertFlash("message.tone", "warning").
		AssertFlash("message.message", "Too many verification link attempts. Please wait and try the link again.")
	browser.Get("/dashboard").AssertFlashMissing("message")
}

func TestVerificationQueueFailureKeepsRegisteredAccountAndSession(t *testing.T) {
	queueError := errors.New("verification queue unavailable")
	client := tests.New(t,
		laraveltest.Queue("unavailable"),
		laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
			options.QueueConnections = map[string]queue.Connection{
				"unavailable": {Driver: failingVerificationQueue{Driver: queue.DiscardDriver, err: queueError}},
			}
		}),
	)
	client.Post(registerPath, registrationForm(authEmail)).
		AssertRedirect(verificationNoticePath).AssertAuthenticated().
		AssertFlash("message.tone", "warning").AssertFlash("message.message",
		"Your account was created, but we couldn't send a verification link. Please try resending it.")
	client.AssertReported(queueError)
	client.AssertDatabaseHas("users", db.Values{"email": authEmail, "email_verified_at": nil})
	client.Post(verificationSendPath, nil).AssertRedirect(verificationNoticePath).
		AssertFlash("message.tone", "warning").
		AssertFlash("message.message", "We couldn't send a verification link. Please try again.")
	client.PostJSON(verificationSendPath, nil).AssertStatus(http.StatusInternalServerError)
	client.Get("/settings/password").AssertOK().AssertAuthenticated()
	client.Post(logoutPath, nil).AssertRedirect("/").AssertGuest()
}

type failingVerificationQueue struct {
	queue.Driver
	err error
}

func (q failingVerificationQueue) Push(context.Context, string, []byte, time.Duration) error {
	return q.err
}

func TestVerificationProviderTreatsASecondWriteForTheSameEmailAsASuccess(t *testing.T) {
	client := tests.New(t).FreezeSecond()
	user := client.Create(factories.User.State(factories.Unverified))
	provider := models.Users{}
	ctx, written := models.ObserveEmailVerification(client.Context())
	if err := provider.MarkEmailAsVerified(ctx, &user); err != nil || !written() {
		t.Fatalf("initial verification: written = %t, error = %v", written(), err)
	}
	initial := verifiedAccountFromDB(t, client, user.Email)

	client.Travel(time.Minute)
	ctx, written = models.ObserveEmailVerification(client.Context())
	if err := provider.MarkEmailAsVerified(ctx, &user); err != nil || written() {
		t.Fatalf("idempotent verification: written = %t, error = %v", written(), err)
	}
	if current := verifiedAccountFromDB(t, client, user.Email); !current.EmailVerifiedAt.Equal(*initial.EmailVerifiedAt) {
		t.Fatal("second verification write changed the timestamp")
	}
}

func TestVerificationProviderDoesNotVerifyChangedEmailFromStaleSnapshot(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))
	current := user
	if err := model.Update(client.Context(), &current, db.Values{"email": "changed@example.com"}); err != nil {
		t.Fatal(err)
	}

	err := (models.Users{}).MarkEmailAsVerified(client.Context(), &user)
	if !errors.Is(err, auth.ErrInvalidVerificationLink) {
		t.Fatalf("verifying stale email: got %v, want invalid verification link", err)
	}
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email": current.Email, "email_verified_at": nil})
}

func queuedVerificationLink(t *testing.T, emails *mailtest.Fake, recipient string) *url.URL {
	t.Helper()
	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) == 0 {
		t.Fatal("no verification mail was queued")
	}
	last := sent[len(sent)-1]
	link, err := url.Parse(last.Mailable.URL)
	if err != nil || !link.IsAbs() || !strings.HasPrefix(link.Path, verificationNoticePath+"/") ||
		link.RawQuery == "" || !last.HasTo(recipient) {
		t.Fatal("queued verification mail did not contain a signed link for its intended recipient")
	}
	return link
}

func verifiedAccountFromDB(t *testing.T, client *laraveltest.Client, email string) models.User {
	t.Helper()
	user, err := model.Query[models.User]().WhereEq("email", email).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !user.HasVerifiedEmail() {
		t.Fatal("verification timestamp was not saved")
	}
	return user
}
