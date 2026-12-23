package tools

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"autobudget/actions"
	"autobudget/models"
)

var cardProperties = map[string]any{
	"name":            map[string]any{"type": "string", "description": "What the card is called, such as Visa."},
	"close_day":       map[string]any{"type": "integer", "minimum": 1, "maximum": 31, "description": "The day of the month the statement closes, 31 for the last day."},
	"due_day":         map[string]any{"type": "integer", "minimum": 1, "maximum": 31, "description": "The day of the month the autopay takes the statement balance from the account."},
	"rewards":         map[string]any{"type": "string", "description": "What the card earns, such as 2% cash back. Empty clears it."},
	"annual_fee":      nullableMoney("The yearly fee in dollars, or null for none."),
	"credit_limit":    nullableMoney("The credit limit in dollars, or null."),
	"rate":            nullablePercent("The card's purchase APR as a percent, such as 24.99, or null."),
	"promo_rate":      nullablePercent("An introductory APR as a percent, such as 0, or null. Needs promo_ends_on."),
	"promo_ends_on":   map[string]any{"type": []string{"string", "null"}, "description": "When the introductory rate ends, such as 2027-03-01, or null."},
	"carries_balance": map[string]any{"type": "boolean", "description": "True when the card isn't paid in full each month. Then give rate, balance, and payment."},
	"balance":         nullableMoney("The balance carried from month to month, in dollars. A linked bank account keeps it current instead."),
	"payment":         nullableMoney("What is paid toward the carried balance each month, in dollars."),
	"bank_account_id": map[string]any{"type": []string{"integer", "null"}, "description": "A bank account from accounts_list that keeps the balance current, or null. For a card paid in full, the plan then pays what the card owes on the autopays it belongs to, and plans only bills charged after the sync on top, so don't also add a bill for the card's statement."},
	"shared_with": map[string]any{"type": "array", "items": integer,
		"description": "Other budgets, by ID from budgets_list, whose bills can go on this card too. Each budget sets aside for its own bills " +
			"and the budget the card is in pays the autopay. Send the whole list; [] stops sharing, and bills from a budget it stops sharing with are paid from that budget's account."},
	"debt_plan_id": map[string]any{"type": []string{"integer", "null"},
		"description": "The debt management plan (a debt_plan loan from loans_list) the card is enrolled in, or null. A card in a plan is closed: " +
			"no bills can be charged to it, and its balance counts as part of the plan's, so it leaves the payoff plans and card insights."},
}

func nullableMoney(description string) map[string]any {
	return map[string]any{"type": []string{"string", "null"}, "description": description}
}

func nullablePercent(description string) map[string]any {
	return map[string]any{"type": []string{"string", "number", "null"}, "description": description}
}

type cardInput struct {
	Name           *string                   `json:"name"`
	CloseDay       *int                      `json:"close_day"`
	DueDay         *int                      `json:"due_day"`
	Rewards        *string                   `json:"rewards"`
	AnnualFee      optional[numeric.Decimal] `json:"annual_fee"`
	CreditLimit    optional[numeric.Decimal] `json:"credit_limit"`
	Rate           optional[numeric.Decimal] `json:"rate"`
	PromoRate      optional[numeric.Decimal] `json:"promo_rate"`
	PromoEndsOn    optional[date.Date]       `json:"promo_ends_on"`
	CarriesBalance *bool                     `json:"carries_balance"`
	Balance        optional[numeric.Decimal] `json:"balance"`
	Payment        optional[numeric.Decimal] `json:"payment"`
	BankAccountID  optional[int64]           `json:"bank_account_id"`
	DebtPlanID     optional[int64]           `json:"debt_plan_id"`
	SharedWith     *[]int64                  `json:"shared_with"`
}

func (in cardInput) apply(d actions.CardDetails) actions.CardDetails {
	if in.Name != nil {
		d.Name = *in.Name
	}
	if in.CloseDay != nil {
		d.CloseDay = *in.CloseDay
	}
	if in.DueDay != nil {
		d.DueDay = *in.DueDay
	}
	if in.Rewards != nil {
		d.Rewards = in.Rewards
	}
	if in.CarriesBalance != nil {
		d.CarriesBalance = *in.CarriesBalance
	}
	setOptional(in.AnnualFee, &d.AnnualFee, actions.Cents)
	setOptional(in.CreditLimit, &d.CreditLimit, actions.Cents)
	setOptional(in.Rate, &d.Rate, actions.Rate)
	setOptional(in.PromoRate, &d.PromoRate, actions.Rate)
	setOptional(in.PromoEndsOn, &d.PromoEndsOn, same[date.Date])
	setOptional(in.Balance, &d.Balance, actions.Cents)
	setOptional(in.Payment, &d.Payment, actions.Cents)
	setOptional(in.BankAccountID, &d.BankAccountID, same[int64])
	setOptional(in.DebtPlanID, &d.DebtPlanID, same[int64])
	if in.SharedWith != nil {
		d.SharedWith = append([]int64{}, *in.SharedWith...)
	}

	return d
}

func cardTools() []Tool {
	id := map[string]any{"type": "integer", "description": "The card, from cards_list."}

	return []Tool{
		{
			Name: "cards_list", Title: "List credit cards",
			Description: "The credit cards a budget's bills can go on: the ones its account pays off by autopay, and ones another budget pays that are shared with it " +
				"(budget_id is the budget that pays the autopay, shared_with the others). Each has its statement close and payment days, " +
				"this budget's bills charged to it, the expected open statement and the autopay that pays it (statement_paid_on), and the next autopay date and amount. Between a close and its autopay, the next autopay pays the statement that already closed (next_autopay_pays_statement_closed), not the open one.",
			Schema: object(map[string]any{}), Effect: Read, Run: listCardsTool,
		},
		{
			Name: "cards_create", Title: "Add a credit card",
			Description: "Add a credit card the budget's account pays by autopay. Then charge bills to it with setasides_update and card_id. " +
				"For a card that isn't paid in full each month, set carries_balance with its rate, balance, and monthly payment, and debts_report covers it.",
			Schema: object(cardProperties, "name", "close_day", "due_day"), Effect: Write, Run: createCardTool,
		},
		{
			Name: "cards_update", Title: "Change a credit card",
			Description: "Change a card: its name, statement close or payment day, rewards, fee, limit, rates, or the balance it carries. " +
				"Send only the fields to change, and null to clear one.",
			Schema: object(with(cardProperties, map[string]any{"card_id": id}), "card_id"), Effect: Write, Household: true, Run: updateCardTool,
		},
		{
			Name: "cards_archive", Title: "Remove a credit card",
			Description: "Stop using a card. Bills charged to it are paid from the account directly again.",
			Schema:      object(map[string]any{"card_id": id}, "card_id"), Effect: Write, Household: true, Run: archiveCardTool,
		},
	}
}

func listCardsTool(ctx context.Context, call Call) (any, error) {
	b, plan, err := actions.PlanFor(ctx, call.Budget)
	if err != nil {
		return nil, err
	}

	rows := []map[string]any{}
	for i, card := range b.Cards {
		row := cardRow(card)
		charged := []string{}
		for _, setAside := range b.SetAsides {
			if setAside.CardID != nil && *setAside.CardID == card.ID {
				charged = append(charged, setAside.Name)
			}
		}
		state := plan.Cards[i]
		row["charged"], row["statement_closes"], row["expected_statement"] = charged, state.ClosesOn, dollars(state.Statement)
		row["statement_paid_on"] = state.StatementPaidOn
		row["next_autopay"], row["next_autopay_amount"] = state.PaymentOn, dollars(state.Payment)
		row["next_autopay_pays_statement_closed"] = state.PaymentClosedOn
		rows = append(rows, row)
	}

	return map[string]any{"cards": rows}, nil
}

func cardRow(c models.Card) map[string]any {
	return map[string]any{
		"id": c.ID, "name": c.Name, "close_day": c.CloseDay, "due_day": c.DueDay, "rewards": c.Rewards,
		"annual_fee": dollarsOf(c.AnnualFee), "credit_limit": dollarsOf(c.CreditLimit), "rate": percentOf(c.Rate),
		"promo_rate": percentOf(c.PromoRate), "promo_ends_on": c.PromoEndsOn, "carries_balance": c.CarriesBalance,
		"balance": dollarsOf(c.Balance), "payment": dollarsOf(c.Payment), "bank_account_id": c.BankAccountID, "debt_plan_id": c.DebtPlanID,
		"budget_id": c.BudgetID, "shared_with": c.SharedWith,
	}
}

func dollarsOf(cents *int64) any {
	if cents == nil {
		return nil
	}

	return dollars(*cents)
}

func percentOf(rate *int64) any {
	if rate == nil {
		return nil
	}

	return actions.Percent(*rate).String()
}

func createCardTool(ctx context.Context, call Call) (any, error) {
	input, err := Input[cardInput](call)
	if err != nil {
		return nil, err
	}

	b, err := actions.LoadBudget(ctx, call.Budget)
	if err != nil {
		return nil, err
	}
	card, err := actions.CreateCard(ctx, call.User, b, input.apply(actions.CardDetails{}))
	if err != nil {
		return nil, err
	}

	return cardRow(card), nil
}

func updateCardTool(ctx context.Context, call Call) (any, error) {
	input, err := Input[struct {
		cardInput `json:",inline"`
		CardID    int64 `json:"card_id"`
	}](call)
	if err != nil {
		return nil, err
	}

	card, _, err := actions.FindCard(ctx, call.User, input.CardID)
	if err != nil {
		return nil, err
	}
	card, err = actions.UpdateCard(ctx, call.User, card, input.apply(actions.CardDetailsOf(card)))
	if err != nil {
		return nil, err
	}

	return cardRow(card), nil
}

func archiveCardTool(ctx context.Context, call Call) (any, error) {
	input, err := Input[struct {
		CardID int64 `json:"card_id"`
	}](call)
	if err != nil {
		return nil, err
	}

	card, _, err := actions.FindCard(ctx, call.User, input.CardID)
	if err != nil {
		return nil, err
	}

	return map[string]any{"archived": card.Name}, actions.ArchiveCard(ctx, card)
}
