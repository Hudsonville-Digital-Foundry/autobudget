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
			Description: "A budget's plan today: what each member's paycheck puts into its account on their next payday (amount, the steady " +
				"amount once catch-up ends, their direct-deposit split if they have one, and what to transfer by hand on top), the status " +
				"(on_track, ahead, or short), how much short or ahead, money needed before the next payday, the estimated balance, the date " +
				"today's balance covers bills through, the cushion, split_changes (deposit splits that no longer match the steady amount, " +
				"to raise or lower at the employer), cards (each card's open statement and the autopay that pays it, and the next autopay, which pays the last closed statement when that isn't paid yet), and every payday and due date in the next 60 days with the expected balance after " +
				"each. Amounts are dollars. Start here; budgets_list shows every budget at once.",
			Schema: object(map[string]any{}), Effect: Read, Run: statusTool,
		},
		{
			Name: "budget_forecast", Title: "Budget forecast",
			Description: "The bills account a year ahead: each month's lowest and ending balance if every transfer is made, every planned " +
				"paycheck transfer with its steady part and catch-up, and the days the steady transfer drops as payment plans end. Use it for longer-range questions and reports.",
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
				"paychecks": map[string]any{
					"type": "array",
					"description": "Optional: what paychecks that vary came to, each at its latest payday on or before `on`. " +
						"Builds the range members_pay_history shows.",
					"items": object(map[string]any{
						"member_id": with(integer, map[string]any{"description": "The member, from members_list."}),
						"amount":    with(money, map[string]any{"description": "The check's take-home."}),
					}, "member_id", "amount"),
				},
			}, "balance"),
			Effect: Write, Run: recordCheckInTool,
		},
	}
}

func statusTool(ctx context.Context, call Call) (any, error) {
	b, plan, err := actions.PlanFor(ctx, call.Budget)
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
			"deposit_split": depositSplit(transfer.Deposit), "move_by_hand": dollars(max(transfer.Amount-transfer.Deposit, 0)),
		})
	}

	timeline := []map[string]any{}
	for _, event := range plan.Timeline {
		timeline = append(timeline, map[string]any{
			"date": event.Date, "kind": event.Kind, "label": event.Label, "amount": dollars(event.Amount), "balance_after": dollars(event.Balance),
		})
	}

	advice := []map[string]any{}
	for _, change := range plan.SplitChanges {
		advice = append(advice, map[string]any{"member_id": change.MemberID, "member": change.Name, "split": dollars(change.Split), "steady": dollars(change.Steady)})
	}

	cards := []map[string]any{}
	for _, card := range plan.Cards {
		cards = append(cards, map[string]any{
			"card_id": card.ID, "card": card.Name, "statement_closes": card.ClosesOn, "expected_statement": dollars(card.Statement),
			"statement_paid_on": card.StatementPaidOn,
			"next_autopay":      card.PaymentOn, "next_autopay_amount": dollars(card.Payment),
			"next_autopay_pays_statement_closed": card.PaymentClosedOn,
		})
	}

	status := map[string]any{
		"steady_drops":      steadyDrops(plan),
		"split_changes":     advice,
		"cards":             cards,
		"status":            plan.Status,
		"short_by":          dollars(plan.ShortBy),
		"ahead_by":          dollars(plan.AheadBy),
		"needed_now":        dollars(plan.NowNeeded),
		"estimated_balance": dollars(plan.EstimatedBalance),
		"balance_from":      plan.BalanceOn,
		"covered_through":   plan.CoveredThrough,
		"cushion":           dollars(plan.Cushion),
		"cushion_hint":      depositSplit(plan.CushionHint),
		"steady_total":      dollars(plan.SteadyTotal),
		"transfers":         transfers,
		"next_60_days":      timeline,
		"budget":            map[string]any{"id": b.Budget.ID, "name": b.Budget.Name},
	}

	return status
}

func forecastTool(ctx context.Context, call Call) (any, error) {
	_, plan, err := actions.PlanFor(ctx, call.Budget)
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
			"member_id": paycheck.MemberID, "date": paycheck.Date, "amount": dollars(paycheck.Amount), "steady": dollars(paycheck.Steady),
			"catch_up": dollars(paycheck.CatchUp),
		})
	}

	return map[string]any{"cushion": dollars(plan.Cushion), "months": months, "paychecks": paychecks, "steady_drops": steadyDrops(plan)}, nil
}

// steadyDrops are the days the steady transfer drops in the next year, as payment plans and loans
// with an end make their last payment.
func steadyDrops(plan budget.Plan) []map[string]any {
	drops := []map[string]any{}
	for _, change := range plan.SteadyChanges {
		drops = append(drops, map[string]any{
			"from_day": change.On, "paid_off": change.Ending, "steady_before": dollars(change.From), "steady_after": dollars(change.To),
		})
	}

	return drops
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
	query := model.Query[models.CheckIn]().WhereEq("budget_id", call.Budget.ID)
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

	b, err := actions.LoadBudget(ctx, call.Budget)
	if err != nil {
		return nil, err
	}

	var details *actions.SetAsideDetails
	if input.SetAside != nil {
		base := actions.SetAsideDetails{Kind: "bill", Every: 1, Unit: "month"}
		if input.Replaces != 0 {
			existing, _, err := actions.FindSetAside(ctx, call.User, input.Replaces)
			if err != nil || existing.BudgetID != b.Budget.ID {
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
		Pay     []struct {
			MemberID int64           `json:"member_id"`
			Amount   numeric.Decimal `json:"amount"`
		} `json:"paychecks"`
	}](call)
	if err != nil {
		return nil, err
	}
	if input.Balance == nil {
		return nil, InvalidInput("balance is required")
	}

	b, err := actions.LoadBudget(ctx, call.Budget)
	if err != nil {
		return nil, err
	}

	var on date.Date
	if input.On != nil {
		on = *input.On
	}
	for _, pay := range input.Pay {
		if err := actions.RecordPay(ctx, b, &call.User.ID, on, pay.MemberID, actions.Cents(pay.Amount)); err != nil {
			return nil, err
		}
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

// depositSplit is a member's direct-deposit split in dollars, or nil when they transfer money by hand.
func depositSplit(cents int64) any {
	if cents == 0 {
		return nil
	}

	return dollars(cents)
}

func dollars(cents int64) string {
	return actions.Dollars(cents).String()
}
