package tools

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"autobudget/actions"
	"autobudget/models"
)

var setAsideProperties = map[string]any{
	"name":      map[string]any{"type": "string", "description": "What it is, such as Rent, Car insurance, or Christmas."},
	"kind":      map[string]any{"type": "string", "enum": actions.Kinds, "description": "bill for something owed, goal for something saved toward."},
	"amount":    with(money, map[string]any{"description": "Each time it's due, in dollars, such as 612.00. For a variable bill, the usual amount."}),
	"every":     map[string]any{"type": "integer", "minimum": 1, "description": "With unit: every 6 months is every 6, unit month. Ignored for once."},
	"unit":      map[string]any{"type": "string", "enum": actions.Units, "description": "week, month, or year it repeats in, or once for a single date."},
	"next_due":  with(day, map[string]any{"description": "The next date it's due (or the goal's date)."}),
	"variable":  map[string]any{"type": "boolean", "description": "The amount changes from time to time, like electric."},
	"member_id": map[string]any{"type": "integer", "description": "The member who pays for it alone, from members_list; their paycheck must pay into this budget. 0 shares it across the budget's paychecks."},
	"card_id":   map[string]any{"type": "integer", "description": "The credit card it's charged to, from cards_list; it then leaves the account on the card's autopay date. 0 pays it from the account directly."},
	"ends_on": map[string]any{"type": []string{"string", "null"},
		"description": "For a payment plan or loan that ends: its last payment date, such as 2027-03-24. It drops out of the steady transfer after that and archives itself. null repeats for good."},
	"payments_left": map[string]any{"type": "integer", "minimum": 1,
		"description": "Instead of ends_on: how many payments are left, counting the next one."},
	"final_amount": map[string]any{"type": []string{"string", "null"},
		"description": "With an end: the last payment in dollars when it differs from the rest, such as 89.05."},
	"notes": text,
}

// setAsideInput is a set-aside's fields as a model sends them, any of which may be left out.
type setAsideInput struct {
	Name     *string                   `json:"name"`
	Kind     *string                   `json:"kind"`
	Amount   *numeric.Decimal          `json:"amount"`
	Every    *int                      `json:"every"`
	Unit     *string                   `json:"unit"`
	NextDue  *date.Date                `json:"next_due"`
	Variable *bool                     `json:"variable"`
	MemberID *int64                    `json:"member_id"`
	CardID   *int64                    `json:"card_id"`
	EndsOn   optional[date.Date]       `json:"ends_on"`
	Payments *int                      `json:"payments_left"`
	Final    optional[numeric.Decimal] `json:"final_amount"`
	Notes    *string                   `json:"notes"`
}

func (in setAsideInput) apply(d actions.SetAsideDetails) actions.SetAsideDetails {
	if in.Name != nil {
		d.Name = *in.Name
	}
	if in.Kind != nil {
		d.Kind = *in.Kind
	}
	if in.Amount != nil {
		d.Amount = actions.Cents(*in.Amount)
	}
	if in.Every != nil {
		d.Every = *in.Every
	}
	if in.Unit != nil {
		d.Unit = *in.Unit
	}
	if in.NextDue != nil {
		d.NextDue = *in.NextDue
	}
	if in.Variable != nil {
		d.Variable = *in.Variable
	}
	if in.MemberID != nil {
		d.MemberID = in.MemberID
	}
	if in.CardID != nil {
		d.CardID = in.CardID
	}
	if in.Notes != nil {
		d.Notes = in.Notes
	}
	setOptional(in.EndsOn, &d.EndsOn, same[date.Date])
	setOptional(in.Final, &d.FinalAmount, func(v numeric.Decimal) int64 { return actions.Cents(v) })
	if in.Payments != nil && *in.Payments > 0 {
		d.EndAfter(*in.Payments)
	}

	return d
}

func setAsideTools() []Tool {
	id := with(integer, map[string]any{"description": "The set-aside, from setasides_list."})

	return []Tool{
		{
			Name: "setasides_list", Title: "List bills and goals",
			Description: "Every bill and goal the household sets aside for: amount, how often, next due date, who pays it, its monthly cost, " +
				"what it adds to each member's paycheck, and what should already be saved toward its next due date. A payment plan with an end also " +
				"shows its last payment and what's left. Set archived to list removed ones too, including finished plans.",
			Schema: object(map[string]any{"archived": map[string]any{"type": "boolean"}}), Effect: Read, Run: listSetAsidesTool,
		},
		{
			Name: "setasides_create", Title: "Add a bill or goal",
			Description: "Add a bill or goal. Defaults: kind bill, every 1, unit month, shared by everyone. Use budget_try_change first to show the user what it does to their transfer.",
			Schema:      object(setAsideProperties, "name", "amount", "next_due"), Effect: Write, Run: createSetAsideTool,
		},
		{
			Name: "setasides_update", Title: "Change a bill or goal",
			Description: "Change a bill or goal, such as a new amount or due date, or give a payment plan its end (ends_on or payments_left, and final_amount). Send only the fields to change.",
			Schema:      object(with(setAsideProperties, map[string]any{"set_aside_id": id}), "set_aside_id"), Effect: Write, Household: true, Run: updateSetAsideTool,
		},
		{
			Name: "setasides_from_schedule", Title: "Set up a payment plan from its schedule",
			Description: "Turn a payment schedule, such as the list of payments an Affirm, Klarna, or Afterpay plan shows (or one read from a " +
				"screenshot the person shared), into a bill that ends after its last payment. Pass every payment still to come; paid ones are left out. " +
				"All payments but the last must match, and the dates must repeat evenly. With set_aside_id it changes that bill instead of adding one. " +
				"Leave save out first: it returns what it would save and what it does to the steady transfer, without saving. Show that to the person, " +
				"and call again with save true once they confirm. With save and add_to_debts, it also adds the plan to debts as a pay_later loan.",
			Schema: object(map[string]any{
				"name": map[string]any{"type": "string", "description": "What the plan is for, such as eBay (Affirm). Needed for a new bill."},
				"payments": map[string]any{
					"type": "array", "minItems": 1,
					"items":       object(map[string]any{"date": day, "amount": money}, "date", "amount"),
					"description": "The payments, each a date and an amount in dollars.",
				},
				"set_aside_id": with(integer, map[string]any{"description": "An existing bill to give this schedule, from setasides_list."}),
				"member_id":    setAsideProperties["member_id"],
				"card_id":      setAsideProperties["card_id"],
				"save":         map[string]any{"type": "boolean", "description": "Save it. Leave out to preview, and save only after the person confirms."},
				"add_to_debts": map[string]any{"type": "boolean", "description": "With save, also list it under debts as a pay_later loan at 0%, unless one already pays it."},
				"servicer":     map[string]any{"type": "string", "description": "With add_to_debts: who it's paid to, such as Affirm."},
			}, "payments"),
			Effect: Write, Run: fromScheduleTool,
		},
		{
			Name: "setasides_archive", Title: "Remove a bill or goal",
			Description: "Take a bill or goal out of the plan, such as a subscription that was cancelled. It stays on record.",
			Schema:      object(map[string]any{"set_aside_id": id}, "set_aside_id"), Effect: Write, Household: true, Run: archiveSetAsideTool,
		},
	}
}

func listSetAsidesTool(ctx context.Context, call Call) (any, error) {
	input, err := Input[struct {
		Archived bool `json:"archived"`
	}](call)
	if err != nil {
		return nil, err
	}

	b, plan, err := actions.PlanFor(ctx, call.Budget)
	if err != nil {
		return nil, err
	}

	rows := []map[string]any{}
	for i, setAside := range b.SetAsides {
		row := setAsideRow(setAside)
		state := plan.SetAsides[i]
		perPaycheck := map[string]string{}
		for _, member := range b.Members {
			if amount, ok := state.PerPaycheck[member.ID]; ok {
				perPaycheck[member.Name] = dollars(amount)
			}
		}
		row["monthly"], row["per_paycheck"], row["should_have_now"] = dollars(state.Monthly), perPaycheck, dollars(state.ShouldHave)
		if state.LastDue != nil {
			row["last_payment"], row["payments_left"], row["left_to_pay"] = state.LastDue, state.PaymentsLeft, dollars(state.Left)
		}
		rows = append(rows, row)
	}

	if input.Archived {
		archived, err := model.Query[models.SetAside]().WhereEq("budget_id", call.Budget.ID).WhereNotNull("archived_at").OrderBy("name").Get(ctx)
		if err != nil {
			return nil, err
		}
		for _, setAside := range archived {
			rows = append(rows, setAsideRow(setAside))
		}
	}

	return map[string]any{"set_asides": rows}, nil
}

func setAsideRow(s models.SetAside) map[string]any {
	return map[string]any{
		"id": s.ID, "name": s.Name, "kind": s.Kind, "amount": dollars(s.Amount), "every": s.Every, "unit": s.Unit,
		"next_due": s.NextDue, "variable": s.Variable, "member_id": s.MemberID, "card_id": s.CardID, "notes": s.Notes, "archived": s.ArchivedAt != nil,
		"ends_on": s.EndsOn, "final_amount": optionalDollars(s.FinalAmount),
	}
}

func optionalDollars(cents *int64) any {
	if cents == nil {
		return nil
	}

	return dollars(*cents)
}

func createSetAsideTool(ctx context.Context, call Call) (any, error) {
	input, err := Input[setAsideInput](call)
	if err != nil {
		return nil, err
	}

	b, err := actions.LoadBudget(ctx, call.Budget)
	if err != nil {
		return nil, err
	}

	setAside, err := actions.CreateSetAside(ctx, b, input.apply(actions.SetAsideDetails{Kind: "bill", Every: 1, Unit: "month"}))
	if err != nil {
		return nil, err
	}

	return setAsideRow(setAside), nil
}

func updateSetAsideTool(ctx context.Context, call Call) (any, error) {
	input, err := Input[struct {
		setAsideInput `json:",inline"`
		SetAsideID    int64 `json:"set_aside_id"`
	}](call)
	if err != nil {
		return nil, err
	}

	setAside, b, err := activeSetAside(ctx, call.User, input.SetAsideID)
	if err != nil {
		return nil, err
	}

	setAside, err = actions.UpdateSetAside(ctx, b, setAside, input.apply(actions.DetailsOf(setAside)))
	if err != nil {
		return nil, err
	}

	return setAsideRow(setAside), nil
}

func archiveSetAsideTool(ctx context.Context, call Call) (any, error) {
	input, err := Input[struct {
		SetAsideID int64 `json:"set_aside_id"`
	}](call)
	if err != nil {
		return nil, err
	}

	setAside, _, err := activeSetAside(ctx, call.User, input.SetAsideID)
	if err != nil {
		return nil, err
	}

	return map[string]any{"archived": setAside.Name}, actions.ArchiveSetAside(ctx, setAside)
}

// activeSetAside finds a set-aside that's still in its budget's plan, with that budget, whichever
// budget the call named.
func activeSetAside(ctx context.Context, user *models.User, id int64) (models.SetAside, actions.Budget, error) {
	setAside, b, err := actions.FindSetAside(ctx, user, id)
	if err != nil || setAside.ArchivedAt != nil {
		return setAside, b, actions.ErrNotFound
	}

	return setAside, b, nil
}

func fromScheduleTool(ctx context.Context, call Call) (any, error) {
	input, err := Input[struct {
		Name     string `json:"name"`
		Payments []struct {
			Date   date.Date       `json:"date"`
			Amount numeric.Decimal `json:"amount"`
		} `json:"payments"`
		SetAsideID int64  `json:"set_aside_id"`
		MemberID   *int64 `json:"member_id"`
		CardID     *int64 `json:"card_id"`
		Save       bool   `json:"save"`
		AddToDebts bool   `json:"add_to_debts"`
		Servicer   string `json:"servicer"`
	}](call)
	if err != nil {
		return nil, err
	}

	b, err := actions.LoadBudget(ctx, call.Budget)
	if err != nil {
		return nil, err
	}
	d := actions.SetAsideDetails{Name: input.Name}
	var existing models.SetAside
	if input.SetAsideID != 0 {
		existing, b, err = activeSetAside(ctx, call.User, input.SetAsideID)
		if err != nil {
			return nil, err
		}
		d = actions.DetailsOf(existing)
		if input.Name != "" {
			d.Name = input.Name
		}
	}
	if input.MemberID != nil {
		d.MemberID = input.MemberID
	}
	if input.CardID != nil {
		d.CardID = input.CardID
	}

	payments := []actions.Payment{}
	for _, p := range input.Payments {
		payments = append(payments, actions.Payment{On: p.Date, Amount: actions.Cents(p.Amount)})
	}
	past, err := d.FromSchedule(b.Today(ctx), payments)
	if err != nil {
		return nil, err
	}

	comparison, err := actions.TryChange(ctx, b, existing.ID, &d, 0)
	if err != nil {
		return nil, err
	}
	out := map[string]any{
		"bill": setAsideRow(d.Model()), "already_paid_left_out": past,
		"steady_before": dollars(comparison.Before.Steady), "steady_after": dollars(comparison.After.Steady),
		"saved": false,
	}
	if !input.Save {
		out["next_step"] = "Nothing is saved yet. Show the person this bill and the change to their transfer, and call again with save true once they confirm."
		return out, nil
	}

	var saved models.SetAside
	if existing.ID != 0 {
		saved, err = actions.UpdateSetAside(ctx, b, existing, d)
	} else {
		saved, err = actions.CreateSetAside(ctx, b, d)
	}
	if err != nil {
		return nil, err
	}
	out["bill"], out["saved"] = setAsideRow(saved), true

	if input.AddToDebts {
		loan, added, err := actions.AddPayLaterLoan(ctx, call.User, b, saved, input.Servicer)
		if err != nil {
			return nil, err
		}
		out["loan_id"], out["loan_added"] = loan.ID, added
	}

	return out, nil
}
