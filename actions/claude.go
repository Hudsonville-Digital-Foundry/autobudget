package actions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"autobudget/claude"
	"autobudget/live"
	"autobudget/models"
)

const (
	// suggestBatch is the most transactions one call asks Claude about; the rest wait for the next.
	suggestBatch = 40
	// suggestDays is how far back Claude looks for purchases to match.
	suggestDays = 30
	// repeatDays is how far back Claude looks for purchases people keep matching by hand.
	repeatDays = 120
	// ruleShare is how much of what a proposed rule would catch must already point at its bill or
	// goal, so a rule doesn't send another bill's purchases there.
	ruleShare = 0.8
	// DefaultClaudeLimit is the monthly limit a new key starts with, in cents.
	DefaultClaudeLimit = 500
)

// ClaudeView is the household's Claude key as a page shows it: never the key itself.
type ClaudeView struct {
	Model        string     `json:"model"`
	KeyHint      string     `json:"key_hint"`
	MonthlyLimit int64      `json:"monthly_limit"`
	SpentCents   int64      `json:"spent"`
	SavedBy      string     `json:"saved_by"`
	CheckedAt    *time.Time `json:"checked_at"`
	LastError    *string    `json:"last_error"`
}

// ClaudeInput saves a key. Key may be empty to keep the saved one while changing the rest.
type ClaudeInput struct {
	Key          string
	Model        string
	MonthlyLimit int64
}

func claudeSetting(ctx context.Context, householdID int64) (*models.ClaudeSetting, error) {
	setting, err := model.Query[models.ClaudeSetting]().WhereEq("household_id", householdID).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}

	return &setting, err
}

// Claude is the household's Claude key, or nil when it has none.
func Claude(ctx context.Context, householdID int64) (*ClaudeView, error) {
	setting, err := claudeSetting(ctx, householdID)
	if err != nil || setting == nil {
		return nil, err
	}
	saver, err := model.Find[models.User](ctx, setting.UserID)
	if err != nil {
		return nil, err
	}
	spent, err := claudeSpent(ctx, householdID)
	if err != nil {
		return nil, err
	}
	hint := ""
	if setting.APIKey != nil {
		hint = keyHint(setting.APIKey.Value)
	}

	return &ClaudeView{
		Model: setting.Model, KeyHint: hint, MonthlyLimit: setting.MonthlyLimit, SpentCents: (spent + 9_999) / 10_000,
		SavedBy: saver.Name, CheckedAt: setting.CheckedAt, LastError: setting.LastError,
	}, nil
}

// SaveClaude saves the household's Claude key after Anthropic accepts it. Claude then sees the
// bank accounts the person saving it can see.
func SaveClaude(ctx context.Context, user *models.User, in ClaudeInput) error {
	if !slices.Contains(claude.Models, in.Model) {
		return &Problem{"model", "Pick one of the models listed."}
	}
	if in.MonthlyLimit < 100 {
		return &Problem{"monthly_limit", "Set a monthly limit of at least $1."}
	}
	setting, err := claudeSetting(ctx, user.HouseholdID)
	if err != nil {
		return err
	}
	in.Key = strings.TrimSpace(in.Key)
	if setting == nil && in.Key == "" {
		return &Problem{"key", "Paste a Claude API key."}
	}
	if setting == nil {
		setting = &models.ClaudeSetting{HouseholdID: user.HouseholdID}
	}
	if in.Key != "" {
		if err := claude.CheckKey(ctx, in.Key); err != nil {
			return &Problem{"key", "Anthropic didn't accept the key, so nothing was saved: " + err.Error() + "."}
		}
		setting.APIKey = new(crypt.NewEncrypted(in.Key))
		setting.UserID = user.ID
		setting.LastError = nil
	}
	setting.Model, setting.MonthlyLimit = in.Model, in.MonthlyLimit

	return saveModel(ctx, setting, setting.ID)
}

// ForgetClaude removes the household's key. Suggestions already made stay until someone answers them.
func ForgetClaude(ctx context.Context, user *models.User) error {
	_, err := db.Table("claude_settings").WhereEq("household_id", user.HouseholdID).Delete(ctx)

	return err
}

// SuggestEverywhere asks Claude about every household with a key. One household's trouble is saved
// for it to see and doesn't stop the rest.
func SuggestEverywhere(ctx context.Context) error {
	settings, err := model.Query[models.ClaudeSetting]().OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	for _, setting := range settings {
		if _, err := suggest(ctx, &setting); err != nil {
			var problem *Problem
			if !errors.As(err, &problem) {
				slog.ErrorContext(ctx, "claude suggestions failed", "household", setting.HouseholdID, "error", err)
			}
		}
	}

	return nil
}

// Suggested is how many new suggestions one look found.
type Suggested struct {
	Matches int `json:"matches"`
	Rules   int `json:"rules"`
	// Asked is false when there was nothing new to ask Claude about.
	Asked bool `json:"asked"`
}

// SuggestNow asks Claude about the household's unmatched purchases right away.
func SuggestNow(ctx context.Context, user *models.User) (Suggested, error) {
	setting, err := claudeSetting(ctx, user.HouseholdID)
	if err != nil {
		return Suggested{}, err
	}
	if setting == nil {
		return Suggested{}, &Problem{"claude", "Add a Claude API key in Settings first."}
	}

	return suggest(ctx, setting)
}

type askedTransaction struct {
	ID          int64     `json:"id"`
	Description string    `json:"description"`
	Amount      string    `json:"amount"`
	PostedOn    date.Date `json:"posted_on"`
	Account     string    `json:"account"`
}

type askedSetAside struct {
	ID       int64   `json:"id"`
	Name     string  `json:"name"`
	Budget   string  `json:"budget"`
	Kind     string  `json:"kind"`
	Amount   string  `json:"amount"`
	Repeats  string  `json:"repeats"`
	Variable bool    `json:"variable"`
	NextDue  string  `json:"next_due"`
	Notes    *string `json:"notes,omitempty"`
}

type repeatGroup struct {
	SetAsideID   int64    `json:"set_aside_id"`
	Descriptions []string `json:"descriptions"`
	fresh        bool
}

type answer struct {
	Matches []struct {
		TransactionID int64  `json:"transaction_id"`
		SetAsideID    int64  `json:"set_aside_id"`
		Reason        string `json:"reason"`
		Rule          string `json:"rule"`
	} `json:"matches"`
	Rules []struct {
		SetAsideID int64  `json:"set_aside_id"`
		Pattern    string `json:"pattern"`
		Reason     string `json:"reason"`
	} `json:"rules"`
}

const suggestSystem = `You help a household match bank purchases to the bills and goals they set money aside for, in a budgeting app called Autobudget. Each bill or goal has its own money set aside; matching a purchase to one shows how much of it has been spent.

You get the household's bills and goals, recent purchases nobody has matched yet, and groups of purchases people matched by hand to the same bill or goal.

Matches:
- Suggest a match only when the description makes it clear, such as KROGER for Groceries or NETFLIX.COM for a Netflix bill. Most everyday purchases belong to no bill or goal: leave those out. An empty list is a fine answer.
- Never match on the amount alone. A fixed bill usually matches one charge near its due date for about its amount. A variable bill, such as groceries, collects many purchases. A one-time goal, such as gifts or a trip, matches only purchases that clearly belong to it; its notes may say what was bought.
- rule is a short piece of the description that future charges from the same merchant will repeat, such as "kroger" or "costco whse", leaving out store numbers, dates, card numbers, and cities. Use "" when that merchant sells things that could belong to different bills or goals, or when it won't repeat.
- reason is one short, plain sentence a person reads, such as "Kroger is a grocery store."

Rules:
- For a group of hand-matched purchases, propose a pattern only when the same merchant text appears in two or more of its descriptions and future purchases there would belong to the same bill or goal. Use the same pattern form as rule above.

Use only the ids you were given.`

var suggestSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"matches": map[string]any{"type": "array", "items": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"transaction_id": map[string]any{"type": "integer"},
				"set_aside_id":   map[string]any{"type": "integer"},
				"reason":         map[string]any{"type": "string"},
				"rule":           map[string]any{"type": "string"},
			},
			"required":             []string{"transaction_id", "set_aside_id", "reason", "rule"},
			"additionalProperties": false,
		}},
		"rules": map[string]any{"type": "array", "items": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"set_aside_id": map[string]any{"type": "integer"},
				"pattern":      map[string]any{"type": "string"},
				"reason":       map[string]any{"type": "string"},
			},
			"required":             []string{"set_aside_id", "pattern", "reason"},
			"additionalProperties": false,
		}},
	},
	"required":             []string{"matches", "rules"},
	"additionalProperties": false,
}

// suggest asks Claude about the purchases a household hasn't matched and the ones it keeps matching
// by hand, within its monthly limit, and saves what Claude suggests for people to accept or
// dismiss. Rules run first, so Claude only sees what they didn't catch, and a purchase is asked
// about once.
func suggest(ctx context.Context, setting *models.ClaudeSetting) (Suggested, error) {
	result := Suggested{}
	user, err := model.Find[models.User](ctx, setting.UserID)
	if err != nil {
		return result, err
	}
	if setting.APIKey == nil || setting.APIKey.Value == "" {
		return result, saveClaudeProblem(ctx, setting, "The saved key no longer opens. Paste it again in Settings.")
	}
	spent, err := claudeSpent(ctx, setting.HouseholdID)
	if err != nil {
		return result, err
	}
	if spent >= setting.MonthlyLimit*10_000 {
		return result, saveClaudeProblem(ctx, setting, fmt.Sprintf("This month's $%s limit is used up, so Claude starts again next month. You can raise the limit in Settings.", Dollars(setting.MonthlyLimit)))
	}

	accounts, accountNames, err := visibleAccounts(ctx, &user)
	if err != nil {
		return result, err
	}
	today, err := householdToday(ctx, setting.HouseholdID)
	if err != nil {
		return result, err
	}
	transactions, err := model.Query[models.BankTransaction]().WhereIn("bank_account_id", append(accounts, 0)).
		Where("amount", "<", 0).WhereEq("pending", false).WhereNull("reviewed_at").
		Where("posted_on", ">=", today.AddDays(-suggestDays)).
		WhereNotIn("id", db.Table("transaction_matches").Select("bank_transaction_id")).
		OrderByDesc("posted_on").OrderByDesc("id").Limit(suggestBatch).Get(ctx)
	if err != nil {
		return result, err
	}
	setAsides, budgetNames, err := visibleSetAsides(ctx, &user)
	if err != nil {
		return result, err
	}
	repeats, err := handMatched(ctx, &user, accounts, setAsides, setting.CheckedAt, today)
	if err != nil {
		return result, err
	}
	ask := slices.DeleteFunc(slices.Clone(repeats), func(g repeatGroup) bool { return len(g.Descriptions) < 2 })
	fresh := slices.ContainsFunc(ask, func(g repeatGroup) bool { return g.fresh })
	if len(setAsides) == 0 || (len(transactions) == 0 && !fresh) {
		return result, markChecked(ctx, setting, nil)
	}

	asked := []askedTransaction{}
	for _, t := range transactions {
		asked = append(asked, askedTransaction{ID: t.ID, Description: t.Description, Amount: Dollars(-t.Amount).String(), PostedOn: *t.PostedOn, Account: accountNames[t.BankAccountID]})
	}
	options := []askedSetAside{}
	for _, s := range setAsides {
		repeat := "once"
		if s.Unit != "once" {
			repeat = fmt.Sprintf("every %d %s", s.Every, s.Unit)
		}
		options = append(options, askedSetAside{
			ID: s.ID, Name: s.Name, Budget: budgetNames[s.BudgetID], Kind: s.Kind, Amount: Dollars(s.Amount).String(),
			Repeats: repeat, Variable: s.Variable, NextDue: s.NextDue.String(), Notes: s.Notes,
		})
	}
	prompt, err := json.Marshal(map[string]any{"today": today, "bills_and_goals": options, "unmatched_purchases": asked, "matched_by_hand": ask})
	if err != nil {
		return result, err
	}

	var got answer
	usage, askErr := claude.Ask(ctx, claude.Request{Key: setting.APIKey.Value, Model: setting.Model, System: suggestSystem, Prompt: string(prompt), Schema: suggestSchema}, &got)
	if usage.Model != "" {
		if err := model.Create(ctx, &models.ClaudeUsage{
			HouseholdID: setting.HouseholdID, Model: usage.Model, InputTokens: usage.InputTokens, CacheWriteTokens: usage.CacheWriteTokens,
			CacheReadTokens: usage.CacheReadTokens, OutputTokens: usage.OutputTokens, CostMicros: usage.CostMicros,
		}); err != nil {
			return result, err
		}
	}
	if askErr != nil {
		message := "Claude couldn't look at purchases: " + askErr.Error() + ". It will try again later."
		if errors.Is(askErr, claude.ErrKey) {
			message = "Anthropic no longer accepts the saved key. Paste a new one in Settings."
		}
		return result, saveClaudeProblem(ctx, setting, message)
	}
	result.Asked = true

	byID := map[int64]models.BankTransaction{}
	for _, t := range transactions {
		byID[t.ID] = t
	}
	visible := map[int64]bool{}
	for _, s := range setAsides {
		visible[s.ID] = true
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		suggested := map[int64]bool{}
		for _, m := range got.Matches {
			t, ok := byID[m.TransactionID]
			if !ok || !visible[m.SetAsideID] || suggested[t.ID] {
				continue
			}
			suggested[t.ID] = true
			s := models.MatchSuggestion{BankTransactionID: t.ID, SetAsideID: m.SetAsideID, Amount: -t.Amount, Reason: optional(m.Reason, 255)}
			if pattern := normalize(m.Rule); len(pattern) >= 3 && strings.Contains(normalize(t.Description), pattern) {
				s.Rule = &pattern
			}
			if err := model.Create(ctx, &s); err != nil {
				return err
			}
			result.Matches++
		}
		if len(transactions) > 0 {
			if _, err := db.Table("bank_transactions").WhereIn("id", transactionIDs(transactions)).Update(ctx, db.Values{"reviewed_at": date.Now(ctx)}); err != nil {
				return err
			}
		}

		for _, r := range got.Rules {
			pattern := normalize(r.Pattern)
			if !visible[r.SetAsideID] || !ruleFits(pattern, r.SetAsideID, repeats) {
				continue
			}
			taken, err := db.Table("match_rules").WhereEq("household_id", setting.HouseholdID).WhereEq("pattern", pattern).Exists(ctx)
			if err != nil {
				return err
			}
			offered, err := db.Table("rule_suggestions").WhereEq("household_id", setting.HouseholdID).WhereEq("pattern", pattern).Exists(ctx)
			if err != nil {
				return err
			}
			if taken || offered {
				continue
			}
			seen := 0
			for _, g := range repeats {
				if g.SetAsideID == r.SetAsideID {
					seen = hits(pattern, g.Descriptions)
				}
			}
			if err := model.Create(ctx, &models.RuleSuggestion{HouseholdID: setting.HouseholdID, SetAsideID: r.SetAsideID, Pattern: pattern, Reason: optional(r.Reason, 255), Seen: seen}); err != nil {
				return err
			}
			result.Rules++
		}

		return markChecked(ctx, setting, nil)
	})
	if err != nil {
		return result, err
	}
	if result.Matches+result.Rules > 0 {
		live.HouseholdWide(ctx, setting.HouseholdID, "")
	}

	return result, nil
}

// handMatched groups what people matched by hand in the last few months by bill or goal, leaving
// out purchases a rule or a proposed rule already covers. Only groups of two or more go to Claude;
// the rest still count when checking a proposed rule. A group is fresh when it has a match newer
// than Claude's last look, so Claude is only asked about rules when there's something new.
func handMatched(ctx context.Context, user *models.User, accounts []int64, setAsides []models.SetAside, since *time.Time, today date.Date) ([]repeatGroup, error) {
	matches, err := model.Query[models.Match]().WhereNotNull("user_id").
		WhereIn("bank_transaction_id", db.Table("bank_transactions").WhereIn("bank_account_id", append(accounts, 0)).
			Where("posted_on", ">=", today.AddDays(-repeatDays)).Select("id")).
		OrderBy("id").Get(ctx)
	if err != nil || len(matches) == 0 {
		return []repeatGroup{}, err
	}
	ids := []int64{}
	for _, m := range matches {
		ids = append(ids, m.BankTransactionID)
	}
	transactions, err := model.Query[models.BankTransaction]().WhereIn("id", ids).Get(ctx)
	if err != nil {
		return nil, err
	}
	descriptions := map[int64]string{}
	for _, t := range transactions {
		descriptions[t.ID] = normalize(t.Description)
	}
	covered := []string{}
	for _, table := range []string{"match_rules", "rule_suggestions"} {
		patterns, err := db.Table(table).WhereEq("household_id", user.HouseholdID).Pluck[string](ctx, "pattern")
		if err != nil {
			return nil, err
		}
		covered = append(covered, patterns...)
	}
	visible := map[int64]bool{}
	for _, s := range setAsides {
		visible[s.ID] = true
	}

	groups := []repeatGroup{}
	for _, m := range matches {
		description := descriptions[m.BankTransactionID]
		if !visible[m.SetAsideID] || description == "" || slices.ContainsFunc(covered, func(p string) bool { return strings.Contains(description, p) }) {
			continue
		}
		i := slices.IndexFunc(groups, func(g repeatGroup) bool { return g.SetAsideID == m.SetAsideID })
		if i < 0 {
			groups = append(groups, repeatGroup{SetAsideID: m.SetAsideID, Descriptions: []string{}})
			i = len(groups) - 1
		}
		groups[i].Descriptions = append(groups[i].Descriptions, description)
		if since == nil || m.CreatedAt.After(*since) {
			groups[i].fresh = true
		}
	}

	return groups, nil
}

// ruleFits keeps a proposed rule that catches at least two hand matches to its bill or goal and
// mostly those, so it doesn't pull another bill's purchases along.
func ruleFits(pattern string, setAsideID int64, groups []repeatGroup) bool {
	if len(pattern) < 3 {
		return false
	}
	own, all := 0, 0
	for _, g := range groups {
		n := hits(pattern, g.Descriptions)
		all += n
		if g.SetAsideID == setAsideID {
			own += n
		}
	}

	return own >= 2 && float64(own) >= ruleShare*float64(all)
}

func hits(pattern string, descriptions []string) int {
	n := 0
	for _, d := range descriptions {
		if strings.Contains(d, pattern) {
			n++
		}
	}
	return n
}

func visibleSetAsides(ctx context.Context, user *models.User) ([]models.SetAside, map[int64]string, error) {
	budgets, err := VisibleBudgets(ctx, user)
	if err != nil {
		return nil, nil, err
	}
	names, ids := map[int64]string{}, []int64{0}
	for _, b := range budgets {
		names[b.ID] = b.Name
		ids = append(ids, b.ID)
	}
	setAsides, err := model.Query[models.SetAside]().WhereEq("household_id", user.HouseholdID).WhereIn("budget_id", ids).
		WhereNull("archived_at").OrderBy("budget_id").OrderBy("name").Get(ctx)

	return setAsides, names, err
}

// claudeSpent is what the household spent on Claude this calendar month, in millionths of a dollar.
func claudeSpent(ctx context.Context, householdID int64) (int64, error) {
	household, err := model.Find[models.Household](ctx, householdID)
	if err != nil {
		return 0, err
	}
	loc := (Budget{Household: household}).Location()
	today := date.TodayIn(ctx, loc)
	start := date.Date{Year: today.Year, Month: today.Month, Day: 1}.In(loc)

	return db.Table("claude_usage").WhereEq("household_id", householdID).Where("created_at", ">=", start.UTC()).Sum[int64](ctx, "cost_micros")
}

func saveClaudeProblem(ctx context.Context, setting *models.ClaudeSetting, message string) error {
	if err := markChecked(ctx, setting, &message); err != nil {
		return err
	}

	return &Problem{"claude", message}
}

func markChecked(ctx context.Context, setting *models.ClaudeSetting, problem *string) error {
	now := date.Now(ctx)
	setting.CheckedAt, setting.LastError = &now, problem
	_, err := db.Table("claude_settings").WhereEq("id", setting.ID).Update(ctx, db.Values{"checked_at": now, "last_error": problem, "updated_at": now})

	return err
}

func normalize(text string) string {
	return strings.ToLower(strings.Join(strings.Fields(text), " "))
}

func optional(text string, limit int) *string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	if len(text) > limit {
		text = text[:limit]
	}
	return &text
}

func keyHint(key string) string {
	if len(key) < 8 {
		return "saved"
	}
	return "…" + key[len(key)-4:]
}
