package commands

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"autobudget/actions"
	"autobudget/services"
)

// RefreshRates fetches the public loan and card rates that debts are compared with.
type RefreshRates struct{}

func (*RefreshRates) Name() string { return "rates:refresh" }
func (*RefreshRates) Description() string {
	return "Fetch the latest public loan and card rates from FRED"
}
func (*RefreshRates) Arguments() []laravel.Argument { return nil }

func (*RefreshRates) Run(ctx context.Context, c *console.Console) error {
	if err := actions.RefreshRates(ctx); err != nil {
		return err
	}
	c.Line("Fetched the latest rates.")

	return nil
}

// RefreshDueRates is the tick's function: it fetches once a week unless AUTOBUDGET_RATE_BENCHMARKS
// is off.
func RefreshDueRates(ctx context.Context) error {
	if !services.From(ctx).RateBenchmarks {
		return nil
	}
	due, err := actions.RatesDue(ctx)
	if err != nil || !due {
		return err
	}

	return actions.RefreshRates(ctx)
}
