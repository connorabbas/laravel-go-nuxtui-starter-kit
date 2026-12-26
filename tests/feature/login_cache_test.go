package feature_test

import (
	"context"
	"errors"
	"testing"

	"go.laravel.com/cache"
	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

type failingForgetStore struct {
	*cache.MemoryStore
	failed bool
}

func (s *failingForgetStore) Forget(context.Context, string) error {
	s.failed = true
	return errors.New("cache unavailable")
}

func TestLoginFailsWhenClearingTheRateLimitFails(t *testing.T) {
	store := &failingForgetStore{MemoryStore: cache.NewMemoryStore()}
	options := bootstrap.Options()
	options.Cache = store
	client := laraveltest.New(t, options,
		laraveltest.Env(map[string]string{
			"APP_ENV":           "testing",
			"APP_DEBUG":         "true",
			"BCRYPT_ROUNDS":     "4",
			"INERTIA_SSR":       "false",
			"OTEL_SDK_DISABLED": "true",
			"SESSION_DRIVER":    "memory",
		}),
		laraveltest.RefreshDatabase,
	)

	createVerifiedAccount(t, client, authEmail)
	client.Post(loginPath, loginForm(authEmail, authPassword)).
		AssertInternalServerError().
		AssertGuest()
	if !store.failed {
		t.Fatal("expected clearing the login rate limit to fail")
	}
	client.Get("/dashboard").AssertRedirect(loginPath)
}
