package appearance

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Edit(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Settings - Appearance", Description: "Update the appearance settings for this browser."})

	return inertia.Render("settings/appearance/Edit")
}
