package commands

import (
	"context"
	"errors"
	"flag"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"

	"autobudget/actions"
)

// ImportOldApp copies an account from the first Autobudget (Next.js on Neon) into a budget here.
// It reads the old database at OLD_APP_DATABASE_URL and only reports what it would do until it
// gets --write.
type ImportOldApp struct {
	email  string
	into   string
	budget string
	write  bool
}

func (*ImportOldApp) Name() string { return "import:old-app" }
func (*ImportOldApp) Description() string {
	return "Copy paychecks, bills, goals, and the buffer from the first Autobudget"
}
func (*ImportOldApp) Arguments() []laravel.Argument { return nil }

func (i *ImportOldApp) Flags(flags *flag.FlagSet) {
	flags.StringVar(&i.email, "email", "", "The `email` the account used in the old app")
	flags.StringVar(&i.into, "into", "", "The `email` of the login here to import for; defaults to --email")
	flags.StringVar(&i.budget, "budget", "", "The `budget` to import into, by name; defaults to the login's first")
	flags.BoolVar(&i.write, "write", false, "Save the import; without it, only show what it would do")
}

func (i *ImportOldApp) Run(ctx context.Context, c *console.Console) error {
	if i.email == "" {
		return errors.New("give the old app's email with --email")
	}
	if i.into == "" {
		i.into = i.email
	}
	_, account, err := actions.FindOldImportTarget(ctx, i.into, i.budget)
	if err != nil {
		return err
	}
	old, err := actions.ReadOldApp(db.Connection(ctx, "old-app"), i.email)
	if err != nil {
		return err
	}
	report, err := actions.ImportOldApp(ctx, account, old, i.write)
	if err != nil {
		return err
	}

	if i.write {
		c.Successf("Imported into %s:", account.Name)
	} else {
		c.Linef("Would import into %s:", account.Name)
	}
	for _, line := range report.Lines {
		c.Linef("  %s", line)
	}
	if len(report.Skipped) > 0 {
		c.Linef("Left out:")
		for _, line := range report.Skipped {
			c.Linef("  %s", line)
		}
	}
	if !i.write {
		c.Linef("Nothing was saved. Run again with --write to import.")
	} else {
		c.Linef("The old app never stored the account balance, so check in with it, or link the account in Bank sync.")
	}

	return nil
}
