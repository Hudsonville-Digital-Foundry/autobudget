// Package claudesettings saves the household's own Claude API key, which lets Claude suggest what
// unmatched bank transactions paid for.
package claudesettings

import (
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/claude"
	"autobudget/handlers/problems"
	"autobudget/models"
)

// Form is the key (empty keeps the saved one), the model, and the monthly limit in dollars.
type Form struct {
	Key          string          `json:"key"`
	Model        string          `json:"model"`
	MonthlyLimit numeric.Decimal `json:"monthly_limit"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Key, rule.Max(400)),
		rule.Field(&f.Model, rule.Required, rule.In(claude.Models...)),
		rule.Field(&f.MonthlyLimit, rule.DecimalBetween(0, 2), rule.Min(1), rule.Max(1000)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	in := actions.ClaudeInput{Key: form.Key, Model: form.Model, MonthlyLimit: actions.Cents(form.MonthlyLimit)}
	if err := actions.SaveClaude(r, models.CurrentUser(r), in); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Saved. Claude looks at new purchases after each bank sync.")
}

func Destroy(r *web.Request) *web.Response {
	if err := actions.ForgetClaude(r, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "Removed the key. Revoke it in the Claude Console too if you won't use it again.")
}
