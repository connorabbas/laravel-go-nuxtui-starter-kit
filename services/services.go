package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/web"
)

type Services struct {
	Routes func() []web.Route
}

func New(_ *config.Env, app *laravel.App) Services {
	return Services{Routes: app.Routes}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
