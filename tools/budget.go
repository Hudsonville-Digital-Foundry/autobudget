package tools

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"autobudget/actions"
	"autobudget/budget"
	"autobudget/models"
)

func budgetTools() []Tool {
	return []Tool{
		{
			Name: "budget_status", Title: "Budget status",
			Description: "The household's plan today: what each member moves to the bills account on their next payday (amount, and the steady " +
				"amount once catch-up ends), the status (on_track, ahead, or short), how much short or ahead, money needed before the next " +
				"payday, the estimated bills account balance, the date today's balance covers bills through, the cushion, and every payday " +
				"and due date in the next 60 days with the expected balance after each. Amounts are dollars. Start here.",
			Schema: object(map[string]any{}), Effect: Read, Run: statusTool,
		},
		{
			Name: "budget_forecast", Title: "Budget forecast",
			Description: "The bills account a year ahead: each month's lowest and ending balance if every transfer is made, and every planned " +
				"paycheck transfer with its catch-up. Use it for longer-range questions and reports.",
			Schema: object(map[string]any{}), Effect: Read, Run: forecastTool,
		},
		{
			Name: "budget_history", Title: "Budget history",
			Description: "Past check-ins, newest first: the bills account balance recorded each time, and what the plan said then (status, " +
				"short or ahead by, and the total transfer for the next paydays). Use it to see how the account has tracked over time.",
			Schema: object(map[string]any{
				"since": with(day, map[string]any{"description": "Only check-ins on or after this date."}),
				"limit": map[string]any{"type": "integer", "minimum": 1, "maximum": 500, "description": "At most this many, 100 by default."},
			}),
			Effect: Read, Run: historyTool,
		},
		{
			Name: "budget_try_change", Title: "Try a change",
			Description: "What adding, changing, or removing a set-aside would do to each member's steady transfer and next transfer, " +
				"without saving anything. Pass set_aside to add one, set_aside with replaces to change one, or remove alone to take one out.",
			Schema: object(map[string]any{
				"set_aside": object(setAsideProperties),
				"replaces":  with(integer, map[string]any{"description": "The set-aside that set_aside changes, from setasides_list."}),
				"remove":    with(integer, map[string]any{"description": "A set-aside to take out, from setasides_list."}),
			}),
			Effect: Read, Run: tryChangeTool,
		},
		{
			Name: "checkins_record", Title: "Record the bills account balance",
			Description: "Record what is in the bills account now (or at the end of `on`, a past date), after any transfer that landed that " +
				"day. The plan starts from the latest check-in, so this is what keeps the status honest. Returns the plan with it.",
			Schema: object(map[string]any{
				"balance": money,
				"on":      with(day, map[string]any{"description": "The day the balance is from, today if left out."}),
				"note":    text,
			}, "balance"),
			Effect: Write, Run: recordCheckInTool,
		},
	}
}

func statusTool(ctx context.Context, call Call) (any, error) {
	b, plan, err := actions.PlanFor(ctx, call.User.HouseholdID)
	if err != nil {
		return nil, err
	}

	return statusOf(b, plan), nil
}

func statusOf(b actions.Budget, plan budget.Plan) map[string]any {
	transfers := []map[string]any{}
	for _, transfer := range plan.Transfers {
		transfers = append(transfers, map[string]any{
			"member_id": transfer.MemberID, "member": transfer.Name, "payday": transfer.Payday,
			"amount": dollars(transfer.Amount), "steady": dollars(transfer.Steady), "catch_up_paydays": transfer.CatchUpPaydays,
		})
	}

	timeline := []map[string]any{}
	for _, event := range plan.Timeline {
		timeline = append(timeline, map[string]any{
			"date": event.Date, "kind": event.Kind, "label": event.Label, "amount": dollars(event.Amount), "balance_after": dollars(event.Balance),
		})
	}

	status := map[string]any{
		"status":            plan.Status,
		"short_by":          dollars(plan.ShortBy),
		"ahead_by":          dollars(plan.AheadBy),
		"needed_now":        dollars(plan.NowNeeded),
		"estimated_balance": dollars(plan.EstimatedBalance),
		"balance_from":      plan.BalanceOn,
		"covered_through":   plan.CoveredThrough,
		"cushion":           dollars(plan.Cushion),
		"steady_total":      dollars(plan.SteadyTotal),
		"transfers":         transfers,
		"next_60_days":      timeline,
		"household":         b.Household.Name,
	}

	return status
}

func forecastTool(ctx context.Context, call Call) (any, error) {
	_, plan, err := actions.PlanFor(ctx, call.User.HouseholdID)
	if err != nil {
		return nil, err
	}

	months := []map[string]any{}
	for _, month := range plan.Months {
		months = append(months, map[string]any{"month": month.Month, "lowest": dollars(month.Lowest), "end": dollars(month.End)})
	}
	paychecks := []map[string]any{}
	for _, paycheck := range plan.Paychecks {
		paychecks = append(paychecks, map[string]any{
			"member_id": paycheck.MemberID, "date": paycheck.Date, "amount": dollars(paycheck.Amount), "catch_up": dollars(paycheck.CatchUp),
		})
	}

	return map[string]any{"cushion": dollars(plan.Cushion), "months": months, "paychecks": paychecks}, nil
}

func historyTool(ctx context.Context, call Call) (any, error) {
	input, err := Input[struct {
		Since *date.Date `json:"since"`
		Limit int        `json:"limit"`
	}](call)
	if err != nil {
		return nil, err
	}

	limit := input.Limit
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	query := model.Query[models.CheckIn]().WhereEq("household_id", call.User.HouseholdID)
	if input.Since != nil {
		query = query.Where("on_date", ">=", *input.Since)
	}
	checkIns, err := query.OrderByDesc("on_date").OrderByDesc("id").Limit(limit).Get(ctx)
	if err != nil {
		return nil, err
	}

	rows := []map[string]any{}
	for _, checkIn := range checkIns {
		rows = append(rows, map[string]any{
			"on": checkIn.On, "balance": dollars(checkIn.Balance), "status": checkIn.Status, "short_by": dollars(checkIn.ShortBy),
			"ahead_by": dollars(checkIn.AheadBy), "transfer": dollars(checkIn.Transfer), "note": checkIn.Note,
		})
	}

	return map[string]any{"check_ins": rows}, nil
}

func tryChangeTool(ctx context.Context, call Call) (any, error) {
	input, err := Input[struct {
		SetAside *setAsideInput `json:"set_aside"`
		Replaces int64          `json:"replaces"`
		Remove   int64          `json:"remove"`
	}](call)
	if err != nil {
		return nil, err
	}

	b, err := actions.LoadBudget(ctx, call.User.HouseholdID)
	if err != nil {
		return nil, err
	}

	var details *actions.SetAsideDetails
	if input.SetAside != nil {
		base := actions.SetAsideDetails{Kind: "bill", Every: 1, Unit: "month"}
		if input.Replaces != 0 {
			existing, err := actions.FindSetAside(ctx, b.Household.ID, input.Replaces)
			if err != nil {
				return nil, actions.ErrNotFound
			}
			base = actions.DetailsOf(existing)
		}
		d := input.SetAside.apply(base)
		details = &d
	}

	comparison, err := actions.TryChange(ctx, b, input.Replaces, details, input.Remove)
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"steady_before": dollars(comparison.Before.Steady), "steady_after": dollars(comparison.After.Steady),
		"next_transfers_before": transferList(comparison.Before.Transfers), "next_transfers_after": transferList(comparison.After.Transfers),
		"status_before": comparison.Before.Status, "status_after": comparison.After.Status,
	}, nil
}

func recordCheckInTool(ctx context.Context, call Call) (any, error) {
	input, err := Input[struct {
		Balance *numeric.Decimal `json:"balance"`
		On      *date.Date       `json:"on"`
		Note    *string          `json:"note"`
	}](call)
	if err != nil {
		return nil, err
	}
	if input.Balance == nil {
		return nil, InvalidInput("balance is required")
	}

	b, err := actions.LoadBudget(ctx, call.User.HouseholdID)
	if err != nil {
		return nil, err
	}

	var on date.Date
	if input.On != nil {
		on = *input.On
	}
	checkIn, plan, err := actions.RecordCheckIn(ctx, b, &call.User.ID, actions.Cents(*input.Balance), on, input.Note)
	if err != nil {
		return nil, err
	}

	return map[string]any{"recorded": map[string]any{"on": checkIn.On, "balance": dollars(checkIn.Balance)}, "plan": statusOf(b, plan)}, nil
}

func transferList(transfers []budget.Transfer) []map[string]any {
	list := []map[string]any{}
	for _, transfer := range transfers {
		list = append(list, map[string]any{"member": transfer.Name, "payday": transfer.Payday, "amount": dollars(transfer.Amount), "steady": dollars(transfer.Steady)})
	}

	return list
}

func dollars(cents int64) string {
	return actions.Dollars(cents).String()
}
