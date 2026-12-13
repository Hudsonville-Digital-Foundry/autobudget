// Package highfives sends a high five to the others in the household who have the app open.
package highfives

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"autobudget/live"
	"autobudget/models"
)

// Form names who gets the high five, or nobody in particular for everyone who's here.
type Form struct {
	To int64 `json:"to"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.To, rule.Min(0)))
}

// Store sends it. It reaches only open screens, so nothing is saved.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	from := live.Person{UserID: user.ID, Name: live.FirstName(user.Name)}
	sent := live.Send(user.HouseholdID, live.Signal{Kind: "high_five", From: from}, form.To)

	return web.JSON(map[string]bool{"sent": sent})
}
