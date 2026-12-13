package tools

import (
	"context"

	"go.laravel.com/numeric"

	"autobudget/actions"
)

var budgetProperties = map[string]any{
	"name":    map[string]any{"type": "string", "description": "What the account is for, such as Bills, Escrow, or Kids."},
	"private": map[string]any{"type": "boolean", "description": "Only the person calling can see it. The household keeps one budget everyone sees."},
	"deposits": map[string]any{
		"type":        "array",
		"description": "Every paycheck that pays into this budget. Replaces the list, so send them all.",
		"items": object(map[string]any{
			"member_id": map[string]any{"type": "integer", "description": "The paycheck, from members_list."},
			"amount":    with(money, map[string]any{"description": "The fixed direct-deposit split this paycheck sends to the account. Leave it out when they transfer money by hand."}),
			"fixed": with(money, map[string]any{"description": "A set amount this paycheck puts toward the shared bills every payday, whatever it comes to; " +
				"the other paychecks cover the rest. Useful when pay varies. Leave it out to split by take-home."}),
		}, "member_id"),
	},
}

type budgetInput struct {
	Name     *string `json:"name"`
	Private  *bool   `json:"private"`
	Deposits *[]struct {
		MemberID int64            `json:"member_id"`
		Amount   *numeric.Decimal `json:"amount"`
		Fixed    *numeric.Decimal `json:"fixed"`
	} `json:"deposits"`
}

func (in budgetInput) apply(d actions.BudgetDetails) actions.BudgetDetails {
	if in.Name != nil {
		d.Name = *in.Name
	}
	if in.Private != nil {
		d.Private = *in.Private
	}
	if in.Deposits != nil {
		d.Deposits = nil
		for _, deposit := range *in.Deposits {
			details := actions.DepositDetails{MemberID: deposit.MemberID}
			if deposit.Amount != nil {
				cents := actions.Cents(*deposit.Amount)
				details.Amount = &cents
			}
			if deposit.Fixed != nil {
				cents := actions.Cents(*deposit.Fixed)
				details.Fixed = &cents
			}
			d.Deposits = append(d.Deposits, details)
		}
	}

	return d
}

func budgetsTools() []Tool {
	return []Tool{
		{
			Name: "budgets_list", Title: "List budgets",
			Description: "Every budget the person can see. Each is one account run this way, such as the main bills account, an escrow " +
				"account, or someone's private budget. Shows each one's status, short or ahead by, money needed now, the paychecks paying " +
				"into it with their direct-deposit splits, and whether it's private. Use the ID or name as the budget argument of other tools.",
			Schema: object(map[string]any{}), Effect: Read, Household: true, Run: listBudgetsTool,
		},
		{
			Name: "budgets_create", Title: "Add a budget",
			Description: "Add a budget: another account with its own bills, goals, cushion, and check-ins, funded by the paychecks listed. " +
				"Then add its set-asides with setasides_create and budget set to the new ID.",
			Schema: object(budgetProperties, "name", "deposits"), Effect: Write, Household: true, Run: createBudgetTool,
		},
		{
			Name: "budgets_update", Title: "Change a budget",
			Description: "Rename a budget, make it private or shared, or change the paychecks paying into it and their direct-deposit " +
				"splits. Send only the fields to change.",
			Schema: object(budgetProperties), Effect: Write, Run: updateBudgetTool,
		},
		{
			Name: "budgets_archive", Title: "Archive a budget",
			Description: "Stop using a budget. Its records stay. The household keeps at least one budget everyone can see.",
			Schema:      object(map[string]any{}), Effect: Write, Run: archiveBudgetTool,
		},
	}
}

func listBudgetsTool(ctx context.Context, call Call) (any, error) {
	budgets, err := actions.VisibleBudgets(ctx, call.User)
	if err != nil {
		return nil, err
	}

	rows := []map[string]any{}
	for _, account := range budgets {
		b, plan, err := actions.PlanFor(ctx, account)
		if err != nil {
			return nil, err
		}
		rows = append(rows, budgetRow(b, plan.Status, plan.ShortBy, plan.AheadBy, plan.NowNeeded))
	}

	return map[string]any{"budgets": rows}, nil
}

func budgetRow(b actions.Budget, status any, shortBy, aheadBy, neededNow int64) map[string]any {
	deposits := []map[string]any{}
	for _, member := range b.Members {
		deposits = append(deposits, map[string]any{
			"member_id": member.ID, "member": member.Name, "deposit_split": depositSplit(b.Deposits[member.ID]),
			"fixed_bills_amount": depositSplit(b.Fixed[member.ID]),
		})
	}

	return map[string]any{
		"id": b.Budget.ID, "name": b.Budget.Name, "private": b.Budget.Private(), "status": status,
		"short_by": dollars(shortBy), "ahead_by": dollars(aheadBy), "needed_now": dollars(neededNow), "deposits": deposits,
	}
}

func createBudgetTool(ctx context.Context, call Call) (any, error) {
	input, err := Input[budgetInput](call)
	if err != nil {
		return nil, err
	}

	account, err := actions.CreateBudget(ctx, call.User, input.apply(actions.BudgetDetails{}))
	if err != nil {
		return nil, err
	}

	return planRow(ctx, account.ID, call)
}

func updateBudgetTool(ctx context.Context, call Call) (any, error) {
	input, err := Input[budgetInput](call)
	if err != nil {
		return nil, err
	}

	b, err := actions.LoadBudget(ctx, call.Budget)
	if err != nil {
		return nil, err
	}
	if _, err := actions.UpdateBudget(ctx, call.User, b, input.apply(actions.DetailsOfBudget(b))); err != nil {
		return nil, err
	}

	return planRow(ctx, b.Budget.ID, call)
}

func archiveBudgetTool(ctx context.Context, call Call) (any, error) {
	return map[string]any{"archived": call.Budget.Name}, actions.ArchiveBudget(ctx, call.Budget)
}

func planRow(ctx context.Context, id int64, call Call) (any, error) {
	account, err := actions.FindBudget(ctx, call.User, id)
	if err != nil {
		return nil, err
	}
	b, plan, err := actions.PlanFor(ctx, account)
	if err != nil {
		return nil, err
	}

	return budgetRow(b, plan.Status, plan.ShortBy, plan.AheadBy, plan.NowNeeded), nil
}
