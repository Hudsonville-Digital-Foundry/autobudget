package commands

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"autobudget/actions"
)

// PaydayEmails sends the morning-of-payday emails that are due. The server runs it every few
// minutes as a tick, so a self-hosted Autobudget needs no separate scheduler.
type PaydayEmails struct{}

func (*PaydayEmails) Name() string                  { return "payday:email" }
func (*PaydayEmails) Description() string           { return "Send the payday emails that are due now" }
func (*PaydayEmails) Arguments() []laravel.Argument { return nil }

func (*PaydayEmails) Run(ctx context.Context, c *console.Console) error {
	sent, err := actions.SendPaydayReminders(ctx)
	if err != nil {
		return err
	}
	c.Linef("Sent %d payday emails.", sent)

	return nil
}

// SendPaydayEmails is the tick's function.
func SendPaydayEmails(ctx context.Context) error {
	_, err := actions.SendPaydayReminders(ctx)

	return err
}

// ArchiveEndedPlans is the tick's function: it archives bills whose last payment has passed.
func ArchiveEndedPlans(ctx context.Context) error {
	_, err := actions.ArchiveEndedSetAsides(ctx)

	return err
}
