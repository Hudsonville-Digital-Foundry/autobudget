package tools

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"autobudget/actions"
	"autobudget/models"
)

var memberProperties = map[string]any{
	"name":         text,
	"frequency":    map[string]any{"type": "string", "enum": actions.Frequencies, "description": "How often they're paid. biweekly is every two weeks; semimonthly is twice a month."},
	"next_payday":  with(day, map[string]any{"description": "Their next payday."}),
	"first_day":    map[string]any{"type": "integer", "minimum": 1, "maximum": 31, "description": "Semimonthly only: the first day of the month they're paid, such as 1 or 15."},
	"second_day":   map[string]any{"type": "integer", "minimum": 1, "maximum": 31, "description": "Semimonthly only: the second day, 31 for the last day of the month."},
	"take_home":    with(money, map[string]any{"description": "One paycheck after taxes. When everyone's is known, shared bills split by income; 0 clears it. For pay that varies, use a safe low check, such as the safe amount from members_pay_history."}),
	"variable_pay": map[string]any{"type": "boolean", "description": "Pay changes from check to check, such as hourly pay. The app then learns the range of its checks and suggests a safe take-home and cushion."},
	"pay_match": map[string]any{"type": "string", "description": "Text in the bank description of this paycheck's deposits, such as the employer's name. " +
		"Autobudget looks for it in the calling person's bank sync and records each check. Empty stops matching."},
}

// memberInput is a member's fields as a model sends them, any of which may be left out.
type memberInput struct {
	Name        *string          `json:"name"`
	Frequency   *string          `json:"frequency"`
	NextPayday  *date.Date       `json:"next_payday"`
	FirstDay    *int             `json:"first_day"`
	SecondDay   *int             `json:"second_day"`
	TakeHome    *numeric.Decimal `json:"take_home"`
	VariablePay *bool            `json:"variable_pay"`
	PayMatch    *string          `json:"pay_match"`
}

func (in memberInput) apply(d actions.MemberDetails) actions.MemberDetails {
	if in.Name != nil {
		d.Name = *in.Name
	}
	if in.Frequency != nil {
		d.Frequency = *in.Frequency
	}
	if in.NextPayday != nil {
		d.NextPayday = *in.NextPayday
	}
	if in.FirstDay != nil {
		d.FirstDay = in.FirstDay
	}
	if in.SecondDay != nil {
		d.SecondDay = in.SecondDay
	}
	if in.TakeHome != nil {
		cents := actions.Cents(*in.TakeHome)
		d.TakeHome = &cents
	}
	if in.VariablePay != nil {
		d.VariablePay = *in.VariablePay
	}
	if in.PayMatch != nil {
		d.PayMatch = in.PayMatch
	}

	return d
}

func householdTools() []Tool {
	id := with(integer, map[string]any{"description": "The member, from members_list."})

	return []Tool{
		{
			Name: "members_list", Title: "List household members",
			Description: "The household's paychecks, with each one's pay schedule, next payday, take-home pay, and the budgets it pays into " +
				"(with its direct-deposit split into each, if any).",
			Schema: object(map[string]any{}), Effect: Read, Household: true, Run: listMembersTool,
		},
		{
			Name: "members_create", Title: "Add a paycheck",
			Description: "Add a household member and their pay schedule, such as a partner's paycheck. It pays into the budget named, " +
				"by hand; set a direct-deposit split, or add it to other budgets, with budgets_update.",
			Schema: object(memberProperties, "name", "frequency", "next_payday"), Effect: Write, Run: createMemberTool,
		},
		{
			Name: "members_update", Title: "Change a pay schedule",
			Description: "Change a member's pay schedule, next payday, take-home pay, or whether their pay varies and how its deposits read at the bank. Send only the fields to change.",
			Schema:      object(with(memberProperties, map[string]any{"member_id": id}), "member_id"), Effect: Write, Household: true, Run: updateMemberTool,
		},
		{
			Name: "members_pay_history", Title: "Show what a paycheck has come to",
			Description: "For a paycheck that varies: each check in the last six months, from bank sync or entered at a check-in, and " +
				"its range (low, typical, high) with a safe take-home to plan on, a check most beat. Suggest setting take_home to the " +
				"safe amount with members_update, a fixed bills amount with budgets_update, or a cushion with cushion_update, and confirm first.",
			Schema: object(map[string]any{"member_id": id}, "member_id"), Effect: Read, Household: true, Run: payHistoryTool,
		},
		{
			Name: "members_archive", Title: "Remove a paycheck",
			Description: "Take a member's paychecks out of every budget. Bills they paid alone become shared. A household keeps at least " +
				"one paycheck, and each budget keeps one paying into it.",
			Schema: object(map[string]any{"member_id": id}, "member_id"), Effect: Write, Household: true, Run: archiveMemberTool,
		},
		{
			Name: "cushion_update", Title: "Change the cushion",
			Description: "Set a budget's cushion, the extra kept in its account beyond what bills need, in dollars. Set automatic to keep one month of bills instead.",
			Schema: object(map[string]any{
				"amount":    money,
				"automatic": map[string]any{"type": "boolean"},
			}),
			Effect: Write, Run: updateCushionTool,
		},
	}
}

func listMembersTool(ctx context.Context, call Call) (any, error) {
	members, err := actions.HouseholdMembers(ctx, call.User.HouseholdID)
	if err != nil {
		return nil, err
	}
	budgets, err := actions.VisibleBudgets(ctx, call.User)
	if err != nil {
		return nil, err
	}

	funds := map[int64][]map[string]any{}
	for _, account := range budgets {
		b, plan, err := actions.PlanFor(ctx, account)
		if err != nil {
			return nil, err
		}
		for _, transfer := range plan.Transfers {
			funds[transfer.MemberID] = append(funds[transfer.MemberID], map[string]any{
				"budget_id": account.ID, "budget": account.Name, "steady_transfer": dollars(transfer.Steady),
				"deposit_split": depositSplit(b.Deposits[transfer.MemberID]),
			})
		}
	}

	rows := []map[string]any{}
	for _, member := range members {
		row := memberRow(member)
		row["budgets"] = funds[member.ID]
		if member.VariablePay {
			today, err := actions.HouseholdToday(ctx, call.User.HouseholdID)
			if err != nil {
				return nil, err
			}
			r, err := actions.PayRangeOf(ctx, member, today)
			if err != nil {
				return nil, err
			}
			row["pay_range"] = rangeRow(r)
		}
		rows = append(rows, row)
	}

	return map[string]any{"members": rows}, nil
}

func memberRow(m models.Member) map[string]any {
	row := map[string]any{
		"id": m.ID, "name": m.Name, "frequency": m.Frequency, "next_payday": m.NextPayday,
		"first_day": m.FirstDay, "second_day": m.SecondDay, "take_home": nil, "variable_pay": m.VariablePay, "pay_match": m.PayMatch,
	}
	if m.TakeHome != nil {
		row["take_home"] = dollars(*m.TakeHome)
	}

	return row
}

func payHistoryTool(ctx context.Context, call Call) (any, error) {
	input, err := Input[struct {
		MemberID int64 `json:"member_id"`
	}](call)
	if err != nil {
		return nil, err
	}

	member, err := actions.FindMember(ctx, call.User.HouseholdID, input.MemberID)
	if err != nil {
		return nil, actions.ErrNotFound
	}
	today, err := actions.HouseholdToday(ctx, call.User.HouseholdID)
	if err != nil {
		return nil, err
	}
	r, err := actions.PayRangeOf(ctx, member, today)
	if err != nil {
		return nil, err
	}

	checks := []map[string]any{}
	for _, record := range r.Records {
		checks = append(checks, map[string]any{"paid_on": record.PaidOn, "amount": dollars(record.Amount), "from": record.Source})
	}

	return map[string]any{"member": memberRow(member), "range": rangeRow(r), "checks": checks}, nil
}

func rangeRow(r actions.PayRange) map[string]any {
	return map[string]any{
		"checks": r.Count, "low": dollars(r.Low), "typical": dollars(r.Typical), "high": dollars(r.High), "safe_take_home": depositSplit(r.Safe),
	}
}

func createMemberTool(ctx context.Context, call Call) (any, error) {
	input, err := Input[memberInput](call)
	if err != nil {
		return nil, err
	}

	b, err := actions.LoadBudget(ctx, call.Budget)
	if err != nil {
		return nil, err
	}
	details := input.apply(actions.MemberDetails{})
	details.MatchedBy = &call.User.ID
	member, err := actions.CreateMember(ctx, b, details)
	if err != nil {
		return nil, err
	}

	return memberRow(member), nil
}

func updateMemberTool(ctx context.Context, call Call) (any, error) {
	input, err := Input[struct {
		memberInput `json:",inline"`
		MemberID    int64 `json:"member_id"`
	}](call)
	if err != nil {
		return nil, err
	}

	member, err := actions.FindMember(ctx, call.User.HouseholdID, input.MemberID)
	if err != nil {
		return nil, actions.ErrNotFound
	}

	details := input.apply(actions.MemberDetailsOf(member))
	if input.PayMatch != nil {
		details.MatchedBy = &call.User.ID
	}
	member, err = actions.UpdateMember(ctx, member, details)
	if err != nil {
		return nil, err
	}

	return memberRow(member), nil
}

func archiveMemberTool(ctx context.Context, call Call) (any, error) {
	input, err := Input[struct {
		MemberID int64 `json:"member_id"`
	}](call)
	if err != nil {
		return nil, err
	}

	member, err := actions.FindMember(ctx, call.User.HouseholdID, input.MemberID)
	if err != nil {
		return nil, actions.ErrNotFound
	}

	return map[string]any{"archived": member.Name}, actions.ArchiveMember(ctx, member)
}

func updateCushionTool(ctx context.Context, call Call) (any, error) {
	input, err := Input[struct {
		Amount    *numeric.Decimal `json:"amount"`
		Automatic bool             `json:"automatic"`
	}](call)
	if err != nil {
		return nil, err
	}
	if !input.Automatic && input.Amount == nil {
		return nil, InvalidInput("send amount, or automatic: true")
	}

	var cents *int64
	if !input.Automatic {
		c := actions.Cents(*input.Amount)
		cents = &c
	}
	if err := actions.UpdateCushion(ctx, call.Budget, cents); err != nil {
		return nil, err
	}

	account, err := actions.FindBudget(ctx, call.User, call.Budget.ID)
	if err != nil {
		return nil, err
	}
	_, plan, err := actions.PlanFor(ctx, account)
	if err != nil {
		return nil, err
	}

	return map[string]any{"cushion": dollars(plan.Cushion), "automatic": input.Automatic, "status": plan.Status}, nil
}
