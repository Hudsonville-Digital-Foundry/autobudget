package setasides

import (
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/handlers/currentbudget"
	"autobudget/handlers/problems"
	"autobudget/live"
	"autobudget/models"
)

// Form is a bill or goal as someone types it, with the amount in dollars.
type Form struct {
	Name     string          `json:"name"`
	Kind     string          `json:"kind"`
	Amount   numeric.Decimal `json:"amount"`
	Every    int             `json:"every"`
	Unit     string          `json:"unit"`
	NextDue  date.Date       `json:"next_due"`
	Variable bool            `json:"variable"`
	MemberID *int64          `json:"member_id"`
	CardID   *int64          `json:"card_id"`
	// EndsOn or PaymentsLeft ends a payment plan or loan; FinalAmount is its last payment when that
	// differs.
	EndsOn       *date.Date       `json:"ends_on"`
	PaymentsLeft *int             `json:"payments_left"`
	FinalAmount  *numeric.Decimal `json:"final_amount"`
	Notes        *string          `json:"notes"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Kind, rule.Required, rule.In(actions.Kinds...)),
		rule.Field(&f.Amount, rule.Required, rule.DecimalBetween(0, 2), rule.Min(0), rule.Max(10_000_000)),
		rule.Field(&f.Every, rule.Min(0), rule.Max(520)),
		rule.Field(&f.Unit, rule.Required, rule.In(actions.Units...)),
		rule.Field(&f.NextDue, rule.Required),
		rule.Field(&f.PaymentsLeft, rule.Between(1, 520)),
		rule.Field(&f.FinalAmount, rule.DecimalBetween(0, 2), rule.Min(0), rule.Max(10_000_000)),
		rule.Field(&f.Notes, rule.Max(5000)),
	)
}

func (f Form) Details() actions.SetAsideDetails {
	d := actions.SetAsideDetails{
		Name: f.Name, Kind: f.Kind, Amount: actions.Cents(f.Amount), Every: f.Every, Unit: f.Unit, NextDue: f.NextDue,
		Variable: f.Variable, MemberID: f.MemberID, CardID: f.CardID, EndsOn: f.EndsOn, Notes: f.Notes,
	}
	if f.PaymentsLeft != nil {
		d.EndAfter(*f.PaymentsLeft)
	}
	if f.FinalAmount != nil {
		final := actions.Cents(*f.FinalAmount)
		d.FinalAmount = &final
	}

	return d
}

func Index(r *web.Request) *web.Response {
	b, plan, err := currentbudget.Load(r)
	if err != nil {
		return web.Fail(err)
	}

	spending, err := actions.Spending(r, b)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("SetAsides/Index", live.Page(models.CurrentUser(r), inertia.Props{
		"spending":    spending,
		"set_asides":  b.SetAsides,
		"states":      plan.SetAsides,
		"members":     b.Members,
		"cards":       b.Cards,
		"card_states": plan.Cards,
		"steady":      plan.SteadyTotal,
		"today":       b.Today(r),
	}))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	account, err := currentbudget.Of(r)
	if err != nil {
		return web.Fail(err)
	}
	b, err := actions.LoadBudget(r, account)
	if err != nil {
		return web.Fail(err)
	}
	if _, err := actions.CreateSetAside(r, b, form.Details()); err != nil {
		return problems.Response(err)
	}

	return web.Redirect("/set-asides").With("status", "Added "+form.Name+".")
}

func Update(r *web.Request) *web.Response {
	setAside, b, response := find(r)
	if response != nil {
		return response
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := actions.UpdateSetAside(r, b, setAside, form.Details()); err != nil {
		return problems.Response(err)
	}

	return web.Redirect("/set-asides").With("status", "Saved "+form.Name+".")
}

// Destroy archives the set-aside, so it leaves the plan but stays on record.
func Destroy(r *web.Request) *web.Response {
	setAside, _, response := find(r)
	if response != nil {
		return response
	}

	if err := actions.ArchiveSetAside(r, setAside); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/set-asides").With("status", "Removed "+setAside.Name+".")
}

func find(r *web.Request) (models.SetAside, actions.Budget, *web.Response) {
	id, err := r.PathInt("setAside")
	if err != nil {
		return models.SetAside{}, actions.Budget{}, web.Abort(http.StatusNotFound)
	}

	setAside, b, err := actions.FindSetAside(r, models.CurrentUser(r), id)
	if err != nil || setAside.ArchivedAt != nil {
		return setAside, b, web.Abort(http.StatusNotFound)
	}

	return setAside, b, nil
}
