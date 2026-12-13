package tools

import (
	"context"

	"go.laravel.com/numeric"

	"autobudget/actions"
)

func spendingTools() []Tool {
	rule := map[string]any{"type": "integer", "description": "The rule, from spending_list_rules."}

	return []Tool{
		{
			Name: "spending_status", Title: "Spent against planned",
			Description: "What was spent against each variable bill (such as groceries) and goal (such as gifts) for the due date today counts toward, " +
				"from bank transactions matched to them, plus any other bill with spending matched. Each row has planned, spent, and left in dollars " +
				"(left is negative once spending passes the plan), the period that counts (from, through due_on; a one-time goal counts everything), " +
				"and level: close when most of it is spent, over when spending passed it. Spending matched from the budget's own bank account is " +
				"already out of the account, so the plan only sets aside what's left. Say how things stand gently: \"Gifts: $215 left\", not alarms.",
			Schema: object(map[string]any{}), Effect: Read, Run: spendingStatusTool,
		},
		{
			Name: "spending_match", Title: "Match a transaction to bills or goals",
			Description: "Say which bills or goals a bank transaction paid for, replacing what it was matched to before. Find the transaction's ID with " +
				"accounts_list_transactions and the bill or goal's with setasides_list. Send one split for the whole amount (leave its amount out), " +
				"or several when one purchase covered more than one, such as a receipt with groceries and a gift: read the receipt, add up the lines " +
				"for each, share tax and discounts out in proportion, and show the person the split before saving. Parts may add up to less than " +
				"the transaction; the rest stays unmatched. Send splits [] to unmatch it. Amounts are dollars and always positive, also for a " +
				"refund, which takes its amount back off what was spent. Set remember to text from the description, such as KROGER, to match later " +
				"transactions the same way (one split only).",
			Schema: object(map[string]any{
				"transaction_id": map[string]any{"type": "integer", "description": "The transaction, by id from accounts_list_transactions."},
				"splits": map[string]any{"type": "array", "items": object(map[string]any{
					"set_aside_id": map[string]any{"type": "integer", "description": "The bill or goal, from setasides_list."},
					"amount":       with(money, map[string]any{"description": "This part in dollars, such as 84.79. Leave it out with one split for the whole transaction."}),
				}, "set_aside_id")},
				"remember": map[string]any{"type": "string", "description": "Text in the description that later transactions should match on, such as KROGER."},
			}, "transaction_id", "splits"), Effect: Write, Household: true, Run: matchTransactionTool,
		},
		{
			Name: "spending_add_rule", Title: "Match transactions automatically",
			Description: "Match bank transactions whose description contains some text, such as KROGER or COSTCO WHSE, to a bill or goal: the unmatched " +
				"ones from the last 60 days now, and new ones after each bank sync. The longest text that fits wins. Saving the same text again " +
				"points it at the new bill or goal. Only reaches bank accounts the person can see.",
			Schema: object(map[string]any{
				"pattern":      map[string]any{"type": "string", "description": "Text in the bank description, at least three letters. Case doesn't matter."},
				"set_aside_id": map[string]any{"type": "integer", "description": "The bill or goal, from setasides_list."},
			}, "pattern", "set_aside_id"), Effect: Write, Household: true, Run: addRuleTool,
		},
		{
			Name: "spending_list_rules", Title: "List matching rules",
			Description: "The household's rules that match new bank transactions to bills and goals, with the text each looks for and where it sends them.",
			Schema:      object(map[string]any{}), Effect: Read, Household: true, Run: listRulesTool,
		},
		{
			Name: "spending_delete_rule", Title: "Stop a matching rule",
			Description: "Stop a rule matching new transactions. What it already matched stays matched.",
			Schema:      object(map[string]any{"rule_id": rule}, "rule_id"), Effect: Write, Household: true, Run: deleteRuleTool,
		},
	}
}

func spendingStatusTool(ctx context.Context, call Call) (any, error) {
	b, err := actions.LoadBudget(ctx, call.Budget)
	if err != nil {
		return nil, err
	}
	list, err := actions.Spending(ctx, b)
	if err != nil {
		return nil, err
	}

	rows := []map[string]any{}
	for _, s := range list {
		rows = append(rows, map[string]any{
			"set_aside_id": s.ID, "name": s.Name, "kind": s.Kind, "variable": s.Variable, "from": s.From, "due_on": s.DueOn,
			"planned": dollars(s.Planned), "spent": dollars(s.Spent), "left": dollars(s.Left), "transactions": s.Matches, "level": s.Level,
		})
	}

	return map[string]any{"budget": call.Budget.Name, "spending": rows}, nil
}

func matchTransactionTool(ctx context.Context, call Call) (any, error) {
	in, err := Input[struct {
		TransactionID int64 `json:"transaction_id"`
		Splits        []struct {
			SetAsideID int64            `json:"set_aside_id"`
			Amount     *numeric.Decimal `json:"amount"`
		} `json:"splits"`
		Remember string `json:"remember"`
	}](call)
	if err != nil {
		return nil, err
	}
	t, err := actions.FindBankTransaction(ctx, call.User, in.TransactionID)
	if err != nil {
		return nil, err
	}

	splits := []actions.Split{}
	for _, split := range in.Splits {
		amount := t.Amount
		if amount < 0 {
			amount = -amount
		}
		if split.Amount != nil {
			amount = actions.Cents(*split.Amount)
		} else if len(in.Splits) > 1 {
			return nil, InvalidInput("splits: give each part an amount when there's more than one")
		}
		splits = append(splits, actions.Split{SetAsideID: split.SetAsideID, Amount: amount})
	}
	if _, err := actions.MatchTransaction(ctx, call.User, t, splits, in.Remember); err != nil {
		return nil, err
	}

	matched, err := actions.BankTransactions(ctx, call.User, actions.TransactionFilter{AccountID: &t.BankAccountID, Days: 400, Limit: 500})
	if err != nil {
		return nil, err
	}
	for _, row := range matched {
		if row.ID == t.ID {
			return transactionRow(row), nil
		}
	}

	return map[string]any{"id": t.ID}, nil
}

func addRuleTool(ctx context.Context, call Call) (any, error) {
	in, err := Input[struct {
		Pattern    string `json:"pattern"`
		SetAsideID int64  `json:"set_aside_id"`
	}](call)
	if err != nil {
		return nil, err
	}
	s, _, err := actions.FindSetAside(ctx, call.User, in.SetAsideID)
	if err != nil {
		return nil, err
	}
	rule, err := actions.SaveMatchRule(ctx, call.User, in.Pattern, s)
	if err != nil {
		return nil, err
	}

	return map[string]any{"id": rule.ID, "pattern": rule.Pattern, "set_aside_id": s.ID, "set_aside": s.Name}, nil
}

func listRulesTool(ctx context.Context, call Call) (any, error) {
	rules, err := actions.MatchRules(ctx, call.User)
	if err != nil {
		return nil, err
	}
	rows := []map[string]any{}
	for _, rule := range rules {
		rows = append(rows, map[string]any{"id": rule.ID, "pattern": rule.Pattern, "set_aside_id": rule.SetAsideID, "set_aside": rule.SetAside, "budget": rule.Budget})
	}

	return map[string]any{"rules": rows}, nil
}

func deleteRuleTool(ctx context.Context, call Call) (any, error) {
	in, err := Input[struct {
		RuleID int64 `json:"rule_id"`
	}](call)
	if err != nil {
		return nil, err
	}
	rule, err := actions.FindMatchRule(ctx, call.User, in.RuleID)
	if err != nil {
		return nil, err
	}
	if err := actions.DeleteMatchRule(ctx, rule); err != nil {
		return nil, err
	}

	return map[string]any{"deleted": rule.ID, "pattern": rule.Pattern}, nil
}

// transactionRow is a transaction for a tool, with what it paid for.
func transactionRow(t actions.BankTransaction) map[string]any {
	matches := []map[string]any{}
	for _, m := range t.Matches {
		matches = append(matches, map[string]any{"set_aside_id": m.SetAsideID, "name": m.Name, "spent": dollars(m.Amount), "due_on": m.DueOn, "by_rule": m.Rule})
	}

	return map[string]any{
		"id": t.ID, "account": t.Account, "account_id": t.BankAccountID, "posted_on": t.PostedOn, "pending": t.Pending,
		"amount": dollars(t.Amount), "description": t.Description, "matches": matches,
	}
}
