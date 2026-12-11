package commands

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"autobudget/actions"
)

// SyncBanks reads every bank connection that hasn't synced in a few hours. The server runs it as
// a tick, so a self-hosted Autobudget needs no separate scheduler.
type SyncBanks struct{}

func (*SyncBanks) Name() string                  { return "bank:sync" }
func (*SyncBanks) Description() string           { return "Sync the bank connections that are due" }
func (*SyncBanks) Arguments() []laravel.Argument { return nil }

func (*SyncBanks) Run(ctx context.Context, c *console.Console) error {
	synced, err := actions.SyncAllBanks(ctx)
	if err != nil {
		return err
	}
	c.Linef("Synced %d bank connections.", synced)

	return nil
}

// SyncDueBanks is the tick's function.
func SyncDueBanks(ctx context.Context) error {
	_, err := actions.SyncAllBanks(ctx)

	return err
}
