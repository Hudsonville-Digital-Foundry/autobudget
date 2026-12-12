// Package banksyncs reads a bank connection now instead of waiting for the next sync.
package banksyncs

import (
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/handlers/problems"
	"autobudget/models"
)

type Form struct {
	ConnectionID int64 `json:"connection_id"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	connection, err := actions.FindSyncableBankConnection(r, models.CurrentUser(r), form.ConnectionID)
	if err != nil {
		return problems.Response(err)
	}
	if err := actions.SyncBankNow(r, &connection); err != nil {
		return problems.Response(err)
	}
	if connection.LastError != nil {
		return web.Back().With("status", "SimpleFIN reported a problem. See below.")
	}

	return web.Back().With("status", "Synced.")
}
