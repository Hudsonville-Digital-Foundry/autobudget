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
			Description: "The person's own bank accounts read through SimpleFIN bank sync, with each one's balance, when the bank last reported it, " +
				"and the budget it checks in after each sync. Also says when each connection last synced and any problem SimpleFIN reported. " +
				"Empty when the person hasn't connected a bank. Other logins' bank accounts never show.",
			Schema: object(map[string]any{}), Effect: Read, Household: true, Run: listAccountsTool,
		},
		{
			Name: "accounts_list_transactions", Title: "List bank transactions",
			Description: "The person's own recent bank transactions from bank sync, newest first with pending ones on top. Amounts are dollars, " +
				"negative for money out. Use it to spot-check a bill that came in high, find when a transfer landed, or total spending on something.",
			Schema: object(map[string]any{
				"account_id": account,
				"days":       map[string]any{"type": "integer", "minimum": 1, "maximum": 365, "description": "How many days back to look. Defaults to 30."},
				"search":     map[string]any{"type": "string", "description": "Only transactions whose description contains this, ignoring case."},
				"limit":      map[string]any{"type": "integer", "minimum": 1, "maximum": 500, "description": "The most to return. Defaults to 100."},
			}), Effect: Read, Household: true, Run: listTransactionsTool,
		},
		{
			Name: "accounts_link", Title: "Link a bank account to a budget",
			Description: "Make a bank account check in a budget after each sync, so the budget's balance stays current without anyone entering it. " +
				"A budget follows one bank account. Send budget_id null to stop.",
			Schema: object(map[string]any{
				"account_id": account,
				"budget_id":  map[string]any{"type": []string{"integer", "null"}, "description": "The budget, from budgets_list, or null for none."},
			}, "account_id", "budget_id"), Effect: Write, Household: true, Run: linkAccountTool,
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
				"budget": nil, "problem": connection.LastError,
			}
			if account.Available != nil {
				row["available"] = dollars(*account.Available)
			}
			if account.BudgetID != nil {
				row["budget"] = map[string]any{"id": *account.BudgetID, "name": names[*account.BudgetID]}
			}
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
		AccountID int64  `json:"account_id"`
		BudgetID  *int64 `json:"budget_id"`
	}](call)
	if err != nil {
		return nil, err
	}
	account, err := actions.FindBankAccount(ctx, call.User, in.AccountID)
	if err != nil {
		return nil, err
	}
	account, err = actions.LinkBankAccount(ctx, call.User, account, in.BudgetID)
	if err != nil {
		return nil, err
	}

	return map[string]any{"id": account.ID, "name": account.Name, "budget_id": account.BudgetID}, nil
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
