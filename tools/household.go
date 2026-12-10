package tools

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"autobudget/actions"
	"autobudget/models"
)

var memberProperties = map[string]any{
	"name":        text,
	"frequency":   map[string]any{"type": "string", "enum": actions.Frequencies, "description": "How often they're paid. biweekly is every two weeks; semimonthly is twice a month."},
	"next_payday": with(day, map[string]any{"description": "Their next payday."}),
	"first_day":   map[string]any{"type": "integer", "minimum": 1, "maximum": 31, "description": "Semimonthly only: the first day of the month they're paid, such as 1 or 15."},
	"second_day":  map[string]any{"type": "integer", "minimum": 1, "maximum": 31, "description": "Semimonthly only: the second day, 31 for the last day of the month."},
	"take_home":   with(money, map[string]any{"description": "One paycheck after taxes. When everyone's is known, shared bills split by income; 0 clears it."}),
}

// memberInput is a member's fields as a model sends them, any of which may be left out.
type memberInput struct {
	Name       *string          `json:"name"`
	Frequency  *string          `json:"frequency"`
	NextPayday *date.Date       `json:"next_payday"`
	FirstDay   *int             `json:"first_day"`
	SecondDay  *int             `json:"second_day"`
	TakeHome   *numeric.Decimal `json:"take_home"`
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

	return d
}

func householdTools() []Tool {
	id := with(integer, map[string]any{"description": "The member, from members_list."})

	return []Tool{
		{
			Name: "members_list", Title: "List household members",
			Description: "The people whose paychecks feed the bills account, with each one's pay schedule, next payday, take-home pay, and steady transfer.",
			Schema:      object(map[string]any{}), Effect: Read, Run: listMembersTool,
		},
		{
			Name: "members_create", Title: "Add a paycheck",
			Description: "Add a household member and their pay schedule, such as a partner's paycheck.",
			Schema:      object(memberProperties, "name", "frequency", "next_payday"), Effect: Write, Run: createMemberTool,
		},
		{
			Name: "members_update", Title: "Change a pay schedule",
			Description: "Change a member's pay schedule, next payday, or take-home pay. Send only the fields to change.",
			Schema:      object(with(memberProperties, map[string]any{"member_id": id}), "member_id"), Effect: Write, Run: updateMemberTool,
		},
		{
			Name: "members_archive", Title: "Remove a paycheck",
			Description: "Take a member's paychecks out of the plan. Bills they paid alone become shared. A household keeps at least one.",
			Schema:      object(map[string]any{"member_id": id}, "member_id"), Effect: Write, Run: archiveMemberTool,
		},
		{
			Name: "cushion_update", Title: "Change the cushion",
			Description: "Set the cushion, the extra kept in the bills account beyond what bills need, in dollars. Set automatic to keep one month of bills instead.",
			Schema: object(map[string]any{
				"amount":    money,
				"automatic": map[string]any{"type": "boolean"},
			}),
			Effect: Write, Run: updateCushionTool,
		},
	}
}

func listMembersTool(ctx context.Context, call Call) (any, error) {
	b, plan, err := actions.PlanFor(ctx, call.User.HouseholdID)
	if err != nil {
		return nil, err
	}

	steady := map[int64]int64{}
	for _, transfer := range plan.Transfers {
		steady[transfer.MemberID] = transfer.Steady
	}

	rows := []map[string]any{}
	for _, member := range b.Members {
		row := memberRow(member)
		row["steady_transfer"] = dollars(steady[member.ID])
		rows = append(rows, row)
	}

	return map[string]any{"members": rows}, nil
}

func memberRow(m models.Member) map[string]any {
	row := map[string]any{
		"id": m.ID, "name": m.Name, "frequency": m.Frequency, "next_payday": m.NextPayday,
		"first_day": m.FirstDay, "second_day": m.SecondDay, "take_home": nil,
	}
	if m.TakeHome != nil {
		row["take_home"] = dollars(*m.TakeHome)
	}

	return row
}

func createMemberTool(ctx context.Context, call Call) (any, error) {
	input, err := Input[memberInput](call)
	if err != nil {
		return nil, err
	}

	member, err := actions.CreateMember(ctx, call.User.HouseholdID, input.apply(actions.MemberDetails{}))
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

	member, err = actions.UpdateMember(ctx, member, input.apply(actions.MemberDetailsOf(member)))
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

	b, err := actions.LoadBudget(ctx, call.User.HouseholdID)
	if err != nil {
		return nil, err
	}
	member, err := actions.FindMember(ctx, call.User.HouseholdID, input.MemberID)
	if err != nil {
		return nil, actions.ErrNotFound
	}

	return map[string]any{"archived": member.Name}, actions.ArchiveMember(ctx, b, member)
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

	household, err := model.Find[models.Household](ctx, call.User.HouseholdID)
	if err != nil {
		return nil, err
	}

	var cents *int64
	if !input.Automatic {
		c := actions.Cents(*input.Amount)
		cents = &c
	}
	if err := actions.UpdateCushion(ctx, household, cents); err != nil {
		return nil, err
	}

	_, plan, err := actions.PlanFor(ctx, call.User.HouseholdID)
	if err != nil {
		return nil, err
	}

	return map[string]any{"cushion": dollars(plan.Cushion), "automatic": input.Automatic, "status": plan.Status}, nil
}
