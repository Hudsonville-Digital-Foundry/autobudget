package feature_test

import (
	"database/sql"
	"path/filepath"
	"testing"

	"go.laravel.com/db"

	"autobudget/tests"
)

func TestBackupWritesACopyOfTheSQLiteDatabase(t *testing.T) {
	dir := t.TempDir()
	c := tests.NewOnFile(t, filepath.Join(dir, "live.sqlite"))
	tests.Household(t, c)
	path := filepath.Join(dir, "copy.sqlite")

	c.CommandArgs([]string{"backup", path}).AssertSuccessful()
	c.CommandArgs([]string{"backup", path}).AssertFailed().AssertErrorOutputContains("already exists")

	copied, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer copied.Close()
	var tables int
	if err := copied.QueryRow("select count(*) from sqlite_master where name = 'set_asides'").Scan(&tables); err != nil {
		t.Fatal(err)
	}
	if tables != 1 {
		t.Fatal("the copy has no set_asides table")
	}
}

func TestBackupRefusesPostgreSQL(t *testing.T) {
	c := tests.New(t)
	if db.From(c.Context()).Dialect() == db.SQLite {
		t.Skip("this run uses SQLite; the SQLite copy is covered above")
	}

	c.CommandArgs([]string{"backup", filepath.Join(t.TempDir(), "copy.sqlite")}).AssertFailed().AssertErrorOutputContains("pg_dump")
}
