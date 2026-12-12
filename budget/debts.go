package budget

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/date"
)

// Rate is a yearly interest rate in thousandths of a percent: 6875 is 6.875%.
type Rate int64

func (r Rate) String() string {
	s := strconv.FormatFloat(float64(r)/1000, 'f', 3, 64)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if !strings.Contains(s, ".") {
		s += ".00"
	} else if len(s)-strings.Index(s, ".") == 2 {
		s += "0"
	}

	return s + "%"
}

// The kinds of debt. A card is a credit card that carries a balance from month to month.
const (
	DebtCard     = "card"
	DebtAutoNew  = "auto_new"
	DebtAutoUsed = "auto_used"
	DebtMortgage = "mortgage"
	DebtStudent  = "student"
	DebtPersonal = "personal"
	// DebtPayLater is a buy now, pay later plan, such as Affirm or Klarna.
	DebtPayLater = "pay_later"
	// DebtRetirement is a loan from a 401(k) or similar plan, usually repaid from each paycheck.
	DebtRetirement = "retirement"
	// DebtPlan is a debt management plan from a credit counseling agency: one payment the agency
	// spreads over the enrolled cards, usually at reduced rates.
	DebtPlan  = "debt_plan"
	DebtOther = "other"
)

var DebtKinds = []string{DebtAutoNew, DebtAutoUsed, DebtMortgage, DebtStudent, DebtPersonal, DebtPayLater, DebtRetirement, DebtPlan, DebtOther}

// Debt is a loan, or a card's carried balance, and what is paid on it each month.
type Debt struct {
	ID   int64
	Kind string
	Name string
	// Balance is what is owed now, and Payment what is paid each month, or 0 when unknown.
	Balance Cents
	Rate    Rate
	Payment Cents
	// PromoRate is a card's introductory rate, which lasts until PromoEnds.
	PromoRate *Rate
	PromoEnds *date.Date
	// Benchmark is what borrowers like this one typically pay for this kind of debt, when known.
	Benchmark *Benchmark
	// EndsOn and PaymentsLeft come from a payment schedule, such as a pay-later plan's, when there
	// is one; they stand in for working out the payoff from the rate.
	EndsOn       *date.Date
	PaymentsLeft int
	// ScheduledLeft is what the schedule's payments add up to, interest included, so the interest
	// left is what they add up to beyond the balance.
	ScheduledLeft Cents
	// FromPaycheck is a payment taken out of pay before it's deposited, such as a 401(k) loan's,
	// so it isn't part of take-home pay.
	FromPaycheck bool
	// StartedOn is when the debt started, when known.
	StartedOn *date.Date
	// Fee is what a debt management plan's agency keeps from each month's payments, which pays
	// down nothing. Enrolled are the names of the cards in the plan.
	Fee      Cents
	Enrolled []string
}

// Benchmark is a typical rate to compare a debt's rate with.
type Benchmark struct {
	Rate Rate `json:"rate"`
	// Label says whose rate it is, such as "typical for good credit".
	Label  string    `json:"label"`
	Source string    `json:"source"`
	AsOf   date.Date `json:"as_of"`
}

// DebtInput is everything a debt report needs.
type DebtInput struct {
	Today date.Date
	Debts []Debt
	// Extra is what goes toward debts each month on top of their payments.
	Extra Cents
	// Members are the paychecks that fund the budget, for debt payments' share of take-home pay.
	Members []Member
	// AskAt adds the household's own lenders to each refinance suggestion.
	AskAt []string
}

// DebtState is one debt as things stand.
type DebtState struct {
	ID              int64      `json:"id"`
	Kind            string     `json:"kind"`
	Name            string     `json:"name"`
	Balance         Cents      `json:"balance"`
	Rate            Rate       `json:"rate"`
	CurrentRate     Rate       `json:"current_rate"`
	Payment         Cents      `json:"payment"`
	MonthlyInterest Cents      `json:"monthly_interest"`
	PaidOffOn       *date.Date `json:"paid_off_on"`
	MonthsLeft      int        `json:"months_left"`
	InterestLeft    Cents      `json:"interest_left"`
	// NeverPaidOff means the payment doesn't cover the interest.
	NeverPaidOff bool       `json:"never_paid_off"`
	Benchmark    *Benchmark `json:"benchmark"`
	// PaymentsLeft is from a payment schedule, or 0 without one.
	PaymentsLeft int  `json:"payments_left"`
	FromPaycheck bool `json:"from_paycheck"`
	// Fee and EnrolledCards are a debt management plan's monthly agency fee and its cards.
	Fee           Cents    `json:"fee"`
	EnrolledCards []string `json:"enrolled_cards"`
}

// PayoffStep is when one debt is paid off in a payoff plan.
type PayoffStep struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	PaidOffOn date.Date `json:"paid_off_on"`
}

// Payoff is one way of paying everything off.
type Payoff struct {
	Strategy string       `json:"strategy"`
	Months   int          `json:"months"`
	DoneOn   *date.Date   `json:"done_on"`
	Interest Cents        `json:"interest"`
	Order    []PayoffStep `json:"order"`
	// Stuck means at least one debt is never paid off this way.
	Stuck bool `json:"stuck"`
}

const (
	Avalanche   = "highest_rate"
	Snowball    = "smallest_balance"
	MinimumOnly = "payments_only"
)

// Insight is one thing worth knowing about the household's debts.
type Insight struct {
	Kind string `json:"kind"`
	// DebtID and DebtKind name the debt it's about; a card's DebtKind is "card".
	DebtID   int64  `json:"debt_id"`
	DebtKind string `json:"debt_kind"`
	// Level is "warning" when it costs money now, or "info".
	Level  string `json:"level"`
	Title  string `json:"title"`
	Detail string `json:"detail"`
	// Savings is roughly what acting on it saves in interest, or 0.
	Savings Cents `json:"savings"`
	// AskAt are the kinds of places to ask about a better rate.
	AskAt []string `json:"ask_at"`
	// Goal is a goal set-aside that would act on it, when one would.
	Goal *SuggestedGoal `json:"goal"`
}

// SuggestedGoal is a one-time goal set-aside an insight suggests.
type SuggestedGoal struct {
	Name   string    `json:"name"`
	Amount Cents     `json:"amount"`
	Due    date.Date `json:"due"`
}

// DebtReport is the household's debts, ways to pay them off, and what stands out.
type DebtReport struct {
	Debts   []DebtState `json:"debts"`
	Balance Cents       `json:"balance"`
	// Payments is what goes to debts each month, and ShareOfTakeHome the part of it paid from
	// take-home pay as a percent of take-home pay, or nil when take-home pay is unknown.
	Payments        Cents     `json:"payments"`
	ShareOfTakeHome *int      `json:"share_of_take_home"`
	Extra           Cents     `json:"extra"`
	Payoffs         []Payoff  `json:"payoffs"`
	Insights        []Insight `json:"insights"`
}

const (
	maxPayoffMonths = 600
	// promoWarningDays is how early a promo rate's end shows up.
	promoWarningDays = 120
	// refinanceMinimum leaves out debts too small or short for a refinance to be worth asking about.
	refinanceMinimum Cents = 2000_00
	refinanceMonths        = 12
	// creditUnionCap is the federal credit union loan rate ceiling.
	creditUnionCap Rate = 18_000
)

// refinanceMargin is how far over its benchmark a rate has to be before it's worth a call.
var refinanceMargin = map[string]Rate{
	DebtAutoNew: 1_000, DebtAutoUsed: 1_500, DebtPersonal: 2_000, DebtMortgage: 500,
}

// askAt are kinds of places to ask about a better rate, by kind of debt.
var askAt = map[string][]string{
	DebtCard: {
		"A local credit union card (federal credit unions cap most rates at 18%)",
		"A balance transfer card, often 0% for a year or more with a 3% to 5% fee",
		"Your card issuer, to ask for a lower rate",
	},
	DebtAutoNew:  {"A local credit union", "Your own bank", "Online auto refinance lenders"},
	DebtAutoUsed: {"A local credit union", "Your own bank", "Online auto refinance lenders"},
	DebtMortgage: {"A local credit union", "Your loan servicer, to ask about a rate reduction", "A mortgage broker who can compare several lenders"},
	DebtPersonal: {"A local credit union", "Your own bank", "Online lenders that show rates with a soft credit check"},
}

// MonthlyTakeHome is what the members take home in a typical month, or 0 unless every member's
// take-home pay is known.
func MonthlyTakeHome(members []Member) Cents {
	yearly := Cents(0)
	for _, m := range members {
		if m.TakeHome <= 0 {
			return 0
		}
		yearly += m.TakeHome * Cents(m.Pay.PerYear())
	}

	return yearly / 12
}

// MonthlyInterest is a month of interest on a balance.
func MonthlyInterest(balance Cents, rate Rate) Cents {
	return Cents(math.Round(float64(balance) * float64(rate) / 1000 / 100 / 12))
}

// AmortizedPayment is the steady monthly payment that pays off a balance in a number of months.
func AmortizedPayment(balance Cents, rate Rate, months int) Cents {
	if months <= 0 {
		return balance
	}
	r := float64(rate) / 1000 / 100 / 12
	if r == 0 {
		return Cents(math.Ceil(float64(balance) / float64(months)))
	}

	return Cents(math.Ceil(float64(balance) * r / (1 - math.Pow(1+r, -float64(months)))))
}

// rateIn is the rate a debt charges in the month that starts on a day.
func (d Debt) rateIn(month date.Date) Rate {
	if d.PromoRate != nil && d.PromoEnds != nil && month.Before(*d.PromoEnds) {
		return *d.PromoRate
	}

	return d.Rate
}

// Debts reports on the household's debts.
func Debts(in DebtInput) DebtReport {
	report := DebtReport{Debts: []DebtState{}, Payoffs: []Payoff{}, Insights: []Insight{}, Extra: in.Extra}
	paying := []Debt{}
	var fromTakeHome Cents
	for _, d := range in.Debts {
		state := DebtState{
			ID: d.ID, Kind: d.Kind, Name: d.Name, Balance: d.Balance, Rate: d.Rate, CurrentRate: d.rateIn(in.Today),
			Payment: d.Payment, Benchmark: d.Benchmark, PaymentsLeft: d.PaymentsLeft, FromPaycheck: d.FromPaycheck,
			Fee: d.Fee, EnrolledCards: d.Enrolled,
		}
		if state.EnrolledCards == nil {
			state.EnrolledCards = []string{}
		}
		state.MonthlyInterest = MonthlyInterest(d.Balance, state.CurrentRate)
		if d.Balance > 0 && d.Payment > 0 {
			alone := payOff(in.Today, []Debt{d}, 0, MinimumOnly)
			state.InterestLeft = alone.Interest
			if alone.Stuck {
				state.NeverPaidOff = true
			} else {
				state.MonthsLeft, state.PaidOffOn = alone.Months, alone.DoneOn
			}
			paying = append(paying, d)
		}
		if d.EndsOn != nil {
			ends := *d.EndsOn
			state.PaidOffOn, state.MonthsLeft, state.NeverPaidOff = &ends, monthsUntil(in.Today, ends), false
			if d.ScheduledLeft > 0 {
				state.InterestLeft = max(d.ScheduledLeft-d.Balance, 0)
			}
		}
		report.Debts = append(report.Debts, state)
		report.Balance += d.Balance
		report.Payments += d.Payment + d.Fee
		if !d.FromPaycheck {
			fromTakeHome += d.Payment + d.Fee
		}
	}
	if takeHome := MonthlyTakeHome(in.Members); takeHome > 0 && fromTakeHome > 0 {
		share := int(math.Round(float64(fromTakeHome) * 100 / float64(takeHome)))
		report.ShareOfTakeHome = &share
	}

	if len(paying) > 0 {
		for _, strategy := range []string{Avalanche, Snowball, MinimumOnly} {
			report.Payoffs = append(report.Payoffs, payOff(in.Today, paying, in.Extra, strategy))
		}
	}

	report.Insights = insights(in, report)

	return report
}

// monthsUntil counts the months from today to a day, a part month counting as one.
func monthsUntil(today, day date.Date) int {
	months := 0
	for today.AddMonths(months).Before(day) {
		months++
	}

	return months
}

// payOff pays debts off month by month. Each debt gets its own payment; with a strategy other
// than MinimumOnly, the extra and the payments of debts already paid off go to the debt the
// strategy picks.
func payOff(today date.Date, debts []Debt, extra Cents, strategy string) Payoff {
	result := Payoff{Strategy: strategy, Order: []PayoffStep{}}
	balances := make([]Cents, len(debts))
	pool := Cents(0)
	for i, d := range debts {
		balances[i] = d.Balance
		pool += d.Payment
	}
	if strategy != MinimumOnly {
		pool += extra
	}

	open := func() []int {
		var idx []int
		for i, b := range balances {
			if b > 0 {
				idx = append(idx, i)
			}
		}
		return idx
	}

	for month := 0; month < maxPayoffMonths; month++ {
		active := open()
		if len(active) == 0 {
			break
		}
		start := today.AddMonths(month)
		for _, i := range active {
			interest := MonthlyInterest(balances[i], debts[i].rateIn(start))
			balances[i] += interest
			result.Interest += interest
		}

		left := pool
		for _, i := range active {
			pay := min(debts[i].Payment, balances[i])
			balances[i] -= pay
			left -= pay
		}
		if strategy != MinimumOnly {
			slices.SortStableFunc(active, func(a, b int) int {
				// A debt management plan takes extra money last, since its rates are usually reduced.
				last := cmp.Compare(planLast(debts[a]), planLast(debts[b]))
				// A promo rate ends, so the regular rate decides which debt costs most.
				if strategy == Snowball {
					return cmp.Or(last, cmp.Compare(balances[a], balances[b]), cmp.Compare(debts[b].Rate, debts[a].Rate))
				}
				return cmp.Or(last, cmp.Compare(debts[b].Rate, debts[a].Rate), cmp.Compare(balances[a], balances[b]))
			})
			for _, i := range active {
				if left <= 0 {
					break
				}
				pay := min(left, balances[i])
				balances[i] -= pay
				left -= pay
			}
		}

		paidOn := today.AddMonths(month + 1)
		for _, i := range active {
			if balances[i] == 0 {
				result.Order = append(result.Order, PayoffStep{ID: debts[i].ID, Name: debts[i].Name, PaidOffOn: paidOn})
				result.Months = month + 1
			}
		}
	}

	if len(open()) > 0 {
		result.Stuck = true
		return result
	}
	done := today.AddMonths(result.Months)
	result.DoneOn = &done

	return result
}

func insights(in DebtInput, report DebtReport) []Insight {
	out := []Insight{}
	for i, state := range report.Debts {
		d := in.Debts[i]
		if state.NeverPaidOff {
			out = append(out, Insight{
				Kind: "never_paid_off", DebtID: d.ID, DebtKind: d.Kind, Level: "warning",
				Title: fmt.Sprintf("%s won't get paid off at this payment", d.Name),
				Detail: fmt.Sprintf("%s a month doesn't cover the %s a month in interest, so the balance keeps growing. "+
					"Paying at least %s a month starts bringing it down.", whole(d.Payment), whole(state.MonthlyInterest), whole(state.MonthlyInterest+100_00)),
			})
		}
		if insight, ok := promoEnding(in.Today, d, state); ok {
			out = append(out, insight)
		}
		if d.Kind == DebtCard && d.Balance > 0 && state.CurrentRate > 0 {
			out = append(out, cardInterest(d, state))
		}
		if insight, ok := refinance(d, state, in.AskAt); ok {
			out = append(out, insight)
		}
		if d.Kind == DebtPlan {
			out = append(out, debtPlan(d))
			out = append(out, newCredit(d, in.Debts)...)
		}
	}
	if insight, ok := payoffOrder(report); ok {
		out = append(out, insight)
	}

	slices.SortStableFunc(out, func(a, b Insight) int {
		return cmp.Or(cmp.Compare(priority(a), priority(b)), cmp.Compare(b.Savings, a.Savings))
	})

	return out
}

// priority puts a debt that never gets paid off first, then what costs money now.
func priority(i Insight) int {
	switch {
	case i.Kind == "never_paid_off":
		return 0
	case i.Level == "warning":
		return 1
	}

	return 2
}

func promoEnding(today date.Date, d Debt, state DebtState) (Insight, bool) {
	if d.PromoEnds == nil || d.PromoRate == nil || d.Balance <= 0 || !today.Before(*d.PromoEnds) ||
		today.AddDays(promoWarningDays).Before(*d.PromoEnds) || *d.PromoRate >= d.Rate {
		return Insight{}, false
	}

	after := MonthlyInterest(d.Balance, d.Rate)
	return Insight{
		Kind: "promo_ending", DebtID: d.ID, DebtKind: d.Kind, Level: "warning",
		Title: fmt.Sprintf("%s's %s rate ends %s", d.Name, d.PromoRate, longDate(*d.PromoEnds)),
		Detail: fmt.Sprintf("After that the rate goes to %s, and the %s left would cost about %s a month in interest. "+
			"Paying it off by then avoids that. A goal set-aside spreads it over the paychecks before then.", d.Rate, whole(d.Balance), whole(after)),
		Savings: state.InterestLeft,
		Goal:    &SuggestedGoal{Name: "Pay off " + d.Name, Amount: d.Balance, Due: *d.PromoEnds},
	}, true
}

func cardInterest(d Debt, state DebtState) Insight {
	detail := fmt.Sprintf("At %s, the %s carried costs about %s a month, or %s a year if it stays the same.",
		state.CurrentRate, whole(d.Balance), whole(state.MonthlyInterest), whole(state.MonthlyInterest*12))
	insight := Insight{
		Kind: "card_interest", DebtID: d.ID, DebtKind: d.Kind, Level: "info",
		Title: fmt.Sprintf("%s costs about %s a month in interest", d.Name, whole(state.MonthlyInterest)),
	}
	if state.CurrentRate > creditUnionCap {
		insight.Level = "warning"
		detail += " Moving it to a lower rate card would cut that, as long as the new card gets paid down too."
		insight.AskAt = askAt[DebtCard]
		insight.Savings = (state.MonthlyInterest - MonthlyInterest(d.Balance, creditUnionCap)) * 12
	}
	insight.Detail = detail

	return insight
}

func refinance(d Debt, state DebtState, own []string) (Insight, bool) {
	margin, ok := refinanceMargin[d.Kind]
	if !ok || d.Benchmark == nil || state.NeverPaidOff || state.MonthsLeft < refinanceMonths || d.Balance < refinanceMinimum ||
		d.Rate <= d.Benchmark.Rate+margin {
		return Insight{}, false
	}

	n := state.MonthsLeft
	lower := AmortizedPayment(d.Balance, d.Benchmark.Rate, n)
	newInterest := lower*Cents(n) - d.Balance
	savings := state.InterestLeft - newInterest
	costs := Cents(0)
	if d.Kind == DebtMortgage {
		costs = d.Balance * 3 / 100
	}
	if savings-costs <= 0 {
		return Insight{}, false
	}

	detail := fmt.Sprintf("%s is %s over the %s %s (%s, %s). ", d.Rate, (d.Rate - d.Benchmark.Rate).points(), d.Benchmark.Rate,
		d.Benchmark.Label, d.Benchmark.Source, monthYear(d.Benchmark.AsOf))
	detail += fmt.Sprintf("Refinancing the %s left at that rate over the same %d months would lower the payment by about %s a month ",
		whole(d.Balance), n, whole(d.Payment-lower))
	if costs > 0 {
		detail += fmt.Sprintf("and save about %s in interest after an estimated %s in closing costs.", whole(savings-costs), whole(costs))
	} else {
		detail += fmt.Sprintf("and save about %s in interest, before any fees.", whole(savings))
	}
	if d.Kind == DebtStudent {
		detail += " Federal student loans lose income-driven repayment and forgiveness if refinanced privately."
	}

	return Insight{
		Kind: "rate_high", DebtID: d.ID, DebtKind: d.Kind, Level: "warning",
		Title:   fmt.Sprintf("%s's rate looks high", d.Name),
		Detail:  detail,
		Savings: savings - costs,
		AskAt:   slices.Concat(own, askAt[d.Kind]),
	}, true
}

func planLast(d Debt) int {
	if d.Kind == DebtPlan {
		return 1
	}

	return 0
}

func debtPlan(d Debt) Insight {
	detail := "The payoff plans put extra money toward other debts first, since this plan's rates are usually already reduced. "
	if d.Fee > 0 {
		detail += fmt.Sprintf("The %s a month that goes to the agency pays down nothing, so it's left out of the balance and interest. ", whole(d.Fee))
	}
	if len(d.Enrolled) > 0 {
		detail += fmt.Sprintf("Cards in a plan are closed: %s. ", strings.Join(d.Enrolled, ", "))
	}
	detail += "Most plans also ask you not to open new credit while you're in one, and a creditor that stops getting payments " +
		"through the plan can put its original rate and minimum payment back. Check the plan's agreement or ask your counselor before taking on anything new."

	return Insight{
		Kind: "debt_plan", DebtID: d.ID, DebtKind: d.Kind, Level: "info",
		Title:  fmt.Sprintf("Keep %s on its own payments", d.Name),
		Detail: detail,
	}
}

// newCredit flags debts that started after a debt management plan did, which most plans ask you
// not to take on.
func newCredit(plan Debt, debts []Debt) []Insight {
	out := []Insight{}
	if plan.StartedOn == nil {
		return out
	}
	for _, d := range debts {
		if d.ID == plan.ID && d.Kind == plan.Kind || d.StartedOn == nil || d.FromPaycheck || !plan.StartedOn.Before(*d.StartedOn) {
			continue
		}
		out = append(out, Insight{
			Kind: "new_credit", DebtID: d.ID, DebtKind: d.Kind, Level: "warning",
			Title: fmt.Sprintf("%s started after %s began", d.Name, plan.Name),
			Detail: fmt.Sprintf("%s started %s, after %s began %s. Most debt management plans ask you not to open new credit while "+
				"you're in one. Check with your counselor that it doesn't put the plan's reduced rates at risk.",
				d.Name, longDate(*d.StartedOn), plan.Name, longDate(*plan.StartedOn)),
		})
	}

	return out
}

func payoffOrder(report DebtReport) (Insight, bool) {
	payoffs := map[string]*Payoff{}
	for i := range report.Payoffs {
		payoffs[report.Payoffs[i].Strategy] = &report.Payoffs[i]
	}
	best, other := payoffs[Avalanche], payoffs[Snowball]
	if best == nil || len(best.Order) < 2 || best.Stuck {
		return Insight{}, false
	}
	if other != nil && !other.Stuck && other.Interest < best.Interest {
		best, other = other, best
	}

	detail := fmt.Sprintf("When a debt is paid off, put its payment toward the next one. %s, everything is paid off by %s with %s in interest.",
		strategyWords[best.Strategy], monthYear(*best.DoneOn), whole(best.Interest))
	if other != nil && !other.Stuck && other.Interest > best.Interest {
		detail += fmt.Sprintf(" %s costs %s more.", strategyWords[other.Strategy], whole(other.Interest-best.Interest))
	}
	savings := Cents(0)
	if minimum := payoffs[MinimumOnly]; minimum != nil {
		if minimum.Stuck {
			detail += " Paying only each debt's own payment never clears them all."
		} else if minimum.Interest > best.Interest {
			savings = minimum.Interest - best.Interest
			detail += fmt.Sprintf(" Paying only each debt's own payment takes until %s and costs %s more.", monthYear(*minimum.DoneOn), whole(savings))
		}
	}

	return Insight{
		Kind: "payoff_order", Level: "info",
		Title:   "Pay " + firstTarget(best.Strategy, report) + " first",
		Detail:  detail,
		Savings: savings,
	}, true
}

var strategyWords = map[string]string{Avalanche: "Highest rate first", Snowball: "Smallest balance first"}

// firstTarget is the debt a strategy puts extra money toward first.
func firstTarget(strategy string, report DebtReport) string {
	best := DebtState{}
	for _, d := range report.Debts {
		if d.Payment <= 0 || d.Balance <= 0 || (d.Kind == DebtPlan && best.Name != "") {
			continue
		}
		if best.Kind == DebtPlan && d.Kind != DebtPlan {
			best = d
			continue
		}
		better := d.Rate > best.Rate || (d.Rate == best.Rate && d.Balance < best.Balance)
		if strategy == Snowball {
			better = d.Balance < best.Balance || (d.Balance == best.Balance && d.Rate > best.Rate)
		}
		if best.Name == "" || better {
			best = d
		}
	}

	return best.Name
}

func (r Rate) points() string {
	s := strconv.FormatFloat(float64(r)/1000, 'f', 2, 64)
	s = strings.TrimSuffix(strings.TrimRight(s, "0"), ".")
	if s == "1" {
		return "1 point"
	}

	return s + " points"
}

// whole is cents as whole dollars, such as $1,234.
func whole(c Cents) string {
	sign := ""
	if c < 0 {
		sign, c = "-", -c
	}
	digits := strconv.FormatInt((c+50)/100, 10)
	var b strings.Builder
	for i, r := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}

	return sign + "$" + b.String()
}

func longDate(d date.Date) string { return d.Format("Jan 2, 2006") }

func monthYear(d date.Date) string { return d.Format("January 2006") }
