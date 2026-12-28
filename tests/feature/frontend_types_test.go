package feature_test

import (
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/internal/frontendcontracts"
	"app/tests/feature/testdata/wire"
)

func TestGeneratedTypesMatchInertiaPageProps(t *testing.T) {
	source, err := frontendcontracts.RenderPresenterTypes("app/tests/feature/testdata/wire")
	if err != nil {
		t.Fatal(err)
	}
	for _, declaration := range []string{
		"export interface Page", "id: string;", "heading: string;", "recordedAt: string;",
		"optional?: string;", "nullable: string | null;",
	} {
		if !strings.Contains(string(source), declaration) {
			t.Errorf("missing %q in generated declarations:\n%s", declaration, source)
		}
	}
	if strings.Contains(string(source), "Hidden") || strings.Contains(string(source), "Title:") {
		t.Errorf("ignored or renamed field leaked into declarations:\n%s", source)
	}

	client := laraveltest.New(t, laravel.Options{
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/", func(*web.Request) *web.Response {
				page := wire.Page{
					ID: "9007199254740993", Title: "Example", Hidden: "private",
					Recorded: time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC),
				}
				return inertia.Render("Welcome", inertia.Props{
					"id":         page.ID,
					"heading":    page.Title,
					"recordedAt": page.Recorded,
					"nullable":   page.Nullable,
				})
			})
		}},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(inertia.Middleware{Version: func(*web.Request) string { return "" }})
		},
	}, laraveltest.Env(map[string]string{
		"DATABASE_URL":     "",
		"CACHE_STORE":      "memory",
		"MAIL_MAILER":      "log",
		"SESSION_DRIVER":   "memory",
		"QUEUE_CONNECTION": "sync",
	}))
	client.WithHeader("X-Inertia", "true").Get("/").
		AssertOK().
		AssertInertia("Welcome").
		AssertProp("id", "9007199254740993").
		AssertProp("heading", "Example").
		AssertProp("recordedAt", "2026-12-11T00:00:00Z").
		AssertProp("nullable", nil).
		AssertPropMissing("optional").
		AssertPropMissing("Hidden").
		AssertPropMissing("Title")
}
