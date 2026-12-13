package feature_test

import (
	"testing"

	"app/models"
	"app/tests"
)

func TestTheWelcomePageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/?example=ignored").
		AssertOK().
		AssertInertia("Welcome").
		AssertProp("currentRouteName", "home").
		AssertProp("auth.user", nil).
		AssertPropMissing("example").
		AssertPropMissing("test")
}

func TestWelcomeSharesOnlyTheSignedInUserSummary(t *testing.T) {
	client := tests.New(t)
	user := models.User{ID: 9007199254740993, Name: "Taylor", Email: "taylor@example.com", Password: "hash"}

	client.ActingAs(&user).Get("/").
		AssertOK().
		AssertInertia("Welcome").
		AssertProp("auth.user", map[string]string{"id": "9007199254740993", "name": "Taylor"})
}

func TestTheFallbackHasNoNamedRoute(t *testing.T) {
	client := tests.New(t)

	client.Get("/missing").
		AssertNotFound().
		AssertInertia("Error").
		AssertProp("currentRouteName", nil)
}
