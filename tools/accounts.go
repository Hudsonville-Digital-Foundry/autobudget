package tools

import (
	"context"

	"autobudget/actions"
)

func accountTools() []Tool {
	account := map[string]any{"type": "integer", "description": "The bank account, from accounts_list."}

	return []Tool{
		{
			Name: "accounts_list", Title: "List bank accounts",
			Description: "The bank accounts read through SimpleFIN bank sync that the person can see: their own, and any another household member shared. " +
				"Each has its balance, when the bank last reported it, the budgets it checks in after each sync, who connected it, and whether it's shared. " +
				"Also says when each connection last synced and any problem SimpleFIN reported. Another login's account shows only if they shared it.",
			Schema: object(map[string]any{}), Effect: Read, Household: true, Run: listAccountsTool,
		},
		{
			Name: "accounts_list_transactions", Title: "List bank transactions",
			Description: "Recent bank transactions from bank sync in the accounts the person can see, newest first with pending ones on top. Amounts are dollars, " +
				"negative for money out. Use it to spot-check a bill that came in high, find when a transfer landed, or total spending on something.",
			Schema: object(map[string]any{
				"account_id": account,
				"days":       map[string]any{"type": "integer", "minimum": 1, "maximum": 365, "description": "How many days back to look. Defaults to 30."},
				"search":     map[string]any{"type": "string", "description": "Only transactions whose description contains this, ignoring case."},
				"limit":      map[string]any{"type": "integer", "minimum": 1, "maximum": 500, "description": "The most to return. Defaults to 100."},
			}), Effect: Read, Household: true, Run: listTransactionsTool,
		},
		{
			Name: "accounts_link", Title: "Link a bank account to budgets",
			Description: "Set the budgets a bank account checks in after each sync, so their balances stay current without anyone entering them. " +
				"A budget can follow several accounts and adds up its share of each. An account can keep several budgets up to date: " +
				"they split its balance in proportion to what each needs that day. Send the whole list; [] stops it.",
			Schema: object(map[string]any{
				"account_id": account,
				"budget_ids": map[string]any{"type": "array", "items": integer, "description": "The budgets, by ID from budgets_list, or [] for none."},
			}, "account_id", "budget_ids"), Effect: Write, Household: true, Run: linkAccountTool,
		},
		{
			Name: "accounts_share", Title: "Share a bank account with the household",
			Description: "Show a bank account to everyone in the household, so they see its balance and transactions and can link it to their budgets, " +
				"or send shared false to show it only to the person who connected it. Only that person can change it. " +
				"Lets one SimpleFIN connection serve the whole household.",
			Schema: object(map[string]any{
				"account_id": account,
				"shared":     map[string]any{"type": "boolean", "description": "True to show it to the household, false for only the person who connected it."},
			}, "account_id", "shared"), Effect: Write, Household: true, Run: shareAccountTool,
		},
		{
			Name: "accounts_sync", Title: "Sync bank accounts now",
			Description: "Read balances and transactions from SimpleFIN now instead of waiting for the next sync, which runs every few hours. " +
				"Accounts added at SimpleFIN since the last sync come in with their recent history. SimpleFIN allows only a few reads a day, so use it sparingly.",
			Schema: object(map[string]any{}), Effect: Write, Household: true, Run: syncAccountsTool,
		},
	}
}

func listAccountsTool(ctx context.Context, call Call) (any, error) {
	connections, err := actions.BankConnections(ctx, call.User)
	if err != nil {
		return nil, err
	}
	budgets, err := actions.VisibleBudgets(ctx, call.User)
	if err != nil {
		return nil, err
	}
	names := map[int64]string{}
	for _, b := range budgets {
		names[b.ID] = b.Name
	}

	rows := []map[string]any{}
	for _, connection := range connections {
		for _, account := range connection.Accounts {
			row := map[string]any{
				"id": account.ID, "name": account.Name, "bank": account.Bank, "currency": account.Currency,
				"balance": dollars(account.Balance), "balance_at": account.BalanceAt, "last_synced": connection.SyncedAt,
				"budgets": []map[string]any{}, "problem": connection.LastError, "shared": account.Shared, "connected_by": connection.ConnectedBy, "mine": connection.Mine,
			}
			if account.Available != nil {
				row["available"] = dollars(*account.Available)
			}
			linked := []map[string]any{}
			for _, id := range account.BudgetIDs {
				linked = append(linked, map[string]any{"id": id, "name": names[id]})
			}
			row["budgets"] = linked
			rows = append(rows, row)
		}
	}

	return map[string]any{"connected": len(connections) > 0, "accounts": rows}, nil
}

func listTransactionsTool(ctx context.Context, call Call) (any, error) {
	in, err := Input[struct {
		AccountID *int64 `json:"account_id"`
		Days      int    `json:"days"`
		Search    string `json:"search"`
		Limit     int    `json:"limit"`
	}](call)
	if err != nil {
		return nil, err
	}
	transactions, err := actions.BankTransactions(ctx, call.User, actions.TransactionFilter{AccountID: in.AccountID, Days: in.Days, Search: in.Search, Limit: in.Limit})
	if err != nil {
		return nil, err
	}

	rows := []map[string]any{}
	for _, t := range transactions {
		rows = append(rows, map[string]any{
			"account": t.Account, "account_id": t.BankAccountID, "posted_on": t.PostedOn, "pending": t.Pending,
			"amount": dollars(t.Amount), "description": t.Description,
		})
	}

	return map[string]any{"transactions": rows}, nil
}

func linkAccountTool(ctx context.Context, call Call) (any, error) {
	in, err := Input[struct {
		AccountID int64   `json:"account_id"`
		BudgetIDs []int64 `json:"budget_ids"`
	}](call)
	if err != nil {
		return nil, err
	}
	account, err := actions.FindBankAccount(ctx, call.User, in.AccountID)
	if err != nil {
		return nil, err
	}
	account, err = actions.LinkBankAccount(ctx, call.User, account, in.BudgetIDs)
	if err != nil {
		return nil, err
	}

	return map[string]any{"id": account.ID, "name": account.Name, "budget_ids": account.BudgetIDs}, nil
}

func shareAccountTool(ctx context.Context, call Call) (any, error) {
	in, err := Input[struct {
		AccountID int64 `json:"account_id"`
		Shared    bool  `json:"shared"`
	}](call)
	if err != nil {
		return nil, err
	}
	account, err := actions.FindBankAccount(ctx, call.User, in.AccountID)
	if err != nil {
		return nil, err
	}
	account, err = actions.ShareBankAccount(ctx, call.User, account, in.Shared)
	if err != nil {
		return nil, err
	}

	return map[string]any{"id": account.ID, "name": account.Name, "shared": account.Shared}, nil
}

func syncAccountsTool(ctx context.Context, call Call) (any, error) {
	connections, err := actions.BankConnections(ctx, call.User)
	if err != nil {
		return nil, err
	}
	if len(connections) == 0 {
		return nil, InvalidInput("No bank is connected. The person connects one in Settings > Bank sync with a SimpleFIN setup token.")
	}

	for _, connection := range connections {
		if err := actions.SyncBankNow(ctx, &connection.BankConnection); err != nil {
			return nil, err
		}
	}

	return listAccountsTool(ctx, call)
}
