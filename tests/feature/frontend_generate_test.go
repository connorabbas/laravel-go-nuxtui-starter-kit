package feature_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/bootstrap"
	"app/routes"
)

func TestFrontendGenerateUsesLiveRoutesAndChecksBothOutputs(t *testing.T) {
	root := t.TempDir()
	options := bootstrap.Options()
	options.Routes.Web = func(route *routing.Router, cfg *config.Config) {
		routes.Web(route, cfg)
		route.Inertia("/fixture/{slug}", "Welcome").Name("fixture.show")
		route.Post("/fixture/{slug}", func(*web.Request) *web.Response {
			return web.Redirect("/")
		}).Name("fixture.store")
	}
	client := laraveltest.New(t, options,
		laraveltest.Env(map[string]string{"APP_BASE_PATH": root}),
	)
	const types = "resources/js/types/generated.d.ts"
	const routeTable = "resources/js/utils/routes.generated.ts"

	client.Command("frontend:generate --help").
		AssertSuccessful().
		AssertOutputContains("--check")
	client.Command("frontend:generate").AssertSuccessful()
	client.Command("frontend:generate --check").AssertSuccessful()

	routeSource, err := os.ReadFile(filepath.Join(root, routeTable))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(routeSource), `["home"]: { path: "/", methods: ["GET","HEAD"] }`) ||
		!strings.Contains(string(routeSource), `["fixture.show"]: { path: "/fixture/{slug}", methods: ["GET","HEAD"] }`) ||
		!strings.Contains(string(routeSource), `["fixture.store"]: { path: "/fixture/{slug}", methods: ["POST"] }`) ||
		strings.Contains(string(routeSource), "storage.") {
		t.Fatalf("unexpected route table:\n%s", routeSource)
	}

	for _, name := range []string{types, routeTable} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("stale"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	client.Command("frontend:generate --check").
		AssertExitCode(1).
		AssertErrorOutputContains(types).
		AssertErrorOutputContains(routeTable)
	for _, name := range []string{types, routeTable} {
		content, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		if string(content) != "stale" {
			t.Errorf("--check rewrote %s", name)
		}
	}
}

func TestCheckedInFrontendContractsAreCurrent(t *testing.T) {
	client := laraveltest.New(t, bootstrap.Options(), laraveltest.Env(map[string]string{
		"APP_BASE_PATH":    config.Root(),
		"DATABASE_URL":     "",
		"CACHE_STORE":      "memory",
		"SESSION_DRIVER":   "memory",
		"QUEUE_CONNECTION": "sync",
	}))
	client.Command("frontend:generate --check").AssertSuccessful()
}
