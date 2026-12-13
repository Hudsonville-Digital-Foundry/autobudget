package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"autobudget/models"
)

// SuggestionView is Claude's suggestion for one unmatched purchase, as a person sees it.
type SuggestionView struct {
	TransactionID int64      `json:"transaction_id"`
	Description   string     `json:"description"`
	Amount        int64      `json:"amount"`
	PostedOn      *date.Date `json:"posted_on"`
	Account       string     `json:"account"`
	SetAsideID    int64      `json:"set_aside_id"`
	SetAside      string     `json:"set_aside"`
	Budget        string     `json:"budget"`
	Reason        *string    `json:"reason"`
	// Rule is the text Claude thinks later purchases will repeat, offered as a rule on accepting.
	Rule *string `json:"rule"`
}

// RuleSuggestionView is a rule Claude proposes for a purchase people keep matching by hand.
type RuleSuggestionView struct {
	ID         int64   `json:"id"`
	Pattern    string  `json:"pattern"`
	SetAsideID int64   `json:"set_aside_id"`
	SetAside   string  `json:"set_aside"`
	Budget     string  `json:"budget"`
	Reason     *string `json:"reason"`
	Seen       int     `json:"seen"`
}

// MatchSuggestions are Claude's open suggestions for purchases this person can see, matched to
// bills and goals they can see, newest first.
func MatchSuggestions(ctx context.Context, user *models.User) ([]SuggestionView, error) {
	accounts, names, err := visibleAccounts(ctx, user)
	if err != nil {
		return nil, err
	}
	transactions, err := model.Query[models.BankTransaction]().WhereIn("bank_account_id", append(accounts, 0)).
		WhereIn("id", db.Table("match_suggestions").Select("bank_transaction_id")).
		WhereNotIn("id", db.Table("transaction_matches").Select("bank_transaction_id")).
		OrderByDesc("posted_on").OrderByDesc("id").Get(ctx)
	if err != nil || len(transactions) == 0 {
		return []SuggestionView{}, err
	}
	suggestions, err := model.Query[models.MatchSuggestion]().WhereIn("bank_transaction_id", transactionIDs(transactions)).Get(ctx)
	if err != nil {
		return nil, err
	}
	setAsides, budgets, err := visibleSetAsides(ctx, user)
	if err != nil {
		return nil, err
	}
	byID := map[int64]models.SetAside{}
	for _, s := range setAsides {
		byID[s.ID] = s
	}

	views := []SuggestionView{}
	for _, t := range transactions {
		for _, s := range suggestions {
			setAside, ok := byID[s.SetAsideID]
			if s.BankTransactionID != t.ID || !ok {
				continue
			}
			views = append(views, SuggestionView{
				TransactionID: t.ID, Description: t.Description, Amount: t.Amount, PostedOn: t.PostedOn, Account: names[t.BankAccountID],
				SetAsideID: s.SetAsideID, SetAside: setAside.Name, Budget: budgets[setAside.BudgetID], Reason: s.Reason, Rule: s.Rule,
			})
		}
	}

	return views, nil
}

// FindSuggestion is Claude's open suggestion for a transaction this person can see.
func FindSuggestion(ctx context.Context, user *models.User, transactionID int64) (SuggestionView, error) {
	views, err := MatchSuggestions(ctx, user)
	if err != nil {
		return SuggestionView{}, err
	}
	for _, v := range views {
		if v.TransactionID == transactionID {
			return v, nil
		}
	}

	return SuggestionView{}, ErrNotFound
}

// AcceptSuggestion matches the purchase the way Claude suggested, and with remember also saves the
// rule Claude offered so later ones match without asking Claude.
func AcceptSuggestion(ctx context.Context, user *models.User, s SuggestionView, remember bool) error {
	t, err := FindBankTransaction(ctx, user, s.TransactionID)
	if err != nil {
		return err
	}
	rule := ""
	if remember && s.Rule != nil {
		rule = *s.Rule
	}
	_, err = MatchTransaction(ctx, user, t, []Split{{SetAsideID: s.SetAsideID, Amount: abs(t.Amount)}}, rule)

	return err
}

// DismissSuggestion leaves the purchase unmatched. Claude doesn't ask about it again.
func DismissSuggestion(ctx context.Context, s SuggestionView) error {
	_, err := db.Table("match_suggestions").WhereEq("bank_transaction_id", s.TransactionID).Delete(ctx)

	return err
}

// RuleSuggestions are the rules Claude proposes for bills and goals this person can see.
func RuleSuggestions(ctx context.Context, user *models.User) ([]RuleSuggestionView, error) {
	suggestions, err := model.Query[models.RuleSuggestion]().WhereEq("household_id", user.HouseholdID).WhereNull("dismissed_at").OrderBy("pattern").Get(ctx)
	if err != nil || len(suggestions) == 0 {
		return []RuleSuggestionView{}, err
	}
	setAsides, budgets, err := visibleSetAsides(ctx, user)
	if err != nil {
		return nil, err
	}

	views := []RuleSuggestionView{}
	for _, s := range suggestions {
		for _, setAside := range setAsides {
			if setAside.ID == s.SetAsideID {
				views = append(views, RuleSuggestionView{
					ID: s.ID, Pattern: s.Pattern, SetAsideID: s.SetAsideID, SetAside: setAside.Name, Budget: budgets[setAside.BudgetID], Reason: s.Reason, Seen: s.Seen,
				})
			}
		}
	}

	return views, nil
}

// FindRuleSuggestion is an open rule suggestion this person can see.
func FindRuleSuggestion(ctx context.Context, user *models.User, id int64) (RuleSuggestionView, error) {
	views, err := RuleSuggestions(ctx, user)
	if err != nil {
		return RuleSuggestionView{}, err
	}
	for _, v := range views {
		if v.ID == id {
			return v, nil
		}
	}

	return RuleSuggestionView{}, ErrNotFound
}

// AcceptRuleSuggestion saves the rule, which also matches the unmatched purchases of the last 60
// days it fits.
func AcceptRuleSuggestion(ctx context.Context, user *models.User, s RuleSuggestionView) (models.MatchRule, error) {
	setAside, _, err := FindSetAside(ctx, user, s.SetAsideID)
	if err != nil {
		return models.MatchRule{}, err
	}
	rule, err := SaveMatchRule(ctx, user, s.Pattern, setAside)
	if err != nil {
		return rule, err
	}
	_, err = db.Table("rule_suggestions").WhereEq("id", s.ID).Delete(ctx)
	announceSetAsides(ctx, []int64{setAside.ID}, "")

	return rule, err
}

// DismissRuleSuggestion keeps the suggestion out of sight, so Claude doesn't propose it again.
func DismissRuleSuggestion(ctx context.Context, s RuleSuggestionView) error {
	_, err := db.Table("rule_suggestions").WhereEq("id", s.ID).Update(ctx, db.Values{"dismissed_at": date.Now(ctx)})

	return err
}
