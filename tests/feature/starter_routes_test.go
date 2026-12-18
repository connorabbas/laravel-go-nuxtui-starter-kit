package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/tests"
)

func TestTheHealthEndpointResponds(t *testing.T) {
	tests.New(t).Get("/up").AssertOK()
}

func TestExampleBroadcastChannelRequiresSignIn(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"BROADCAST_CONNECTION": "reverb",
		"REVERB_APP_ID":        "test",
		"REVERB_APP_KEY":       "test-key",
		"REVERB_APP_SECRET":    "test-secret",
	}))
	form := map[string]string{"socket_id": "123.456", "channel_name": "private-example-channel"}

	client.PostJSON("/broadcasting/auth", form).AssertForbidden()

	user := client.Create(factories.User)
	client.ActingAs(&user).PostJSON("/broadcasting/auth", form).
		AssertOK().AssertSee("test-key:")

	form["channel_name"] = "private-unknown-channel"
	client.PostJSON("/broadcasting/auth", form).AssertForbidden()
}

func TestLocalFilesystemMountsKeepTheirVisibility(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public", "local"))
	ctx := client.Context()
	const path = "example.txt"

	if err := client.Disk("public").Put(ctx, path, []byte("public example")); err != nil {
		t.Fatal(err)
	}
	privateDisk := client.Disk("local")
	if err := privateDisk.Put(ctx, path, []byte("private example")); err != nil {
		t.Fatal(err)
	}
	privateURL, err := privateDisk.TemporaryURL(ctx, path, time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	client.Get("/storage/" + path).AssertOK().AssertSee("public example")
	client.Get("/storage/private/local/" + path).AssertNotFound().AssertDontSee("private example")
	client.Get(privateURL).AssertOK().AssertSee("private example")
}
