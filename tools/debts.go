package tools

import (
	"context"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"autobudget/actions"
	"autobudget/budget"
	"autobudget/models"
	"autobudget/rates"
)

var loanProperties = map[string]any{
	"name": map[string]any{"type": "string", "description": "What the loan is called, such as Car loan."},
	"kind": map[string]any{"type": "string", "enum": budget.DebtKinds,
		"description": "auto_new or auto_used for a car bought new or used, mortgage, student, personal, pay_later for a buy now, pay later plan " +
			"(Affirm, Klarna, Afterpay), retirement for a 401(k) loan, debt_plan for a debt management plan from a credit counseling agency, or other."},
	"servicer": map[string]any{"type": []string{"string", "null"}, "description": "Who it's paid to, such as the bank or servicer."},
	"rate":     map[string]any{"type": []string{"string", "number"}, "description": "The interest rate (APR) as a percent, such as 6.49."},
	"balance":  money,
	"payment": map[string]any{"type": "string",
		"description": "The monthly payment in dollars, such as 412.00, or with member_id what comes out of each paycheck. Left out with set_aside_id, it's the bill's amount."},
	"escrow": map[string]any{"type": []string{"string", "null"},
		"description": "What the linked bill adds on top of payment each month, in dollars: a mortgage's escrow (taxes, insurance) and mortgage insurance, " +
			"or a debt_plan's monthly agency fee, which pays down nothing. " +
			"The bill's amount is payment plus escrow. Linking a loan to a bill that's bigger than payment fills this in with the difference."},
	"due_day": map[string]any{"type": []string{"integer", "null"}, "minimum": 1, "maximum": 31, "description": "The day of the month the payment is due."},
	"term_months": map[string]any{"type": []string{"integer", "null"}, "minimum": 1, "maximum": 600,
		"description": "The loan's full term in months, such as 60 or 360."},
	"started_on": map[string]any{"type": []string{"string", "null"}, "description": "When the loan started, such as 2024-05-01."},
	"matures_on": map[string]any{"type": []string{"string", "null"}, "description": "When the last payment is due, such as 2029-05-01."},
	"set_aside_id": map[string]any{"type": []string{"integer", "null"},
		"description": "The bill (from setasides_list) that pays it, or null. Changing the payment or escrow updates a monthly bill linked here to payment plus escrow, and " +
			"changing matures_on ends the bill then. For a pay_later plan whose bill has an end, the balance and payments left come from the bill's schedule."},
	"member_id": map[string]any{"type": []string{"integer", "null"},
		"description": "For a loan taken out of a paycheck before it's deposited, such as a 401(k) loan: the member (from members_list) whose pay it comes from. " +
			"payment is then per paycheck, and no bill is needed since it never reaches the account."},
	"bank_account_id": map[string]any{"type": []string{"integer", "null"},
		"description": "One of the caller's own bank accounts from accounts_list that keeps the balance current, or null."},
	"notes": map[string]any{"type": []string{"string", "null"}},
}

type loanInput struct {
	Name          *string                   `json:"name"`
	Kind          *string                   `json:"kind"`
	Servicer      optional[string]          `json:"servicer"`
	Rate          *numeric.Decimal          `json:"rate"`
	Balance       *numeric.Decimal          `json:"balance"`
	Payment       *numeric.Decimal          `json:"payment"`
	Escrow        optional[numeric.Decimal] `json:"escrow"`
	DueDay        optional[int]             `json:"due_day"`
	TermMonths    optional[int]             `json:"term_months"`
	StartedOn     optional[date.Date]       `json:"started_on"`
	MaturesOn     optional[date.Date]       `json:"matures_on"`
	SetAsideID    optional[int64]           `json:"set_aside_id"`
	MemberID      optional[int64]           `json:"member_id"`
	BankAccountID optional[int64]           `json:"bank_account_id"`
	Notes         optional[string]          `json:"notes"`
}

func (in loanInput) apply(d actions.LoanDetails) actions.LoanDetails {
	if in.Name != nil {
		d.Name = *in.Name
	}
	if in.Kind != nil {
		d.Kind = *in.Kind
	}
	if in.Rate != nil {
		d.Rate = actions.Rate(*in.Rate)
	}
	if in.Balance != nil {
		d.Balance = actions.Cents(*in.Balance)
	}
	if in.Payment != nil {
		d.Payment = actions.Cents(*in.Payment)
	}
	setOptional(in.Servicer, &d.Servicer, same[string])
	setOptional(in.Escrow, &d.Escrow, func(v numeric.Decimal) int64 { return actions.Cents(v) })
	setOptional(in.DueDay, &d.DueDay, same[int])
	setOptional(in.TermMonths, &d.TermMonths, same[int])
	setOptional(in.StartedOn, &d.StartedOn, same[date.Date])
	setOptional(in.MaturesOn, &d.MaturesOn, same[date.Date])
	setOptional(in.SetAsideID, &d.SetAsideID, same[int64])
	setOptional(in.MemberID, &d.MemberID, same[int64])
	setOptional(in.BankAccountID, &d.BankAccountID, same[int64])
	setOptional(in.Notes, &d.Notes, same[string])

	return d
}

func debtTools() []Tool {
	id := map[string]any{"type": "integer", "description": "The loan, from loans_list."}

	return []Tool{
		{
			Name: "loans_list", Title: "List loans",
			Description: "The loans a budget's account pays, such as car loans, a mortgage, student loans, or pay-later plans, and loans taken from a paycheck " +
				"such as a 401(k) loan, with each one's rate, balance, payment, payoff date, payments left on a schedule, and the interest left to pay.",
			Schema: object(map[string]any{}), Effect: Read, Run: listLoansTool,
		},
		{
			Name: "loans_create", Title: "Add a loan",
			Description: "Add a loan the budget's account pays. Set add_bill with due_day to also add a monthly bill for the payment " +
				"(ending on matures_on), so the plan sets money aside for it; or link an existing bill with set_aside_id. For a pay-later plan, " +
				"set up its bill's schedule first (setasides_from_schedule), then add it as kind pay_later with set_aside_id and rate 0. " +
				"For a 401(k) loan, use kind retirement with member_id and the per-paycheck payment; it adds no bill. " +
				"For a debt management plan, use kind debt_plan with the enrolled cards' total balance, their average reduced rate, matures_on from the " +
				"agency's projected payoff date, started_on as the enrollment date, payment as what reaches the creditors each month, and escrow as the " +
				"agency's monthly fee; then put each enrolled card in it with cards_update debt_plan_id.",
			Schema: object(with(loanProperties, map[string]any{
				"add_bill": map[string]any{"type": "boolean", "description": "Also add a monthly bill for the payment, due on due_day."},
			}), "name", "kind", "rate"),
			Effect: Write, Run: createLoanTool,
		},
		{
			Name: "loans_update", Title: "Change a loan",
			Description: "Change a loan's details, such as its balance after a payment or its rate after a refinance. Send only the fields to change, and null to clear one.",
			Schema:      object(with(loanProperties, map[string]any{"loan_id": id}), "loan_id"), Effect: Write, Household: true, Run: updateLoanTool,
		},
		{
			Name: "loans_archive", Title: "Remove a loan",
			Description: "Take a paid-off or refinanced loan off the list. Its bill stays; a bill with an end date archives itself after its last payment, or archive it with setasides_archive.",
			Schema:      object(map[string]any{"loan_id": id}, "loan_id"), Effect: Write, Household: true, Run: archiveLoanTool,
		},
		{
			Name: "debts_report", Title: "Debt insights",
			Description: "A budget's loans and the cards that carry a balance, with insights: rates that look high next to public averages for the " +
				"household's credit band, promo rates ending soon, card interest, and the order to pay debts off (highest rate first or smallest " +
				"balance first) with the interest each saves. Always pass on the notice: Autobudget isn't a financial advisor, and the person " +
				"should check any change with their lender or a financial professional. Suggest kinds of lenders to ask, not specific companies, " +
				"unless the household listed its own.",
			Schema: object(map[string]any{}), Effect: Read, Run: debtsReportTool,
		},
		{
			Name: "debts_update_settings", Title: "Set credit band and extra toward debts",
			Description: "Set the budget's credit score band, which picks the rates its debts are compared with, and how much extra goes toward " +
				"debts each month beyond their payments. Bands: " + strings.Join(bandList(), "; ") + ". Send an empty credit_band to clear it.",
			Schema: object(map[string]any{
				"credit_band": map[string]any{"type": "string", "enum": append([]string{""}, rates.Bands...)},
				"extra":       map[string]any{"type": "string", "description": "Dollars a month, such as 150.00."},
			}),
			Effect: Write, Run: updateDebtSettingsTool,
		},
	}
}

func bandList() []string {
	out := []string{}
	for _, band := range rates.Bands {
		out = append(out, band+" = "+rates.BandLabels[band])
	}

	return out
}

func listLoansTool(ctx context.Context, call Call) (any, error) {
	b, err := actions.LoadBudget(ctx, call.Budget)
	if err != nil {
		return nil, err
	}
	debts, err := actions.DebtsFor(ctx, b)
	if err != nil {
		return nil, err
	}

	rows := []map[string]any{}
	for _, loan := range debts.Loans {
		row := loanRow(loan)
		for _, state := range debts.Report.Debts {
			if state.Kind != budget.DebtCard && state.ID == loan.ID {
				row["balance"] = dollars(state.Balance)
				row["paid_off_on"], row["months_left"], row["interest_left"] = state.PaidOffOn, state.MonthsLeft, dollars(state.InterestLeft)
				row["never_paid_off"] = state.NeverPaidOff
				row["monthly_payment"] = dollars(state.Payment)
				if state.PaymentsLeft > 0 {
					row["payments_left"] = state.PaymentsLeft
				}
			}
		}
		rows = append(rows, row)
	}

	return map[string]any{"loans": rows}, nil
}

func loanRow(l models.Loan) map[string]any {
	return map[string]any{
		"id": l.ID, "name": l.Name, "kind": l.Kind, "servicer": l.Servicer, "rate": actions.Percent(l.Rate).String(),
		"balance": dollars(l.Balance), "payment": dollars(l.Payment), "escrow": optionalDollars(l.Escrow), "due_day": l.DueDay, "term_months": l.TermMonths,
		"started_on": l.StartedOn, "matures_on": l.MaturesOn, "set_aside_id": l.SetAsideID, "member_id": l.MemberID, "from_paycheck": l.MemberID != nil,
		"bank_account_id": l.BankAccountID, "notes": l.Notes,
	}
}

func createLoanTool(ctx context.Context, call Call) (any, error) {
	input, err := Input[struct {
		loanInput `json:",inline"`
		AddBill   bool `json:"add_bill"`
	}](call)
	if err != nil {
		return nil, err
	}

	b, err := actions.LoadBudget(ctx, call.Budget)
	if err != nil {
		return nil, err
	}
	loan, err := actions.CreateLoan(ctx, call.User, b, input.apply(actions.LoanDetails{}), input.AddBill)
	if err != nil {
		return nil, err
	}

	return loanRow(loan), nil
}

func updateLoanTool(ctx context.Context, call Call) (any, error) {
	input, err := Input[struct {
		loanInput `json:",inline"`
		LoanID    int64 `json:"loan_id"`
	}](call)
	if err != nil {
		return nil, err
	}

	loan, b, err := actions.FindLoan(ctx, call.User, input.LoanID)
	if err != nil {
		return nil, err
	}
	loan, err = actions.UpdateLoan(ctx, call.User, b, loan, input.apply(actions.LoanDetailsOf(loan)))
	if err != nil {
		return nil, err
	}

	return loanRow(loan), nil
}

func archiveLoanTool(ctx context.Context, call Call) (any, error) {
	input, err := Input[struct {
		LoanID int64 `json:"loan_id"`
	}](call)
	if err != nil {
		return nil, err
	}

	loan, _, err := actions.FindLoan(ctx, call.User, input.LoanID)
	if err != nil {
		return nil, err
	}

	return map[string]any{"archived": loan.Name}, actions.ArchiveLoan(ctx, loan)
}

func debtsReportTool(ctx context.Context, call Call) (any, error) {
	b, err := actions.LoadBudget(ctx, call.Budget)
	if err != nil {
		return nil, err
	}
	debts, err := actions.DebtsFor(ctx, b)
	if err != nil {
		return nil, err
	}
	r := debts.Report

	rows := []map[string]any{}
	for _, d := range r.Debts {
		row := map[string]any{
			"id": d.ID, "kind": d.Kind, "name": d.Name, "balance": dollars(d.Balance), "rate": d.Rate.String(),
			"rate_now": d.CurrentRate.String(), "payment": dollars(d.Payment), "interest_this_month": dollars(d.MonthlyInterest),
			"paid_off_on": d.PaidOffOn, "months_left": d.MonthsLeft, "interest_left": dollars(d.InterestLeft), "never_paid_off": d.NeverPaidOff,
		}
		if d.PaymentsLeft > 0 {
			row["payments_left"] = d.PaymentsLeft
		}
		if d.FromPaycheck {
			row["taken_from_paycheck"] = true
		}
		if d.Kind == budget.DebtPlan {
			row["fee"], row["enrolled_cards"] = dollars(d.Fee), d.EnrolledCards
		}
		if d.Benchmark != nil {
			row["compared_with"] = benchmarkRow(d.Benchmark)
		}
		rows = append(rows, row)
	}
	payoffs := []map[string]any{}
	for _, p := range r.Payoffs {
		payoffs = append(payoffs, map[string]any{
			"strategy": p.Strategy, "months": p.Months, "done_on": p.DoneOn, "interest": dollars(p.Interest), "order": p.Order, "never_done": p.Stuck,
		})
	}
	insights := []map[string]any{}
	for _, i := range r.Insights {
		row := map[string]any{"kind": i.Kind, "level": i.Level, "title": i.Title, "detail": i.Detail, "debt_id": i.DebtID, "debt_kind": i.DebtKind}
		if i.Savings > 0 {
			row["rough_savings"] = dollars(i.Savings)
		}
		if len(i.AskAt) > 0 {
			row["ask_at"] = i.AskAt
		}
		if i.Goal != nil {
			row["suggested_goal"] = map[string]any{"name": i.Goal.Name, "amount": dollars(i.Goal.Amount), "due": i.Goal.Due}
		}
		insights = append(insights, row)
	}

	out := map[string]any{
		"notice": debts.Notice, "credit_band": debts.Band, "debts": rows, "total_balance": dollars(r.Balance),
		"monthly_payments": dollars(r.Payments), "extra_each_month": dollars(r.Extra), "payoffs": payoffs, "insights": insights,
		"card_average": benchmarkRow(debts.Cards),
	}
	if r.ShareOfTakeHome != nil {
		out["payments_share_of_take_home_percent"] = *r.ShareOfTakeHome
	}

	return out, nil
}

func benchmarkRow(b *budget.Benchmark) map[string]any {
	return map[string]any{"rate": b.Rate.String(), "label": b.Label, "source": b.Source, "as_of": b.AsOf}
}

func updateDebtSettingsTool(ctx context.Context, call Call) (any, error) {
	input, err := Input[struct {
		CreditBand *string          `json:"credit_band"`
		Extra      *numeric.Decimal `json:"extra"`
	}](call)
	if err != nil {
		return nil, err
	}

	settings := actions.DebtSettings{}
	if call.Budget.CreditBand != nil {
		settings.CreditBand = *call.Budget.CreditBand
	}
	if call.Budget.DebtExtra != nil {
		settings.Extra = *call.Budget.DebtExtra
	}
	if input.CreditBand != nil {
		settings.CreditBand = *input.CreditBand
	}
	if input.Extra != nil {
		settings.Extra = actions.Cents(*input.Extra)
	}
	if err := actions.UpdateDebtSettings(ctx, call.Budget, settings); err != nil {
		return nil, err
	}

	return map[string]any{"credit_band": settings.CreditBand, "extra": dollars(settings.Extra)}, nil
}
