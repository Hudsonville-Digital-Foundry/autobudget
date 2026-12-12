package budget

import (
	"strings"
	"testing"
)

func TestRatesReadAsPercents(t *testing.T) {
	cases := map[Rate]string{6875: "6.875%", 7490: "7.49%", 18000: "18.00%", 7500: "7.50%", 0: "0.00%"}
	for rate, want := range cases {
		if got := rate.String(); got != want {
			t.Errorf("%d reads %s, want %s", rate, got, want)
		}
	}
}

func TestAmortizedPayment(t *testing.T) {
	cases := []struct {
		balance Cents
		rate    Rate
		months  int
		want    Cents
	}{
		{20_000_00, 6_000, 60, 386_66},
		{12_000_00, 0, 12, 1_000_00},
		{300_000_00, 7_000, 360, 1_995_91},
	}
	for _, c := range cases {
		if got := AmortizedPayment(c.balance, c.rate, c.months); got != c.want {
			t.Errorf("AmortizedPayment(%d, %s, %d) = %d, want %d", c.balance, c.rate, c.months, got, c.want)
		}
	}
}

func TestADebtsOwnPayoff(t *testing.T) {
	car := Debt{ID: 1, Kind: DebtAutoUsed, Name: "Car", Balance: 20_000_00, Rate: 6_000, Payment: 386_66}
	report := Debts(DebtInput{Today: day("2027-01-01"), Debts: []Debt{car}})

	state := report.Debts[0]
	if state.MonthsLeft != 60 || *state.PaidOffOn != day("2032-01-01") {
		t.Errorf("paid off in %d months on %v, want 60 on 2032-01-01", state.MonthsLeft, state.PaidOffOn)
	}
	if state.InterestLeft < 3_190_00 || state.InterestLeft > 3_210_00 {
		t.Errorf("interest left = %d, want about $3,200", state.InterestLeft)
	}
	if state.MonthlyInterest != 100_00 {
		t.Errorf("monthly interest = %d, want 10000", state.MonthlyInterest)
	}
}

func TestPayoffOrder(t *testing.T) {
	card := Debt{ID: 1, Kind: DebtCard, Name: "Visa", Balance: 5_000_00, Rate: 24_000, Payment: 150_00}
	car := Debt{ID: 2, Kind: DebtAutoUsed, Name: "Car", Balance: 2_000_00, Rate: 7_000, Payment: 200_00}
	report := Debts(DebtInput{Today: day("2027-01-01"), Debts: []Debt{card, car}, Extra: 100_00})

	byStrategy := map[string]Payoff{}
	for _, p := range report.Payoffs {
		byStrategy[p.Strategy] = p
	}
	avalanche, snowball, minimum := byStrategy[Avalanche], byStrategy[Snowball], byStrategy[MinimumOnly]
	if avalanche.Order[0].Name != "Visa" && avalanche.Order[1].Name != "Visa" {
		t.Fatalf("avalanche order = %v", avalanche.Order)
	}
	if snowball.Order[0].Name != "Car" {
		t.Errorf("snowball pays off %s first, want Car", snowball.Order[0].Name)
	}
	if avalanche.Interest >= snowball.Interest {
		t.Errorf("highest rate first should cost less interest: %d vs %d", avalanche.Interest, snowball.Interest)
	}
	if minimum.Interest <= avalanche.Interest || !minimum.DoneOn.After(*avalanche.DoneOn) {
		t.Errorf("paying only the payments should take longer and cost more: %+v vs %+v", minimum, avalanche)
	}

	var order *Insight
	for i, insight := range report.Insights {
		if insight.Kind == "payoff_order" {
			order = &report.Insights[i]
		}
	}
	if order == nil || order.Title != "Pay Visa first" || order.Savings <= 0 {
		t.Fatalf("payoff insight = %+v", order)
	}
	if strings.Contains(order.Detail, "—") {
		t.Error("copy has an em dash")
	}
}

func TestRefinanceInsight(t *testing.T) {
	bench := &Benchmark{Rate: 6_150, Label: "typical for good credit", Source: "Experian", AsOf: day("2026-06-30")}
	cases := []struct {
		name string
		debt Debt
		want bool
	}{
		{"well over", Debt{ID: 1, Kind: DebtAutoNew, Name: "Truck", Balance: 30_000_00, Rate: 11_490, Payment: 650_00, Benchmark: bench}, true},
		{"within the margin", Debt{ID: 1, Kind: DebtAutoNew, Name: "Truck", Balance: 30_000_00, Rate: 6_900, Payment: 600_00, Benchmark: bench}, false},
		{"too small", Debt{ID: 1, Kind: DebtAutoNew, Name: "Truck", Balance: 1_500_00, Rate: 14_000, Payment: 100_00, Benchmark: bench}, false},
		{"no benchmark", Debt{ID: 1, Kind: DebtAutoNew, Name: "Truck", Balance: 30_000_00, Rate: 14_000, Payment: 650_00}, false},
		{"student loans aren't compared", Debt{ID: 1, Kind: DebtStudent, Name: "School", Balance: 30_000_00, Rate: 14_000, Payment: 650_00, Benchmark: bench}, false},
	}
	for _, c := range cases {
		report := Debts(DebtInput{Today: day("2027-01-01"), Debts: []Debt{c.debt}, AskAt: []string{"Lakeshore Credit Union"}})
		var found *Insight
		for i := range report.Insights {
			if report.Insights[i].Kind == "rate_high" {
				found = &report.Insights[i]
			}
		}
		if (found != nil) != c.want {
			t.Errorf("%s: rate_high = %+v, want %v", c.name, found, c.want)
			continue
		}
		if found != nil {
			if found.Savings <= 0 || found.AskAt[0] != "Lakeshore Credit Union" || !strings.Contains(found.Detail, "5.34 points over the 6.15%") {
				t.Errorf("%s: insight = %+v", c.name, found)
			}
		}
	}
}

func TestMortgageRefinanceCountsClosingCosts(t *testing.T) {
	bench := &Benchmark{Rate: 6_500, Label: "average", Source: "Freddie Mac", AsOf: day("2026-12-10")}
	// 0.6 points over on a small, short mortgage doesn't beat 3% in closing costs.
	small := Debt{ID: 1, Kind: DebtMortgage, Name: "House", Balance: 60_000_00, Rate: 7_100, Payment: 1_200_00, Benchmark: bench}
	if report := Debts(DebtInput{Today: day("2027-01-01"), Debts: []Debt{small}}); len(report.Insights) != 0 {
		t.Errorf("small mortgage insights = %+v", report.Insights)
	}
	big := Debt{ID: 1, Kind: DebtMortgage, Name: "House", Balance: 300_000_00, Rate: 8_500, Payment: 2_310_00, Benchmark: bench}
	report := Debts(DebtInput{Today: day("2027-01-01"), Debts: []Debt{big}})
	if len(report.Insights) != 1 || !strings.Contains(report.Insights[0].Detail, "closing costs") {
		t.Errorf("big mortgage insights = %+v", report.Insights)
	}
}

func TestPromoRateEnding(t *testing.T) {
	zero, ends := Rate(0), day("2027-03-01")
	card := Debt{ID: 3, Kind: DebtCard, Name: "Discover", Balance: 2_400_00, Rate: 26_990, Payment: 200_00, PromoRate: &zero, PromoEnds: &ends}

	report := Debts(DebtInput{Today: day("2027-01-01"), Debts: []Debt{card}})
	if report.Debts[0].CurrentRate != 0 || report.Debts[0].MonthlyInterest != 0 {
		t.Errorf("promo card state = %+v", report.Debts[0])
	}
	var promo *Insight
	for i := range report.Insights {
		if report.Insights[i].Kind == "promo_ending" {
			promo = &report.Insights[i]
		}
		if report.Insights[i].Kind == "card_interest" {
			t.Error("a card at 0% shouldn't show interest")
		}
	}
	if promo == nil || promo.Goal == nil || promo.Goal.Amount != 2_400_00 || promo.Goal.Due != ends || promo.Title != "Discover's 0.00% rate ends Mar 1, 2027" {
		t.Fatalf("promo insight = %+v", promo)
	}

	// Long before the end, nothing to say yet.
	if report := Debts(DebtInput{Today: day("2026-06-01"), Debts: []Debt{card}}); len(report.Insights) != 0 {
		t.Errorf("early insights = %+v", report.Insights)
	}
}

func TestAPaymentThatDoesntCoverInterest(t *testing.T) {
	card := Debt{ID: 1, Kind: DebtCard, Name: "Visa", Balance: 10_000_00, Rate: 24_000, Payment: 150_00}
	report := Debts(DebtInput{Today: day("2027-01-01"), Debts: []Debt{card}, Members: []Member{
		{ID: 1, Name: "Sam", TakeHome: 2_500_00, Pay: PaySchedule{Frequency: Semimonthly, Days: [2]int{15, LastDay}, Anchor: day("2027-01-15")}},
	}})

	if !report.Debts[0].NeverPaidOff || report.Debts[0].PaidOffOn != nil {
		t.Errorf("state = %+v", report.Debts[0])
	}
	if *report.ShareOfTakeHome != 3 {
		t.Errorf("share of take-home = %d, want 3", *report.ShareOfTakeHome)
	}
	if report.Insights[0].Kind != "never_paid_off" {
		t.Errorf("first insight = %+v", report.Insights[0])
	}
}

func TestPayoffOrderLooksPastAPromoRate(t *testing.T) {
	zero, ends := Rate(0), day("2027-03-01")
	card := Debt{ID: 1, Kind: DebtCard, Name: "Store card", Balance: 1_800_00, Rate: 29_990, Payment: 150_00, PromoRate: &zero, PromoEnds: &ends}
	car := Debt{ID: 1, Kind: DebtAutoUsed, Name: "Car", Balance: 16_400_00, Rate: 13_900, Payment: 425_00}
	report := Debts(DebtInput{Today: day("2027-01-01"), Debts: []Debt{card, car}, Extra: 100_00})

	for _, insight := range report.Insights {
		if insight.Kind != "payoff_order" {
			continue
		}
		if insight.Title != "Pay Store card first" {
			t.Errorf("title = %s; the card's rate after the promo is the highest", insight.Title)
		}
		return
	}
	t.Fatal("no payoff insight")
}

func TestADebtManagementPlanTakesExtraMoneyLast(t *testing.T) {
	enrolled := day("2026-06-01")
	plan := Debt{ID: 1, Kind: DebtPlan, Name: "Card plan", Balance: 1_000_00, Rate: 9_000, Payment: 100_00, Fee: 25_00,
		StartedOn: &enrolled, Enrolled: []string{"Store card", "Visa"}}
	newer, older := day("2026-09-15"), day("2025-01-10")
	car := Debt{ID: 2, Kind: DebtAutoUsed, Name: "Car", Balance: 20_000_00, Rate: 7_000, Payment: 400_00, StartedOn: &older}
	later := Debt{ID: 3, Kind: DebtPayLater, Name: "Phone", Balance: 600_00, Payment: 50_00, StartedOn: &newer}
	report := Debts(DebtInput{Today: day("2027-01-01"), Debts: []Debt{plan, car, later}, Extra: 200_00})

	alone := report.Debts[0]
	if alone.Fee != 25_00 || len(alone.EnrolledCards) != 2 || report.Payments != 575_00 {
		t.Fatalf("plan = %+v, payments %d", alone, report.Payments)
	}
	if alone.InterestLeft <= 0 || alone.Balance != 1_000_00 {
		t.Errorf("the fee isn't principal or interest: %+v", alone)
	}
	for _, p := range report.Payoffs {
		for _, step := range p.Order {
			if step.ID == 1 && step.PaidOffOn != *alone.PaidOffOn {
				t.Errorf("%s put extra toward the plan: paid off %s, on its own %s", p.Strategy, step.PaidOffOn, *alone.PaidOffOn)
			}
		}
	}

	kinds := map[string]Insight{}
	for _, insight := range report.Insights {
		kinds[insight.Kind+"/"+insight.Title] = insight
		if strings.Contains(insight.Detail, "—") {
			t.Errorf("em dash in %s", insight.Detail)
		}
	}
	if _, ok := kinds["payoff_order/Pay Car first"]; !ok {
		t.Errorf("insights = %v", report.Insights)
	}
	rules, ok := kinds["debt_plan/Keep Card plan on its own payments"]
	if !ok || !strings.Contains(rules.Detail, "$25 a month") || !strings.Contains(rules.Detail, "Store card, Visa") ||
		!strings.Contains(rules.Detail, "original rate") {
		t.Errorf("debt plan insight = %+v", rules)
	}
	if insight, ok := kinds["new_credit/Phone started after Card plan began"]; !ok || insight.Level != "warning" {
		t.Errorf("insights = %v", report.Insights)
	}
	if _, ok := kinds["new_credit/Car started after Card plan began"]; ok {
		t.Error("the car started before the plan")
	}
}
