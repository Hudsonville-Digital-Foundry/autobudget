// Package services holds Autobudget's own settings, read from the environment.
package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	// OpenSignups lets anyone create a household from the sign-up screens. Without it, only the
	// first household can be created, which suits an instance for one family.
	OpenSignups bool
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{OpenSignups: env.Bool("AUTOBUDGET_OPEN_SIGNUPS", false)}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
