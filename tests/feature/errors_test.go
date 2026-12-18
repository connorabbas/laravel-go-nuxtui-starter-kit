package feature_test

import (
	"errors"
	"net/http"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
	"go.laravel.com/webtest"

	"app/presenters"
	"app/tests"
)

func TestExpiredInertiaFormFlashesOnTheFirstDocumentResponse(t *testing.T) {
	client := tests.New(t)
	initial := client.Get(loginPath).AssertOK()
	staleToken := initial.Cookie("XSRF-TOKEN").Value
	browser := client.NewBrowser()
	destination := initial.Request.Root() + loginPath + "?from=expired"
	expiredRequest(browser).From(destination).WithHeader("X-XSRF-TOKEN", staleToken).
		Post(loginPath, nil).
		AssertStatus(http.StatusSeeOther).AssertHeader("Location", destination)

	first := assertExpiryAlert(t, browser.Get(loginPath+"?from=expired"))
	browser.Get(loginPath + "?from=expired").AssertOK().AssertFlashMissing("message")

	expiredRequest(browser).From(destination).Post(loginPath, nil).AssertStatus(http.StatusSeeOther)
	if second := assertExpiryAlert(t, browser.Get(loginPath)); second.ID == first.ID {
		t.Fatal("distinct flashes share an ID")
	}
}

func TestExpiryNoticeSurvivesTheGuestRedirect(t *testing.T) {
	client := tests.New(t)
	createVerifiedAccount(t, client, authEmail)
	client.Post(loginPath, loginForm(authEmail, authPassword)).AssertAuthenticated()
	dashboard := client.Get("/dashboard").AssertOK()
	staleToken := dashboard.Cookie("XSRF-TOKEN").Value

	guest := client.NewBrowser()
	expiredRequest(guest).From(dashboard.Request.FullURL()).WithHeader("X-XSRF-TOKEN", staleToken).
		Post(logoutPath, nil).AssertStatus(http.StatusSeeOther).AssertRedirect("/dashboard")

	guest.WithoutRedirects().Get("/dashboard").AssertRedirect(loginPath)
	assertExpiryAlert(t, guest.Get(loginPath))
	guest.Get(loginPath).AssertOK().AssertFlashMissing("message")
}

func TestExpiredInertiaFormRejectsOffOriginReturnURLs(t *testing.T) {
	client := tests.New(t)
	for _, referer := range []string{"https://elsewhere.example/login", "//elsewhere.example/login", "https://user@"} {
		browser := client.NewBrowser()
		expiredRequest(browser).From(referer).Post(loginPath, nil).
			AssertStatus(http.StatusSeeOther).AssertRedirect(loginPath)
	}

	client.Get(registerPath).AssertOK()
	expiredRequest(client).From("https://elsewhere.example/login").Post(registerPath, nil).
		AssertStatus(http.StatusSeeOther).AssertRedirect(registerPath)
}

func TestTokenMismatchWithoutAnInertiaVisitStillReturnsForbidden(t *testing.T) {
	client := tests.New(t).WithHeader("Sec-Fetch-Site", "")
	client.Post(loginPath, nil).AssertForbidden()
	client.WithHeader("X-Inertia", "true").PostJSON(loginPath, nil).AssertForbidden().
		AssertHeaderContains("Content-Type", "application/json")
	client.Get(loginPath).AssertOK().AssertFlashMissing("message")
}

func TestWebErrorPagesPreserveStatusAndAPIErrorResponses(t *testing.T) {
	client := tests.New(t, errorRoutes, laraveltest.Env(map[string]string{"APP_DEBUG": "false"}))
	client.Get("/missing-web-page").AssertNotFound().AssertInertia("Error").
		AssertProp("error.status", 404).AssertProp("error.message", "Not Found")
	client.WithHeader("X-Inertia", "true").Post("/test-forbidden", nil).
		AssertForbidden().AssertHeader("X-Inertia", "true").AssertInertia("Error").
		AssertProp("error.status", 403).AssertFlashMissing("message")
	client.Get("/test-unexpected-error").AssertStatus(500).AssertInertia("Error").
		AssertProp("error.status", 500).AssertProp("error.message", "Server Error")
	client.GetJSON("/api/missing-api-page").AssertNotFound().AssertJSONPath("message", "Not Found")
	client.GetJSON("/api/test-unexpected-error").AssertStatus(500).AssertJSONPath("message", "Server Error")
}

func TestInertiaMutationServerErrorsReturnAToastOutsideDebug(t *testing.T) {
	client := tests.New(t, errorRoutes, laraveltest.Env(map[string]string{"APP_DEBUG": "false"}))
	inertia := client.WithHeader("X-Inertia", "true")
	inertia.Post("/test-unexpected-error", nil).AssertStatus(500).
		AssertHeaderMissing("X-Inertia").AssertHeaderMissing("Location").
		AssertJSONPath("errorToast", "An unexpected error occurred. Please try again.").
		AssertDontSee("internal test failure")
	inertia.Patch("/test-unexpected-error", nil).AssertStatus(503).
		AssertJSONPath("errorToast", "An unexpected error occurred. Please try again.")
	client.Post("/test-unexpected-error", nil).AssertStatus(500).AssertInertia("Error")
	inertia.PostJSON("/api/test-unexpected-error", nil).AssertStatus(500).
		AssertJSONPath("message", "Server Error").AssertDontSee("errorToast")
}

func TestDebugServerErrorsKeepTheFrameworkPage(t *testing.T) {
	client := tests.New(t, errorRoutes, laraveltest.Env(map[string]string{"APP_DEBUG": "true"}))
	client.Get("/test-unexpected-error").AssertStatus(500).
		AssertHeaderMissing("X-Inertia").AssertDontSee("data-page")
	client.WithHeader("X-Inertia", "true").Post("/test-unexpected-error", nil).AssertStatus(500).
		AssertHeaderContains("Content-Type", "text/html").AssertDontSee("errorToast")
}

func expiredRequest(client *laraveltest.Client) *laraveltest.Client {
	return client.WithoutRedirects().WithHeader("X-Inertia", "true").WithHeader("Sec-Fetch-Site", "")
}

func assertExpiryAlert(t *testing.T, response *webtest.Response) presenters.Flash {
	t.Helper()
	response.AssertOK().AssertHeaderContains("Content-Type", "text/html").AssertInertia("auth/Login").
		AssertPropMissing("status").
		AssertFlash("message.presentation", "alert").
		AssertFlash("message.tone", "warning").
		AssertFlash("message.message", "The page expired. Please try again.")
	message := response.Flash[presenters.Flash]("message")
	if message.ID == "" {
		t.Fatal("expiry alert has no ID")
	}
	return message
}

var errorRoutes = laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
	webRoutes, apiRoutes := options.Routes.Web, options.Routes.API
	unexpected := func(*web.Request) *web.Response {
		return web.Abort(http.StatusInternalServerError)
	}
	options.Routes.Web = func(routes *routing.Router, cfg *config.Config) {
		webRoutes(routes, cfg)
		routes.Get("/test-unexpected-error", unexpected)
		routes.Post("/test-unexpected-error", func(*web.Request) *web.Response {
			return web.Fail(errors.New("internal test failure"))
		})
		routes.Patch("/test-unexpected-error", func(*web.Request) *web.Response {
			return web.Abort(http.StatusServiceUnavailable)
		})
		routes.Post("/test-forbidden", func(*web.Request) *web.Response {
			return web.Abort(http.StatusForbidden)
		})
	}
	options.Routes.API = func(routes *routing.Router, cfg *config.Config) {
		apiRoutes(routes, cfg)
		routes.Get("/test-unexpected-error", unexpected)
		routes.Post("/test-unexpected-error", unexpected)
	}
})
