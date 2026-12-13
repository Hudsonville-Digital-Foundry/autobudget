package budget

import (
	"cmp"
	"math"
	"slices"

	"go.laravel.com/date"
)

// Member is one person whose paychecks feed the bills account.
type Member struct {
	ID   int64
	Name string
	Pay  PaySchedule
	// TakeHome is one paycheck after taxes, or 0 when unknown. When everyone's is known, shared
	// set-asides split by income; otherwise they split evenly.
	TakeHome Cents
	// Deposit is what a direct-deposit split sends to this account every payday, or 0 when the
	// member moves money by hand. A deposit lands whatever the plan needs, so the plan builds on
	// it: catch-up is only what has to go in on top, and a deposit above the steady amount puts
	// the account ahead.
	Deposit Cents
	// Fixed is a set amount this member's paycheck puts toward the shared set-asides every payday,
	// or 0 to split them by take-home. The other members split what's left, so a paycheck that
	// varies doesn't make everyone's transfer swing.
	Fixed Cents
	// Variable marks pay that changes from check to check, such as hourly pay.
	Variable bool
}

// SetAside is a bill or goal: an amount, and when it's due.
type SetAside struct {
	ID     int64
	Name   string
	Amount Cents
	Repeat Repeat
	// MemberID pays for it alone; 0 shares it across everyone's paychecks.
	MemberID int64
	// CardID is the card it's charged to, or 0 when the account pays it directly.
	CardID int64
	// Since is when saving for a one-time goal began, for its "should have now".
	Since date.Date
	// FinalAmount is a last payment that differs from the rest, such as a pay-later plan's smaller
	// last installment, or 0 when it's the same.
	FinalAmount Cents
	// Variable marks a bill whose amount changes, such as groceries.
	Variable bool
	// Paid is what has already left the account toward a due date, by that date, such as groceries
	// bought before it or gifts bought before Christmas. The due date then takes only the rest.
	Paid map[date.Date]Cents
}

// lateGraceDays is how long after a fixed bill's due date its charge can post and still count
// toward that due date, rather than the next one.
const lateGraceDays = 5

// DueFor is the due date spending on a day counts toward: a one-time goal's date, or the first
// due date on or after the day. A fixed bill charged a few days late counts toward the due date
// it was for. It's false once a set-aside that ends has no due date left.
func (s SetAside) DueFor(day date.Date) (date.Date, bool) {
	if s.Repeat.Unit == Once {
		return s.Repeat.Anchor, true
	}
	if !s.Variable {
		if previous, ok := s.Repeat.Previous(day.AddDays(1)); ok && previous.DaysUntil(day) <= lateGraceDays {
			return previous, true
		}
	}

	return s.Repeat.Next(day)
}

// PeriodStart is the first day whose spending counts toward a due date: the day after the one
// before it. A one-time goal counts everything, so its period has no start.
func (s SetAside) PeriodStart(due date.Date) (date.Date, bool) {
	if s.Repeat.Unit == Once {
		return date.Date{}, false
	}
	previous, ok := s.Repeat.Previous(due)
	if !ok {
		return date.Date{}, false
	}

	return previous.AddDays(1), true
}

// dueAmount is what still leaves the account on a due date: what comes due, less what was paid
// toward it already.
func (s SetAside) dueAmount(day date.Date) (Cents, Cents) {
	amount := s.AmountOn(day)
	paid := min(max(s.Paid[day], 0), amount)

	return amount - paid, paid
}

// AmountOn is what comes due on a due date: Amount, or FinalAmount on the last one.
func (s SetAside) AmountOn(day date.Date) Cents {
	if s.FinalAmount > 0 {
		if last, ok := s.Repeat.Last(); ok && s.Repeat.Unit != Once && day == last {
			return s.FinalAmount
		}
	}

	return s.Amount
}

// Remaining is what's left of a set-aside that ends: the payments due from today on, what they
// add up to, and the last due date. It's false for one that repeats for good.
func (s SetAside) Remaining(today date.Date) (int, Cents, date.Date, bool) {
	last, ok := s.Repeat.Last()
	if !ok || s.Repeat.Unit == Once {
		return 0, 0, date.Date{}, false
	}

	payments, left := 0, Cents(0)
	for _, due := range s.Repeat.Dues(today.AddDays(-1), last) {
		payments++
		left += s.AmountOn(due)
	}

	return payments, left, last, true
}

// PresentValue is what is owed today on a set-aside that ends, when its payments include interest
// at an annual rate: each payment still to come, discounted by the rate for the periods until it.
// It's the payoff balance a lender like Affirm shows, where the plain sum of the payments would
// count the interest twice. At 0% it's the sum of the payments.
func (s SetAside) PresentValue(today date.Date, rate Rate) Cents {
	last, ok := s.Repeat.Last()
	if !ok || s.Repeat.Unit == Once {
		return 0
	}

	periodRate := 0.0
	if perYear := s.Repeat.PerYear(); perYear > 0 {
		periodRate = float64(rate) / 1000 / 100 / perYear
	}
	value := 0.0
	for i, due := range s.Repeat.Dues(today.AddDays(-1), last) {
		value += float64(s.AmountOn(due)) / math.Pow(1+periodRate, float64(i+1))
	}

	return Cents(math.Round(value))
}

// ActiveOn says whether a payday on this day still saves toward it: a set-aside that ends stops
// counting in the steady transfer after its last due date.
func (s SetAside) ActiveOn(day date.Date) bool {
	if s.Repeat.Unit == Once {
		return true
	}
	last, ok := s.Repeat.Last()

	return !ok || !day.After(last)
}

// Input is everything a plan needs.
type Input struct {
	Today     date.Date
	Members   []Member
	SetAsides []SetAside
	// Cards are the credit cards the account pays off.
	Cards []Card
	// Balance is what was in the bills account at the end of BalanceOn, after that day's payday
	// and bills.
	Balance   Cents
	BalanceOn date.Date
	// Cushion is the extra kept in the account. Nil means one month of recurring set-asides.
	Cushion *Cents
}

const (
	// horizonDays is how far ahead the plan looks: a year, plus room for one more due date.
	horizonDays = 400
	// timelineDays is how far ahead the home timeline lists events.
	timelineDays = 60
	// cushionPaychecks is how many paychecks it takes to build the cushion from nothing.
	cushionPaychecks = 6
	// aheadThreshold keeps a few cents of rounding from reading as "ahead".
	aheadThreshold Cents = 100
)

type Status string

const (
	OnTrack Status = "on_track"
	Ahead   Status = "ahead"
	Short   Status = "short"
)

// Plan is the answer: what to move each payday, and whether the account is on track.
type Plan struct {
	Status Status `json:"status"`
	// ShortBy is the catch-up still to come, including NowNeeded. AheadBy is what the account holds
	// beyond what it needs at its lowest point in the next year.
	ShortBy Cents `json:"short_by"`
	AheadBy Cents `json:"ahead_by"`
	// NowNeeded is money that must go in before the next payday, because a due date comes first.
	NowNeeded Cents `json:"now_needed"`

	EstimatedBalance Cents     `json:"estimated_balance"`
	BalanceOn        date.Date `json:"balance_on"`
	Cushion          Cents     `json:"cushion"`
	// CoveredThrough is the last due date today's balance pays for without another paycheck.
	CoveredThrough *date.Date `json:"covered_through"`

	// Transfers is each member's next transfer.
	Transfers []Transfer `json:"transfers"`
	// SteadyTotal is every member's steady amount added up, the "then $X" once catch-up ends.
	SteadyTotal Cents `json:"steady_total"`
	// DepositTotal is every member's deposit split added up.
	DepositTotal Cents `json:"deposit_total"`
	// SplitChanges are the deposit splits that no longer match their steady amount: raise or lower
	// each to Steady at the employer, and catch-up stops being needed for it.
	SplitChanges []SplitChange `json:"split_changes"`
	// SteadyChanges are the days in the next year the steady transfer drops because a plan or loan
	// made its last payment.
	SteadyChanges []SteadyChange `json:"steady_changes"`
	// CushionHint is a cushion to suggest when someone's pay varies and the cushion is smaller
	// than one of their steady transfers, or 0.
	CushionHint Cents `json:"cushion_hint"`

	Paychecks []Paycheck      `json:"paychecks"`
	Timeline  []Event         `json:"timeline"`
	SetAsides []SetAsideState `json:"set_asides"`
	Months    []MonthTotal    `json:"months"`
	Cards     []CardState     `json:"cards"`
}

// Transfer is what one member moves to bills on their next payday.
type Transfer struct {
	MemberID int64     `json:"member_id"`
	Name     string    `json:"name"`
	Payday   date.Date `json:"payday"`
	Amount   Cents     `json:"amount"`
	Steady   Cents     `json:"steady"`
	// Deposit is the member's deposit split, or 0. Amount above it is a transfer to make by hand.
	Deposit Cents `json:"deposit"`
	// CatchUpPaydays is how many of the member's paydays, starting with this one, carry catch-up.
	CatchUpPaydays int `json:"catch_up_paydays"`
}

// SplitChange is a member's deposit split that should become their steady amount.
type SplitChange struct {
	MemberID int64  `json:"member_id"`
	Name     string `json:"name"`
	Split    Cents  `json:"split"`
	Steady   Cents  `json:"steady"`
}

// SteadyChange is a drop in the steady transfer once set-asides that end are paid off.
type SteadyChange struct {
	// On is the first day without them, the day after their last payment.
	On     date.Date `json:"on"`
	Ending []string  `json:"ending"`
	// From and To are the steady total before and after, and ByMember each member's new amount.
	From     Cents           `json:"from"`
	To       Cents           `json:"to"`
	ByMember map[int64]Cents `json:"by_member"`
}

// Paycheck is one payday in the plan.
type Paycheck struct {
	MemberID int64     `json:"member_id"`
	Date     date.Date `json:"date"`
	Steady   Cents     `json:"steady"`
	Deposit  Cents     `json:"deposit"`
	CatchUp  Cents     `json:"catch_up"`
	Amount   Cents     `json:"amount"`
}

type EventKind string

const (
	PaydayEvent EventKind = "payday"
	DueEvent    EventKind = "due"
)

// Event is a payday or due date, with the expected balance after it.
type Event struct {
	Date    date.Date `json:"date"`
	Kind    EventKind `json:"kind"`
	Label   string    `json:"label"`
	Amount  Cents     `json:"amount"`
	Balance Cents     `json:"balance"`
	// ID is the member for a payday, the set-aside for a due date, and the card for a card payment.
	ID int64 `json:"id"`
	// Card marks a card's autopay, which pays every set-aside charged on that statement.
	Card bool `json:"card"`
	// Paid is what already left the account toward a due date, so Amount is only the rest.
	Paid Cents `json:"paid"`
}

// SetAsideState is how one set-aside stands.
type SetAsideState struct {
	ID int64 `json:"id"`
	// Monthly is its cost averaged over a month, and PerPaycheck what it adds to each member's
	// steady transfer.
	Monthly     Cents           `json:"monthly"`
	PerPaycheck map[int64]Cents `json:"per_paycheck"`
	NextDue     *date.Date      `json:"next_due"`
	// ShouldHave is what should already be saved toward the next due date.
	ShouldHave Cents `json:"should_have"`
	// For one that ends: LastDue is its final due date, PaymentsLeft and Left the payments and
	// money still to go from today, and Ended says the last one has passed.
	LastDue      *date.Date `json:"last_due"`
	PaymentsLeft int        `json:"payments_left"`
	Left         Cents      `json:"left"`
	Ended        bool       `json:"ended"`
}

// MonthTotal is the projected balance through one calendar month.
type MonthTotal struct {
	Month  string `json:"month"`
	Lowest Cents  `json:"lowest"`
	End    Cents  `json:"end"`
}

// Calculate works out the plan.
//
// Each member's steady transfer is their share of every set-aside's yearly cost, divided by their
// paychecks in a year. The plan then walks a year of paydays and due dates, the way a mortgage
// servicer projects an escrow account: where the balance would dip below the cushion, the
// shortfall is spread evenly over the paychecks before that date as catch-up.
func Calculate(in Input) Plan {
	shares := sharesOf(in)
	steadies := newSteadies(in)
	steady := steadies.on(in.Today)
	cushion := cushionOf(in)

	end := in.Today.AddDays(horizonDays)
	estimated, upcoming := events(in, end, steadies)
	paydays := paydayIndexes(upcoming)
	base := map[int]Cents{}
	for _, i := range paydays {
		base[i] = steadies.base(upcoming[i].ID, upcoming[i].Date)
	}

	nowNeeded, extras := catchUp(upcoming, paydays, base, estimated, cushion)

	plan := Plan{
		EstimatedBalance: estimated,
		BalanceOn:        in.BalanceOn,
		Cushion:          cushion,
		NowNeeded:        nowNeeded,
		CoveredThrough:   coveredThrough(upcoming, estimated),
		Transfers:        []Transfer{},
		Paychecks:        []Paycheck{},
		Timeline:         []Event{},
	}
	for _, member := range in.Members {
		plan.SteadyTotal += steady[member.ID]
	}

	balance := estimated + nowNeeded
	lowestSpare := balance - cushion
	timelineEnd := in.Today.AddDays(timelineDays)
	for i, event := range upcoming {
		switch event.Kind {
		case PaydayEvent:
			catchUp := extras[i]
			event.Amount = base[i] + catchUp
			plan.Paychecks = append(plan.Paychecks, Paycheck{
				MemberID: event.ID, Date: event.Date, Steady: steadies.on(event.Date)[event.ID], Deposit: deposit(in.Members, event.ID),
				CatchUp: catchUp, Amount: event.Amount,
			})
			balance += event.Amount
			plan.ShortBy += catchUp
		case DueEvent:
			balance -= event.Amount
		}
		event.Balance = balance
		lowestSpare = min(lowestSpare, balance-cushion)
		if !event.Date.After(timelineEnd) {
			plan.Timeline = append(plan.Timeline, event)
		}
		upcoming[i] = event
	}
	plan.ShortBy += nowNeeded

	switch {
	case plan.ShortBy > 0:
		plan.Status = Short
	case lowestSpare >= aheadThreshold:
		plan.Status, plan.AheadBy = Ahead, lowestSpare
	default:
		plan.Status = OnTrack
	}

	plan.Transfers = transfers(in.Members, plan.Paychecks)
	plan.SplitChanges = []SplitChange{}
	for _, member := range in.Members {
		plan.DepositTotal += member.Deposit
		if member.Deposit > 0 && member.Deposit != steady[member.ID] {
			plan.SplitChanges = append(plan.SplitChanges, SplitChange{MemberID: member.ID, Name: member.Name, Split: member.Deposit, Steady: steady[member.ID]})
		}
	}
	plan.SteadyChanges = steadyChanges(in, steadies, end)
	plan.CushionHint = cushionHint(in, steady, cushion)
	plan.SetAsides = setAsideStates(in, shares)
	plan.Cards = cardStates(in)
	plan.Months = months(in.Today, estimated+nowNeeded, upcoming)

	return plan
}

// Steady is each member's steady transfer per paycheck, for comparing two versions of a budget
// without running the whole plan.
func Steady(in Input) map[int64]Cents {
	return steadyAmounts(in, in.Today)
}

// DefaultCushion is one month of every recurring set-aside still being paid on today.
func DefaultCushion(setAsides []SetAside, today date.Date) Cents {
	var yearly float64
	for _, setAside := range setAsides {
		if setAside.ActiveOn(today) {
			yearly += float64(setAside.Amount) * setAside.Repeat.PerYear()
		}
	}

	return Cents(math.Round(yearly / 12))
}

// steadies works out the steady transfer on any day, which drops after each plan that ends makes
// its last payment. Days are cached, since every payday asks.
type steadies struct {
	in    Input
	cache map[date.Date]map[int64]Cents
}

func newSteadies(in Input) *steadies {
	return &steadies{in: in, cache: map[date.Date]map[int64]Cents{}}
}

func (s *steadies) on(day date.Date) map[int64]Cents {
	if steady, ok := s.cache[day]; ok {
		return steady
	}
	steady := steadyAmounts(s.in, day)
	s.cache[day] = steady

	return steady
}

// base is what lands on a member's payday before any catch-up: the deposit split where there is
// one, otherwise the steady transfer for that day.
func (s *steadies) base(memberID int64, day date.Date) Cents {
	if amount := deposit(s.in.Members, memberID); amount > 0 {
		return amount
	}

	return s.on(day)[memberID]
}

// steadyChanges lists each day before end when set-asides that end drop out of the steady
// transfer.
func steadyChanges(in Input, steadies *steadies, end date.Date) []SteadyChange {
	ending := map[date.Date][]string{}
	for _, setAside := range in.SetAsides {
		if setAside.Repeat.Unit == Once {
			continue
		}
		last, ok := setAside.Repeat.Last()
		if !ok || last.Before(in.Today) || !last.Before(end) {
			continue
		}
		ending[last] = append(ending[last], setAside.Name)
	}

	changes := []SteadyChange{}
	for last, names := range ending {
		before, after := steadies.on(last), steadies.on(last.AddDays(1))
		change := SteadyChange{On: last.AddDays(1), Ending: names, ByMember: map[int64]Cents{}}
		for _, member := range in.Members {
			change.From += before[member.ID]
			change.To += after[member.ID]
			change.ByMember[member.ID] = after[member.ID]
		}
		if change.From != change.To {
			slices.Sort(change.Ending)
			changes = append(changes, change)
		}
	}
	slices.SortFunc(changes, func(a, b SteadyChange) int { return cmp.Compare(a.On.String(), b.On.String()) })

	return changes
}

func deposit(members []Member, id int64) Cents {
	for _, member := range members {
		if member.ID == id {
			return member.Deposit
		}
	}

	return 0
}

func cushionOf(in Input) Cents {
	if in.Cushion != nil {
		return max(*in.Cushion, 0)
	}

	return DefaultCushion(in.SetAsides, in.Today)
}

// sharesOf is each set-aside's split across members, as fractions that add up to 1. A shared
// set-aside splits the way all of them do today.
func sharesOf(in Input) map[int64]map[int64]float64 {
	shared := splitOf(in.Members)
	var total float64
	yearly := sharedYearly(in, in.Today)
	for _, amount := range yearly {
		total += amount
	}
	if total > 0 {
		shared = map[int64]float64{}
		for id, amount := range yearly {
			shared[id] = amount / total
		}
	}

	shares := map[int64]map[int64]float64{}
	for _, setAside := range in.SetAsides {
		if assigned(in, setAside) {
			shares[setAside.ID] = map[int64]float64{setAside.MemberID: 1}
		} else {
			shares[setAside.ID] = shared
		}
	}

	return shares
}

// splitOf is how members split shared set-asides among themselves: by yearly take-home when
// everyone's is known, and evenly otherwise.
func splitOf(members []Member) map[int64]float64 {
	even := map[int64]float64{}
	byIncome := map[int64]float64{}
	var income float64
	everyoneKnown := true
	for _, member := range members {
		even[member.ID] = 1 / float64(len(members))
		if member.TakeHome <= 0 {
			everyoneKnown = false
		}
		yearly := float64(member.TakeHome) * float64(member.Pay.PerYear())
		byIncome[member.ID] = yearly
		income += yearly
	}
	if !everyoneKnown || income <= 0 {
		return even
	}
	for id := range byIncome {
		byIncome[id] /= income
	}

	return byIncome
}

// sharedYearly is each member's yearly part of the shared set-asides still paid on day. A member
// with a fixed amount pays that, up to the whole cost; the rest splits across the others, or across
// everyone when every member has a fixed amount.
func sharedYearly(in Input, day date.Date) map[int64]float64 {
	var total float64
	for _, setAside := range in.SetAsides {
		if !assigned(in, setAside) && setAside.ActiveOn(day) {
			total += float64(setAside.Amount) * setAside.Repeat.PerYear()
		}
	}

	yearly := map[int64]float64{}
	var fixedTotal float64
	rest := []Member{}
	for _, member := range in.Members {
		if member.Fixed > 0 {
			yearly[member.ID] = float64(member.Fixed) * float64(member.Pay.PerYear())
			fixedTotal += yearly[member.ID]
		} else {
			rest = append(rest, member)
		}
	}
	if fixedTotal > total {
		for id := range yearly {
			yearly[id] *= total / fixedTotal
		}
		fixedTotal = total
	}
	if len(rest) == 0 {
		rest = in.Members
	}
	for id, share := range splitOf(rest) {
		yearly[id] += (total - fixedTotal) * share
	}

	return yearly
}

// assigned says whether one member pays for a set-aside alone.
func assigned(in Input, setAside SetAside) bool {
	return slices.ContainsFunc(in.Members, func(m Member) bool { return m.ID == setAside.MemberID })
}

func steadyAmounts(in Input, day date.Date) map[int64]Cents {
	perYear := sharedYearly(in, day)
	for _, setAside := range in.SetAsides {
		if assigned(in, setAside) && setAside.ActiveOn(day) {
			perYear[setAside.MemberID] += float64(setAside.Amount) * setAside.Repeat.PerYear()
		}
	}

	steady := map[int64]Cents{}
	for _, member := range in.Members {
		steady[member.ID] = ceil(perYear[member.ID] / float64(member.Pay.PerYear()))
	}

	return steady
}

// events returns the balance estimated for the start of today, and every payday and due date
// from today to end. Paydays and bills between the last balance and today are assumed to have
// happened as planned. On one day, the paycheck lands before the bills come out.
func events(in Input, end date.Date, steadies *steadies) (Cents, []Event) {
	all := []Event{}
	for _, member := range in.Members {
		for _, day := range member.Pay.Paydays(in.BalanceOn, end) {
			all = append(all, Event{Date: day, Kind: PaydayEvent, Label: member.Name, ID: member.ID})
		}
	}
	all = append(all, cardPayments(in, end)...)
	for _, setAside := range in.SetAsides {
		if slices.ContainsFunc(in.Cards, func(c Card) bool { return c.ID == setAside.CardID }) {
			continue
		}
		for _, day := range setAside.Repeat.Dues(in.BalanceOn, end) {
			amount, paid := setAside.dueAmount(day)
			all = append(all, Event{Date: day, Kind: DueEvent, Label: setAside.Name, Amount: amount, Paid: paid, ID: setAside.ID})
		}
	}
	slices.SortStableFunc(all, func(a, b Event) int {
		if c := cmp.Compare(a.Date.String(), b.Date.String()); c != 0 {
			return c
		}
		if a.Kind != b.Kind {
			if a.Kind == PaydayEvent {
				return -1
			}
			return 1
		}
		return cmp.Compare(a.ID, b.ID)
	})

	balance := in.Balance
	upcoming := []Event{}
	for _, event := range all {
		if !event.Date.Before(in.Today) {
			upcoming = append(upcoming, event)
			continue
		}
		if event.Kind == PaydayEvent {
			balance += steadies.base(event.ID, event.Date)
		} else {
			balance -= event.Amount
		}
	}

	return balance, upcoming
}

func paydayIndexes(upcoming []Event) []int {
	indexes := []int{}
	for i, event := range upcoming {
		if event.Kind == PaydayEvent {
			indexes = append(indexes, i)
		}
	}

	return indexes
}

// catchUp finds what must go in before the first payday, and the catch-up each payday carries.
//
// It projects the balance with each payday's base amount alone (the deposit split, or the steady
// transfer). At each event the balance must stay at or
// above the floor: zero at first, rising to the full cushion over its first few paychecks. The
// running worst shortfall is how much catch-up must have gone in by then. Each payday then carries
// the smallest even amount that meets every deadline still ahead of it, so a shortfall is spread
// over the paychecks before its due date.
func catchUp(upcoming []Event, paydays []int, base map[int]Cents, start, cushion Cents) (Cents, map[int]Cents) {
	type deadline struct {
		index int
		need  Cents
	}

	balance := start
	seen := 0
	var worst Cents
	deadlines := []deadline{}
	for i, event := range upcoming {
		if event.Kind == PaydayEvent {
			balance += base[i]
			seen++
		} else {
			balance -= event.Amount
		}
		floor := cushion * Cents(min(seen, cushionPaychecks)) / cushionPaychecks
		if short := floor - balance; short > worst {
			worst = short
			deadlines = append(deadlines, deadline{index: i, need: worst})
		}
	}

	var nowNeeded Cents
	for _, d := range deadlines {
		if len(paydays) > 0 && d.index >= paydays[0] {
			break
		}
		nowNeeded = d.need
	}

	extras := map[int]Cents{}
	var given Cents
	for p, index := range paydays {
		var rate float64
		for _, d := range deadlines {
			if d.index < index {
				continue
			}
			remaining := float64(d.need - nowNeeded - given)
			if remaining <= 0 {
				continue
			}
			count := 0
			for _, other := range paydays[p:] {
				if other <= d.index {
					count++
				}
			}
			rate = max(rate, remaining/float64(count))
		}
		extras[index] = ceil(rate)
		given += extras[index]
	}

	return nowNeeded, extras
}

// coveredThrough is the last due date the balance pays for, taking bills in date order with no
// paychecks in between.
func coveredThrough(upcoming []Event, balance Cents) *date.Date {
	var covered *date.Date
	for _, event := range upcoming {
		if event.Kind != DueEvent {
			continue
		}
		if balance < event.Amount {
			break
		}
		balance -= event.Amount
		day := event.Date
		covered = &day
	}

	return covered
}

func transfers(members []Member, paychecks []Paycheck) []Transfer {
	next := []Transfer{}
	for _, member := range members {
		transfer := Transfer{MemberID: member.ID, Name: member.Name, Deposit: member.Deposit}
		found := false
		for _, paycheck := range paychecks {
			if paycheck.MemberID != member.ID {
				continue
			}
			if !found {
				found = true
				transfer.Payday, transfer.Amount, transfer.Steady = paycheck.Date, paycheck.Amount, paycheck.Steady
			}
			if paycheck.CatchUp == 0 {
				break
			}
			transfer.CatchUpPaydays++
		}
		if found {
			next = append(next, transfer)
		}
	}

	return next
}

func setAsideStates(in Input, shares map[int64]map[int64]float64) []SetAsideState {
	states := []SetAsideState{}
	for _, setAside := range in.SetAsides {
		yearly := float64(setAside.Amount) * setAside.Repeat.PerYear()
		if !setAside.ActiveOn(in.Today) {
			yearly = 0
		}
		state := SetAsideState{ID: setAside.ID, Monthly: Cents(math.Round(yearly / 12)), PerPaycheck: map[int64]Cents{}}
		if payments, left, last, ok := setAside.Remaining(in.Today); ok {
			state.LastDue, state.PaymentsLeft, state.Left = &last, payments, left
			state.Ended = last.Before(in.Today)
		}
		for _, member := range in.Members {
			if share := shares[setAside.ID][member.ID]; share > 0 {
				state.PerPaycheck[member.ID] = ceil(yearly * share / float64(member.Pay.PerYear()))
			}
		}

		next, ok := setAside.Repeat.Next(in.Today)
		if ok {
			state.NextDue = &next
			state.ShouldHave = shouldHave(setAside, in.Today, next)
		}
		states = append(states, state)
	}

	return states
}

// shouldHave is how much of the next due amount should be saved by today, if saving went evenly
// since the last due date (or, for a one-time goal, since saving began).
func shouldHave(setAside SetAside, today, next date.Date) Cents {
	start, ok := setAside.Repeat.Previous(next)
	if !ok {
		start = setAside.Since
	}
	if start.IsZero() || !start.Before(next) {
		return 0
	}

	total := start.DaysUntil(next)
	elapsed := min(max(start.DaysUntil(today), 0), total)

	return Cents(math.Round(float64(setAside.AmountOn(next)) * float64(elapsed) / float64(total)))
}

func months(today date.Date, start Cents, upcoming []Event) []MonthTotal {
	list := []MonthTotal{}
	balance := start
	month := firstOfMonth(today)
	i := 0
	for range 12 {
		next := month.AddMonths(1)
		current := MonthTotal{Month: month.Format("2006-01"), Lowest: balance}
		for ; i < len(upcoming) && upcoming[i].Date.Before(next); i++ {
			balance = upcoming[i].Balance
			current.Lowest = min(current.Lowest, balance)
		}
		current.End = balance
		list = append(list, current)
		month = next
	}

	return list
}

func ceil(cents float64) Cents {
	// Round first so 100.0000001 from float division doesn't become 101...
	return Cents(math.Ceil(math.Round(cents*1e6) / 1e6))
}
