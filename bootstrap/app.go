package bootstrap

import (
	"net/netip"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/presenters"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	// Proxies (like Traefik) allowed to send X-Forwarded-* headers, read from
	// TRUSTED_PROXIES as comma-separated IPs/CIDRs or "*".
	var proxies []string

	return laravel.Options{
		Configure: func(cfg *config.Config, env *config.Env) {
			proxies = env.List("TRUSTED_PROXIES")
		},
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.TrustedProxies = proxies

			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(web.MiddlewareFunc(verificationLinkHeaders))
			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
			m.Web.Append(web.MiddlewareFunc(encryptSignedInHistory))
		},
		Errors: web.Errors{
			Render:    renderError,
			Respond:   respondToError,
			DontFlash: []string{"token", "code"},
		},
		Views: resources.Views,
		Users: []laravel.UserProvider{laravel.Users[models.User](models.Users{})},

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func encryptSignedInHistory(r *web.Request, next web.Next) *web.Response {
	if auth.Check(r) {
		host := strings.ToLower(strings.TrimSuffix(r.Hostname(), "."))
		ip, _ := netip.ParseAddr(host)
		if r.IsSecure() || host == "localhost" || strings.HasSuffix(host, ".localhost") || ip.IsLoopback() {
			inertia.EncryptHistory(r)
		}
	}

	return next(r)
}

func share(r *web.Request) (inertia.Props, error) {
	var authProps presenters.AuthProps
	if user := models.CurrentUser(r); user != nil {
		authProps.User = &presenters.UserSummary{ID: user.AuthIdentifier(), Name: user.Name}
	}

	var currentRouteName *string
	if name := r.Route().Name; name != "" {
		currentRouteName = &name
	}

	return inertia.Props{
		"name":             config.From(r).App.Name,
		"auth":             authProps,
		"currentRouteName": currentRouteName,
	}, nil
}
