package feature_test

import (
	"testing"

	"app/models"
	"app/tests"
)

func TestAppearanceSettingsRequireSignIn(t *testing.T) {
	client := tests.New(t)

	client.Get("/settings").AssertRedirect(loginPath)
	client.Get("/settings/appearance").AssertRedirect(loginPath)
}

func TestSignedInUsersCanOpenAppearanceSettings(t *testing.T) {
	client := tests.New(t)
	user := models.User{ID: 1, Name: "Taylor"}

	client.ActingAs(&user).Get("/settings").AssertRedirect("/settings/appearance")
	client.ActingAs(&user).Get("/settings/appearance").AssertOK().
		AssertInertia("settings/appearance/Edit").
		AssertProp("currentRouteName", "appearance.edit")
}
