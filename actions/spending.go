package actions

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"autobudget/live"
	"autobudget/models"
)

const (
	// closeShare is how much of a bill or goal can be spent before it reads as close to its limit.
	closeShare = 0.75
	// ruleDays is how far back a new rule, or a sync, looks for transactions to match.
	ruleDays = 60
)

const (
	SpendingClose = "close"
	SpendingOver  = "over"
)

// Split is the part of a transaction that paid for one bill or goal, in cents, above zero.
type Split struct {
	SetAsideID int64
	Amount     int64
}

// MatchView is one bill or goal a transaction paid for, with its name.
type MatchView struct {
	SetAsideID int64     `json:"set_aside_id"`
	Name       string    `json:"name"`
	Amount     int64     `json:"amount"`
	DueOn      date.Date `json:"due_on"`
	// Rule is true when a rule matched it rather than a person.
	Rule bool `json:"rule"`
}

// FindBankTransaction finds a transaction in a bank account this person may see.
func FindBankTransaction(ctx context.Context, user *models.User, id int64) (models.BankTransaction, error) {
	transaction, err := model.Find[models.BankTransaction](ctx, id)
	if db.IsNotFound(err) {
		return transaction, ErrNotFound
	}
	if err != nil {
		return transaction, err
	}
	if _, err := FindBankAccount(ctx, user, transaction.BankAccountID); err != nil {
		return transaction, err
	}

	return transaction, nil
}

// MatchTransaction says what a transaction paid for, replacing what it was matched to before: one
// bill or goal for the whole amount, or several when one receipt covered more than one. The parts
// may add up to less than the transaction, leaving the rest unmatched; none unmatches it. A refund
// matched to a bill takes its amount back off what was spent. Remember, with one bill or goal,
// matches later transactions whose description contains it the same way.
func MatchTransaction(ctx context.Context, user *models.User, t models.BankTransaction, splits []Split, remember string) ([]models.Match, error) {
	today, err := householdToday(ctx, user.HouseholdID)
	if err != nil {
		return nil, err
	}

	total, sum := abs(t.Amount), int64(0)
	setAsides := []models.SetAside{}
	matches := []models.Match{}
	for _, split := range splits {
		if split.Amount <= 0 {
			return nil, &Problem{"splits", "Give each part an amount above zero."}
		}
		if slices.ContainsFunc(setAsides, func(s models.SetAside) bool { return s.ID == split.SetAsideID }) {
			return nil, &Problem{"splits", "Each bill or goal can only be listed once. Add its amounts together."}
		}
		s, _, err := FindSetAside(ctx, user, split.SetAsideID)
		if err == ErrNotFound || (err == nil && s.ArchivedAt != nil) {
			return nil, &Problem{"splits", "Pick a bill or goal you can see."}
		}
		if err != nil {
			return nil, err
		}
		due, ok := dueFor(s, t, today)
		if !ok {
			return nil, &Problem{"splits", s.Name + " has no due dates left to count it toward."}
		}
		sum += split.Amount
		setAsides = append(setAsides, s)
		spent := split.Amount
		if t.Amount > 0 {
			spent = -spent
		}
		matches = append(matches, models.Match{BankTransactionID: t.ID, SetAsideID: s.ID, Amount: spent, DueOn: due, UserID: &user.ID})
	}
	if sum > total {
		return nil, &Problem{"splits", fmt.Sprintf("The parts add up to $%s, more than the $%s transaction.", Dollars(sum), Dollars(total))}
	}
	remember = strings.TrimSpace(remember)
	if remember != "" && len(splits) != 1 {
		return nil, &Problem{"remember", "Only a transaction matched to one bill or goal can be remembered."}
	}

	before, err := model.Query[models.Match]().WhereEq("bank_transaction_id", t.ID).Get(ctx)
	if err != nil {
		return nil, err
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table("transaction_matches").WhereEq("bank_transaction_id", t.ID).Delete(ctx); err != nil {
			return err
		}
		if _, err := db.Table("match_suggestions").WhereEq("bank_transaction_id", t.ID).Delete(ctx); err != nil {
			return err
		}
		for i := range matches {
			if err := model.Create(ctx, &matches[i]); err != nil {
				return err
			}
		}
		if remember != "" {
			if _, err := SaveMatchRule(ctx, user, remember, setAsides[0]); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	names := []string{}
	for _, s := range setAsides {
		names = append(names, s.Name)
	}
	note := ""
	if len(names) > 0 {
		note = "matched " + shortDescription(t.Description) + " to " + strings.Join(names, " and ")
	}
	ids := []int64{}
	for _, m := range before {
		ids = append(ids, m.SetAsideID)
	}
	for _, s := range setAsides {
		ids = append(ids, s.ID)
	}
	announceSetAsides(ctx, ids, note)

	return matches, nil
}

// SaveMatchRule matches transactions whose description contains the pattern to a bill or goal,
// from now on and for the unmatched ones in the last 60 days. One pattern points at one bill or
// goal, so saving it again repoints it.
func SaveMatchRule(ctx context.Context, user *models.User, pattern string, s models.SetAside) (models.MatchRule, error) {
	pattern = strings.ToLower(strings.Join(strings.Fields(pattern), " "))
	if len(pattern) < 3 {
		return models.MatchRule{}, &Problem{"remember", "Use at least three letters of the description, such as KROGER."}
	}
	if s.ArchivedAt != nil {
		return models.MatchRule{}, &Problem{"set_aside_id", "Pick a bill or goal you can see."}
	}

	rule, err := model.Query[models.MatchRule]().WhereEq("household_id", user.HouseholdID).WhereEq("pattern", pattern).First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return rule, err
	}
	rule.HouseholdID, rule.UserID, rule.SetAsideID, rule.Pattern = user.HouseholdID, user.ID, s.ID, pattern
	if err := saveModel(ctx, &rule, rule.ID); err != nil {
		return rule, err
	}
	if _, err := db.Table("rule_suggestions").WhereEq("household_id", user.HouseholdID).WhereEq("pattern", pattern).Delete(ctx); err != nil {
		return rule, err
	}

	accounts, _, err := visibleAccounts(ctx, user)
	if err != nil {
		return rule, err
	}
	_, err = applyRules(ctx, user.HouseholdID, accounts)

	return rule, err
}

// RuleView is a rule with the bill or goal it matches to.
type RuleView struct {
	models.MatchRule
	SetAside string `json:"set_aside"`
	Budget   string `json:"budget"`
}

// MatchRules are the household's rules for the bills and goals this person can see.
func MatchRules(ctx context.Context, user *models.User) ([]RuleView, error) {
	budgets, err := VisibleBudgets(ctx, user)
	if err != nil {
		return nil, err
	}
	budgetNames := map[int64]string{}
	for _, b := range budgets {
		budgetNames[b.ID] = b.Name
	}
	rules, err := model.Query[models.MatchRule]().WhereEq("household_id", user.HouseholdID).OrderBy("pattern").Get(ctx)
	if err != nil {
		return nil, err
	}
	setAsides, err := setAsidesByID(ctx, user.HouseholdID, ruleSetAsideIDs(rules))
	if err != nil {
		return nil, err
	}

	views := []RuleView{}
	for _, rule := range rules {
		s, ok := setAsides[rule.SetAsideID]
		if _, visible := budgetNames[s.BudgetID]; !ok || !visible || s.ArchivedAt != nil {
			continue
		}
		views = append(views, RuleView{MatchRule: rule, SetAside: s.Name, Budget: budgetNames[s.BudgetID]})
	}

	return views, nil
}

// FindMatchRule finds a rule for a bill or goal this person can see.
func FindMatchRule(ctx context.Context, user *models.User, id int64) (models.MatchRule, error) {
	rules, err := MatchRules(ctx, user)
	if err != nil {
		return models.MatchRule{}, err
	}
	for _, rule := range rules {
		if rule.ID == id {
			return rule.MatchRule, nil
		}
	}

	return models.MatchRule{}, ErrNotFound
}

// DeleteMatchRule stops a rule matching new transactions. What it already matched stays.
func DeleteMatchRule(ctx context.Context, rule models.MatchRule) error {
	_, err := db.Table("match_rules").WhereEq("id", rule.ID).Delete(ctx)

	return err
}

// applyRules matches the unmatched spending of the last 60 days in these accounts by the household's
// rules: the longest pattern found in a description wins. A rule only reaches accounts its maker
// can see. It returns how many it matched.
func applyRules(ctx context.Context, householdID int64, accountIDs []int64) (int, error) {
	if len(accountIDs) == 0 {
		return 0, nil
	}
	rules, err := model.Query[models.MatchRule]().WhereEq("household_id", householdID).Get(ctx)
	if err != nil || len(rules) == 0 {
		return 0, err
	}
	slices.SortFunc(rules, func(a, b models.MatchRule) int { return cmp.Compare(len(b.Pattern), len(a.Pattern)) })
	setAsides, err := setAsidesByID(ctx, householdID, ruleSetAsideIDs(rules))
	if err != nil {
		return 0, err
	}

	type owner struct {
		UserID int64
		Shared bool
	}
	bankAccounts, err := model.Query[models.BankAccount]().WhereIn("id", accountIDs).Get(ctx)
	if err != nil {
		return 0, err
	}
	connectionIDs := []int64{}
	for _, a := range bankAccounts {
		connectionIDs = append(connectionIDs, a.BankConnectionID)
	}
	connections, err := model.Query[models.BankConnection]().WhereEq("household_id", householdID).WhereIn("id", connectionIDs).Get(ctx)
	if err != nil {
		return 0, err
	}
	accounts := map[int64]owner{}
	for _, a := range bankAccounts {
		for _, c := range connections {
			if c.ID == a.BankConnectionID {
				accounts[a.ID] = owner{UserID: c.UserID, Shared: a.Shared}
			}
		}
	}

	today, err := householdToday(ctx, householdID)
	if err != nil {
		return 0, err
	}
	transactions, err := model.Query[models.BankTransaction]().WhereIn("bank_account_id", accountIDs).Where("amount", "<", 0).
		WhereNotIn("id", db.Table("transaction_matches").Select("bank_transaction_id")).
		WhereGroup(func(q *model.Builder[models.BankTransaction]) *model.Builder[models.BankTransaction] {
			return q.WhereNull("posted_on").OrWhere("posted_on", ">=", today.AddDays(-ruleDays))
		}).Get(ctx)
	if err != nil {
		return 0, err
	}

	matched := 0
	for _, t := range transactions {
		account, ok := accounts[t.BankAccountID]
		if !ok {
			continue
		}
		description := strings.ToLower(strings.Join(strings.Fields(t.Description), " "))
		for _, rule := range rules {
			s, found := setAsides[rule.SetAsideID]
			if !found || s.ArchivedAt != nil || !strings.Contains(description, rule.Pattern) {
				continue
			}
			if !account.Shared && account.UserID != rule.UserID {
				continue
			}
			due, ok := dueFor(s, t, today)
			if !ok {
				continue
			}
			match := models.Match{BankTransactionID: t.ID, SetAsideID: s.ID, Amount: -t.Amount, DueOn: due}
			if err := model.Create(ctx, &match); err != nil {
				return matched, err
			}
			matched++
			break
		}
	}

	return matched, nil
}

// SetAsideSpending is spent against planned for one bill or goal, for the due date today counts
// toward. Amounts are in cents; Left is negative once spending goes past the plan.
type SetAsideSpending struct {
	ID       int64     `json:"id"`
	Name     string    `json:"name"`
	Kind     string    `json:"kind"`
	Variable bool      `json:"variable"`
	DueOn    date.Date `json:"due_on"`
	// From is the first day that counts, or nil for a one-time goal, where everything counts.
	From    *date.Date `json:"from"`
	Planned int64      `json:"planned"`
	Spent   int64      `json:"spent"`
	Left    int64      `json:"left"`
	Matches int        `json:"matches"`
	// Level is close when most of a variable bill or goal is spent, over when spending went past
	// it, and empty otherwise.
	Level string `json:"level"`
}

// Spending is spent against planned for a budget's variable bills and goals, and any other bill
// that has spending matched to it, in the order of the set-asides.
func Spending(ctx context.Context, b Budget) ([]SetAsideSpending, error) {
	today := b.Today(ctx)
	ids := []int64{}
	for _, s := range b.SetAsides {
		ids = append(ids, s.ID)
	}
	matches := []models.Match{}
	if len(ids) > 0 {
		var err error
		matches, err = model.Query[models.Match]().WhereIn("set_aside_id", ids).Where("due_on", ">=", today.AddDays(-1)).Get(ctx)
		if err != nil {
			return nil, err
		}
	}

	list := []SetAsideSpending{}
	for _, s := range b.SetAsides {
		in := SetAsideInput(s)
		due, ok := in.Repeat.Next(today)
		if in.Repeat.Unit == "once" {
			due, ok = in.Repeat.Anchor, true
		}
		if !ok {
			continue
		}
		row := SetAsideSpending{ID: s.ID, Name: s.Name, Kind: s.Kind, Variable: s.Variable, DueOn: due, Planned: in.AmountOn(due)}
		if start, ok := in.PeriodStart(due); ok {
			row.From = &start
		}
		for _, m := range matches {
			if m.SetAsideID == s.ID && m.DueOn == due {
				row.Spent += m.Amount
				row.Matches++
			}
		}
		tracked := s.Variable || s.Kind == models.Goal
		if !tracked && row.Matches == 0 {
			continue
		}
		row.Left = row.Planned - row.Spent
		switch {
		case row.Spent > row.Planned:
			row.Level = SpendingOver
		case tracked && row.Planned > 0 && float64(row.Spent) >= closeShare*float64(row.Planned):
			row.Level = SpendingClose
		}
		list = append(list, row)
	}

	return list, nil
}

// loadPaid is what already left a budget's own bank accounts toward each of its set-asides' due
// dates, by set-aside and due date, for the plan. Spending on another account, or on a card, isn't
// money out of this one.
func loadPaid(ctx context.Context, b Budget) (map[int64]map[date.Date]int64, error) {
	paid := map[int64]map[date.Date]int64{}
	ids := []int64{}
	for _, s := range b.SetAsides {
		if s.CardID == nil {
			ids = append(ids, s.ID)
		}
	}
	if len(ids) == 0 {
		return paid, nil
	}
	accounts, err := db.Table("budget_bank_accounts").WhereEq("budget_id", b.Budget.ID).Pluck[int64](ctx, "bank_account_id")
	if err != nil || len(accounts) == 0 {
		return paid, err
	}
	since := b.Today(ctx).AddDays(-ruleDays)
	if b.LastCheckIn != nil && b.LastCheckIn.On.Before(since) {
		since = b.LastCheckIn.On
	}
	matches, err := model.Query[models.Match]().WhereIn("set_aside_id", ids).Where("due_on", ">=", since).
		WhereIn("bank_transaction_id", db.Table("bank_transactions").WhereIn("bank_account_id", accounts).Select("id")).Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, m := range matches {
		if paid[m.SetAsideID] == nil {
			paid[m.SetAsideID] = map[date.Date]int64{}
		}
		paid[m.SetAsideID][m.DueOn] += m.Amount
	}

	return paid, nil
}

// withMatches fills in what each transaction paid for. A bill or goal in a budget this person
// can't see shows as private.
func withMatches(ctx context.Context, user *models.User, transactions []BankTransaction) error {
	ids := []int64{}
	for _, t := range transactions {
		ids = append(ids, t.ID)
	}
	if len(ids) == 0 {
		return nil
	}
	matches, err := model.Query[models.Match]().WhereIn("bank_transaction_id", ids).OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	setAsideIDs := []int64{}
	for _, m := range matches {
		setAsideIDs = append(setAsideIDs, m.SetAsideID)
	}
	setAsides, err := setAsidesByID(ctx, user.HouseholdID, setAsideIDs)
	if err != nil {
		return err
	}
	visible, err := visibleBudgetIDs(ctx, user)
	if err != nil {
		return err
	}

	for i := range transactions {
		transactions[i].Matches = []MatchView{}
		for _, m := range matches {
			if m.BankTransactionID != transactions[i].ID {
				continue
			}
			s := setAsides[m.SetAsideID]
			name := s.Name
			if !slices.Contains(visible, s.BudgetID) {
				name = "Someone's private budget"
			}
			transactions[i].Matches = append(transactions[i].Matches, MatchView{SetAsideID: m.SetAsideID, Name: name, Amount: m.Amount, DueOn: m.DueOn, Rule: m.UserID == nil})
		}
	}

	return nil
}

// carryMatches keeps what a pending charge was matched to when the bank posts it under a new ID:
// the posted transaction with the same amount, or for one matched whole, one from the same place
// whose amount changed a little, such as a tip added.
func carryMatches(ctx context.Context, gone []models.BankTransaction, matches []models.Match, saved []models.BankTransaction) error {
	if len(matches) == 0 {
		return nil
	}
	taken := map[int64]bool{}
	ids := []int64{}
	for _, t := range saved {
		ids = append(ids, t.ID)
	}
	already, err := db.Table("transaction_matches").WhereIn("bank_transaction_id", ids).Pluck[int64](ctx, "bank_transaction_id")
	if err != nil {
		return err
	}
	for _, id := range already {
		taken[id] = true
	}

	for _, old := range gone {
		group := []models.Match{}
		for _, m := range matches {
			if m.BankTransactionID == old.ID {
				group = append(group, m)
			}
		}
		if len(group) == 0 {
			continue
		}
		var into *models.BankTransaction
		for i, t := range saved {
			if !taken[t.ID] && t.Amount == old.Amount {
				into = &saved[i]
				break
			}
		}
		if into == nil && len(group) == 1 {
			for i, t := range saved {
				near := abs(t.Amount-old.Amount)*4 <= abs(old.Amount)
				if !taken[t.ID] && near && (t.Amount < 0) == (old.Amount < 0) && firstWord(t.Description) == firstWord(old.Description) {
					into = &saved[i]
					group[0].Amount = -t.Amount
					break
				}
			}
		}
		if into == nil {
			continue
		}
		taken[into.ID] = true
		for _, m := range group {
			m.ID, m.BankTransactionID = 0, into.ID
			if err := model.Create(ctx, &m); err != nil {
				return err
			}
		}
	}

	return nil
}

// dueFor is the due date of a set-aside that a transaction's spending counts toward, from the day
// it posted, or today while it's pending.
func dueFor(s models.SetAside, t models.BankTransaction, today date.Date) (date.Date, bool) {
	day := today
	if t.PostedOn != nil {
		day = *t.PostedOn
	}

	return SetAsideInput(s).DueFor(day)
}

// visibleAccounts are the IDs and names of the bank accounts this person may see.
func visibleAccounts(ctx context.Context, user *models.User) ([]int64, map[int64]string, error) {
	connections, err := BankConnections(ctx, user)
	if err != nil {
		return nil, nil, err
	}
	ids, names := []int64{}, map[int64]string{}
	for _, connection := range connections {
		for _, account := range connection.Accounts {
			ids = append(ids, account.ID)
			names[account.ID] = strings.TrimSpace(account.Bank + " " + account.Name)
		}
	}

	return ids, names, nil
}

func setAsidesByID(ctx context.Context, householdID int64, ids []int64) (map[int64]models.SetAside, error) {
	byID := map[int64]models.SetAside{}
	if len(ids) == 0 {
		return byID, nil
	}
	setAsides, err := model.Query[models.SetAside]().WhereEq("household_id", householdID).WhereIn("id", ids).Get(ctx)
	for _, s := range setAsides {
		byID[s.ID] = s
	}

	return byID, err
}

func ruleSetAsideIDs(rules []models.MatchRule) []int64 {
	ids := []int64{}
	for _, rule := range rules {
		ids = append(ids, rule.SetAsideID)
	}

	return ids
}

// announceSetAsides tells the household the budgets of these set-asides changed.
func announceSetAsides(ctx context.Context, ids []int64, note string) {
	budgets, err := model.Query[models.Budget]().WhereIn("id", db.Table("set_asides").WhereIn("id", append(ids, 0)).Select("budget_id")).Get(ctx)
	if err != nil {
		return
	}
	for _, b := range budgets {
		live.Changed(ctx, b, note)
		note = ""
	}
}

func householdToday(ctx context.Context, householdID int64) (date.Date, error) {
	household, err := model.Find[models.Household](ctx, householdID)
	if err != nil {
		return date.Date{}, err
	}

	return date.TodayIn(ctx, (Budget{Household: household}).Location()), nil
}

// shortDescription is the start of a bank description, for a note: KROGER #123 GRANDVILLE MI
// becomes KROGER #123 GRANDVILLE.
func shortDescription(description string) string {
	words := strings.Fields(description)
	if len(words) > 3 {
		words = words[:3]
	}

	return strings.Join(words, " ")
}

func transactionIDs(transactions []models.BankTransaction) []int64 {
	ids := []int64{}
	for _, t := range transactions {
		ids = append(ids, t.ID)
	}

	return ids
}

func firstWord(description string) string {
	words := strings.Fields(strings.ToLower(description))
	if len(words) == 0 {
		return ""
	}

	return words[0]
}

func abs(cents int64) int64 {
	if cents < 0 {
		return -cents
	}

	return cents
}
