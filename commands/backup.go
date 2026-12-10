package commands

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
)

// Backup writes a complete, consistent copy of the SQLite database while the app keeps running,
// for a backup tool to pick up. A live SQLite file can be caught mid-write; this copy can't.
type Backup struct{}

func (*Backup) Name() string        { return "backup" }
func (*Backup) Description() string { return "Write a consistent copy of the SQLite database to a file" }

func (*Backup) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "FILE", Description: "Where to write the copy; it must not exist yet", Required: true}}
}

func (*Backup) Run(ctx context.Context, c *console.Console) error {
	if db.From(ctx).Dialect() != db.SQLite {
		return errors.New("backup copies a SQLite database; for PostgreSQL use pg_dump")
	}
	path, err := filepath.Abs(c.Args[0])
	if err != nil {
		return err
	}
	if _, err := os.Stat(path); err == nil {
		return errors.New(path + " already exists")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, "VACUUM INTO ?", path); err != nil {
		return err
	}
	c.Successf("Wrote %s.", path)

	return nil
}
