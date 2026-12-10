package tools

import (
	"context"

	"autobudget/actions"
	"autobudget/models"
)

var cardProperties = map[string]any{
	"name":      map[string]any{"type": "string", "description": "What the card is called, such as Visa."},
	"close_day": map[string]any{"type": "integer", "minimum": 1, "maximum": 31, "description": "The day of the month the statement closes, 31 for the last day."},
	"due_day":   map[string]any{"type": "integer", "minimum": 1, "maximum": 31, "description": "The day of the month the autopay takes the statement balance from the account."},
}

type cardInput struct {
	Name     *string `json:"name"`
	CloseDay *int    `json:"close_day"`
	DueDay   *int    `json:"due_day"`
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

	return d
}

func cardTools() []Tool {
	id := map[string]any{"type": "integer", "description": "The card, from cards_list."}

	return []Tool{
		{
			Name: "cards_list", Title: "List credit cards",
			Description: "The credit cards a budget's account pays off in full by autopay, with each one's statement close and payment days, " +
				"the bills charged to it, the expected statement, and the next autopay date and amount.",
			Schema: object(map[string]any{}), Effect: Read, Run: listCardsTool,
		},
		{
			Name: "cards_create", Title: "Add a credit card",
			Description: "Add a credit card the budget's account pays off by autopay. Then charge bills to it with setasides_update and card_id.",
			Schema:      object(cardProperties, "name", "close_day", "due_day"), Effect: Write, Run: createCardTool,
		},
		{
			Name: "cards_update", Title: "Change a credit card",
			Description: "Rename a card or change its statement close or payment day. Send only the fields to change.",
			Schema:      object(with(cardProperties, map[string]any{"card_id": id}), "card_id"), Effect: Write, Household: true, Run: updateCardTool,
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
		row["next_autopay"], row["next_autopay_amount"] = state.PaymentOn, dollars(state.Payment)
		rows = append(rows, row)
	}

	return map[string]any{"cards": rows}, nil
}

func cardRow(c models.Card) map[string]any {
	return map[string]any{"id": c.ID, "name": c.Name, "close_day": c.CloseDay, "due_day": c.DueDay}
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
	card, err := actions.CreateCard(ctx, b, input.apply(actions.CardDetails{}))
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
	card, err = actions.UpdateCard(ctx, card, input.apply(actions.CardDetailsOf(card)))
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
