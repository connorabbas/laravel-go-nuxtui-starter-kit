package settings

import "go.laravel.com/web"

func Show(*web.Request) *web.Response {
	return web.RedirectRoute("appearance.edit")
}
