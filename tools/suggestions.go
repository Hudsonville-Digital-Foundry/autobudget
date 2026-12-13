package tools

import (
	"context"

	"autobudget/actions"
)

func suggestionTools() []Tool {
	transaction := map[string]any{"type": "integer", "description": "The transaction, by transaction_id from spending_list_suggestions."}
	suggestion := map[string]any{"type": "integer", "description": "The rule suggestion, by id from spending_list_suggestions."}

	return []Tool{
		{
			Name: "spending_list_suggestions", Title: "List Claude's suggested matches",
			Description: "When the household added its own Claude API key, Claude looks at purchases no rule matched after each bank sync and suggests the " +
				"bill or goal each paid for, waiting for a person to accept or dismiss it. It also proposes rules for purchases people keep matching " +
				"by hand, so later ones match without asking Claude. Lists the open match suggestions (with the rule each would save on accepting), " +
				"the open rule suggestions, and whether Claude is set up, when it last looked, and any problem. Amounts are dollars.",
			Schema: object(map[string]any{}), Effect: Read, Household: true, Run: listSuggestionsTool,
		},
		{
			Name: "spending_suggest_matches", Title: "Ask Claude for matches now",
			Description: "Ask Claude right away about unmatched purchases from the last 30 days that it hasn't seen, instead of waiting for the next bank " +
				"sync. Uses the household's own Claude API key and counts toward its monthly limit. Returns how many suggestions it made; list " +
				"them with spending_list_suggestions.",
			Schema: object(map[string]any{}), Effect: Write, Household: true, Run: suggestNowTool,
		},
		{
			Name: "spending_accept_suggestion", Title: "Accept a suggested match",
			Description: "Match a purchase the way Claude suggested. Set remember to also save the rule Claude offered with it, so purchases like it " +
				"match on their own. Confirm with the person first.",
			Schema: object(map[string]any{
				"transaction_id": transaction,
				"remember":       map[string]any{"type": "boolean", "description": "Also save the suggestion's rule."},
			}, "transaction_id"), Effect: Write, Household: true, Run: acceptSuggestionTool,
		},
		{
			Name: "spending_dismiss_suggestion", Title: "Dismiss a suggested match",
			Description: "Leave a purchase unmatched and drop Claude's suggestion. Claude doesn't ask about it again.",
			Schema:      object(map[string]any{"transaction_id": transaction}, "transaction_id"), Effect: Write, Household: true, Run: dismissSuggestionTool,
		},
		{
			Name: "spending_accept_rule_suggestion", Title: "Accept a suggested rule",
			Description: "Save a rule Claude proposed, which also matches the unmatched purchases from the last 60 days it fits. Confirm with the person first.",
			Schema:      object(map[string]any{"suggestion_id": suggestion}, "suggestion_id"), Effect: Write, Household: true, Run: acceptRuleSuggestionTool,
		},
		{
			Name: "spending_dismiss_rule_suggestion", Title: "Dismiss a suggested rule",
			Description: "Drop a rule Claude proposed. Claude won't propose it again.",
			Schema:      object(map[string]any{"suggestion_id": suggestion}, "suggestion_id"), Effect: Write, Household: true, Run: dismissRuleSuggestionTool,
		},
	}
}

func listSuggestionsTool(ctx context.Context, call Call) (any, error) {
	matches, err := actions.MatchSuggestions(ctx, call.User)
	if err != nil {
		return nil, err
	}
	rules, err := actions.RuleSuggestions(ctx, call.User)
	if err != nil {
		return nil, err
	}
	setting, err := actions.Claude(ctx, call.User.HouseholdID)
	if err != nil {
		return nil, err
	}

	matchRows := []map[string]any{}
	for _, s := range matches {
		matchRows = append(matchRows, map[string]any{
			"transaction_id": s.TransactionID, "description": s.Description, "amount": dollars(s.Amount), "posted_on": s.PostedOn,
			"account": s.Account, "set_aside_id": s.SetAsideID, "set_aside": s.SetAside, "budget": s.Budget, "reason": s.Reason, "rule": s.Rule,
		})
	}
	ruleRows := []map[string]any{}
	for _, s := range rules {
		ruleRows = append(ruleRows, map[string]any{
			"id": s.ID, "pattern": s.Pattern, "set_aside_id": s.SetAsideID, "set_aside": s.SetAside, "budget": s.Budget,
			"reason": s.Reason, "matched_by_hand": s.Seen,
		})
	}
	var claude any = map[string]any{"set_up": false}
	if setting != nil {
		claude = map[string]any{
			"set_up": true, "model": setting.Model, "monthly_limit": dollars(setting.MonthlyLimit), "spent_this_month": dollars(setting.SpentCents),
			"last_looked": setting.CheckedAt, "problem": setting.LastError,
		}
	}

	return map[string]any{"matches": matchRows, "rules": ruleRows, "claude": claude}, nil
}

func suggestNowTool(ctx context.Context, call Call) (any, error) {
	return actions.SuggestNow(ctx, call.User)
}

func acceptSuggestionTool(ctx context.Context, call Call) (any, error) {
	in, err := Input[struct {
		TransactionID int64 `json:"transaction_id"`
		Remember      bool  `json:"remember"`
	}](call)
	if err != nil {
		return nil, err
	}
	s, err := actions.FindSuggestion(ctx, call.User, in.TransactionID)
	if err != nil {
		return nil, err
	}
	if err := actions.AcceptSuggestion(ctx, call.User, s, in.Remember); err != nil {
		return nil, err
	}
	rule := any(nil)
	if in.Remember && s.Rule != nil {
		rule = *s.Rule
	}

	return map[string]any{"transaction_id": s.TransactionID, "set_aside": s.SetAside, "rule_saved": rule}, nil
}

func dismissSuggestionTool(ctx context.Context, call Call) (any, error) {
	in, err := Input[struct {
		TransactionID int64 `json:"transaction_id"`
	}](call)
	if err != nil {
		return nil, err
	}
	s, err := actions.FindSuggestion(ctx, call.User, in.TransactionID)
	if err != nil {
		return nil, err
	}

	return map[string]any{"dismissed": s.TransactionID}, actions.DismissSuggestion(ctx, s)
}

func acceptRuleSuggestionTool(ctx context.Context, call Call) (any, error) {
	in, err := Input[struct {
		SuggestionID int64 `json:"suggestion_id"`
	}](call)
	if err != nil {
		return nil, err
	}
	s, err := actions.FindRuleSuggestion(ctx, call.User, in.SuggestionID)
	if err != nil {
		return nil, err
	}
	rule, err := actions.AcceptRuleSuggestion(ctx, call.User, s)
	if err != nil {
		return nil, err
	}

	return map[string]any{"rule_id": rule.ID, "pattern": rule.Pattern, "set_aside": s.SetAside}, nil
}

func dismissRuleSuggestionTool(ctx context.Context, call Call) (any, error) {
	in, err := Input[struct {
		SuggestionID int64 `json:"suggestion_id"`
	}](call)
	if err != nil {
		return nil, err
	}
	s, err := actions.FindRuleSuggestion(ctx, call.User, in.SuggestionID)
	if err != nil {
		return nil, err
	}

	return map[string]any{"dismissed": s.ID}, actions.DismissRuleSuggestion(ctx, s)
}
