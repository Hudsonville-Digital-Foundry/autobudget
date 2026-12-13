// Package presence keeps track of where on the page someone is, so whoever follows them along
// sees the same budget, the same open window and the same part of the page.
package presence

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"autobudget/live"
	"autobudget/models"
)

// Form is one tab's spot on its page.
type Form struct {
	Tab       string  `json:"tab"`
	BudgetID  int64   `json:"budget_id"`
	Window    string  `json:"window"`
	Anchor    string  `json:"anchor"`
	Offset    float64 `json:"offset"`
	Following int64   `json:"following"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Tab, rule.Required, rule.Max(64)),
		rule.Field(&f.BudgetID, rule.Min(0)),
		rule.Field(&f.Window, rule.Max(64)),
		rule.Field(&f.Anchor, rule.Max(80)),
		rule.Field(&f.Offset, rule.Min(0), rule.Max(1)),
		rule.Field(&f.Following, rule.Min(0)),
	)
}

// Update records it. Only open screens see it, so nothing is saved.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	moved := live.Move(form.Tab, user.ID, live.Spot{
		BudgetID: form.BudgetID, Window: form.Window, Anchor: form.Anchor, Offset: form.Offset, Following: form.Following,
	})

	return web.JSON(map[string]bool{"here": moved})
}
