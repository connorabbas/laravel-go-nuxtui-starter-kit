package welcome

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Home", Description: "A Laravel for Go starter kit with Inertia, Vue, TypeScript, and Nuxt UI."})

	return inertia.Render("Welcome")
}
