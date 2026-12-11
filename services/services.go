// Package services holds Autobudget's own settings, read from the environment.
package services

import (
	"context"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	// OpenSignups lets anyone create a household from the sign-up screens. Without it, only the
	// first household can be created, which suits an instance for one family.
	OpenSignups bool

	// RateBenchmarks fetches public loan and card rates from FRED once a week to compare debts
	// with. Off, the rates bundled with the release are used.
	RateBenchmarks bool

	// OIDC is single sign-on through an OpenID Connect provider such as Pocket ID. It's off unless
	// an issuer and client ID are set.
	OIDC OIDC
}

type OIDC struct {
	// Name is what the sign-in button calls the provider.
	Name         string
	Issuer       string
	ClientID     string
	ClientSecret string
}

func (o OIDC) Enabled() bool {
	return o.Issuer != "" && o.ClientID != ""
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		OpenSignups:    env.Bool("AUTOBUDGET_OPEN_SIGNUPS", false),
		RateBenchmarks: env.Bool("AUTOBUDGET_RATE_BENCHMARKS", true),
		OIDC: OIDC{
			Name:         env.String("AUTOBUDGET_OIDC_NAME", "single sign-on"),
			Issuer:       strings.TrimSuffix(env.String("AUTOBUDGET_OIDC_ISSUER", ""), "/"),
			ClientID:     env.String("AUTOBUDGET_OIDC_CLIENT_ID", ""),
			ClientSecret: env.String("AUTOBUDGET_OIDC_CLIENT_SECRET", ""),
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
