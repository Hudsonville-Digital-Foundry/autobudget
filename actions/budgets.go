package actions

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"autobudget/live"
	"autobudget/models"
)

// BudgetDetails are what someone enters about a budget: its name, whether it's theirs alone, and
// the paychecks that fund it.
type BudgetDetails struct {
	Name    string
	Private bool
	// Deposits are the paychecks that fund the budget. Amount is the paycheck's fixed
	// direct-deposit split into this account, or nil when the transfer is made by hand.
	Deposits []DepositDetails
}

type DepositDetails struct {
	MemberID int64
	Amount   *int64
	// Fixed is a set amount the paycheck puts toward the shared set-asides, or nil to split them
	// by take-home.
	Fixed *int64
}

// Check finds a problem the form rules can't: no paychecks, or one from another household.
func (d BudgetDetails) Check(members []models.Member) error {
	if strings.TrimSpace(d.Name) == "" {
		return &Problem{"name", "Give it a name."}
	}
	if len(d.Deposits) == 0 {
		return &Problem{"deposits", "Choose at least one paycheck that pays into it."}
	}
	seen := map[int64]bool{}
	for _, deposit := range d.Deposits {
		if seen[deposit.MemberID] || !slices.ContainsFunc(members, func(m models.Member) bool { return m.ID == deposit.MemberID }) {
			return &Problem{"deposits", "Choose paychecks from your household, each once."}
		}
		seen[deposit.MemberID] = true
		if deposit.Amount != nil && *deposit.Amount < 0 {
			return &Problem{"deposits", "A deposit split can't be negative."}
		}
		if deposit.Fixed != nil && *deposit.Fixed < 0 {
			return &Problem{"deposits", "A fixed amount can't be negative."}
		}
	}

	return nil
}

// DetailsOfBudget is a budget's details as they stand, for changing a few of them.
func DetailsOfBudget(b Budget) BudgetDetails {
	d := BudgetDetails{Name: b.Budget.Name, Private: b.Budget.Private()}
	for _, member := range b.Members {
		deposit := DepositDetails{MemberID: member.ID}
		if amount, ok := b.Deposits[member.ID]; ok {
			deposit.Amount = &amount
		}
		if fixed, ok := b.Fixed[member.ID]; ok {
			deposit.Fixed = &fixed
		}
		d.Deposits = append(d.Deposits, deposit)
	}

	return d
}

// HouseholdMembers are every active member of the household, whichever budgets they fund.
func HouseholdMembers(ctx context.Context, householdID int64) ([]models.Member, error) {
	return model.Query[models.Member]().WhereEq("household_id", householdID).WhereNull("archived_at").OrderBy("id").Get(ctx)
}

// CreateBudget adds a budget to the person's household. A private one belongs to them.
func CreateBudget(ctx context.Context, user *models.User, d BudgetDetails) (models.Budget, error) {
	members, err := HouseholdMembers(ctx, user.HouseholdID)
	if err != nil {
		return models.Budget{}, err
	}
	if err := d.Check(members); err != nil {
		return models.Budget{}, err
	}

	account := models.Budget{HouseholdID: user.HouseholdID, Name: strings.TrimSpace(d.Name)}
	if d.Private {
		account.OwnerUserID = &user.ID
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &account); err != nil {
			return err
		}

		if err := saveDeposits(ctx, account.ID, d.Deposits); err != nil {
			return err
		}
		live.Changed(ctx, account, "added the "+account.Name+" budget")

		return nil
	})

	return account, err
}

// UpdateBudget renames a budget, makes it private or shared, and sets the paychecks that fund it.
// Set-asides paid by a paycheck that no longer funds it become shared.
func UpdateBudget(ctx context.Context, user *models.User, b Budget, d BudgetDetails) (models.Budget, error) {
	members, err := HouseholdMembers(ctx, user.HouseholdID)
	if err != nil {
		return b.Budget, err
	}
	if err := d.Check(members); err != nil {
		return b.Budget, err
	}

	owner := b.Budget.OwnerUserID
	switch {
	case d.Private && owner == nil:
		shared, err := sharedBudgetCount(ctx, user.HouseholdID)
		if err != nil {
			return b.Budget, err
		}
		if shared <= 1 {
			return b.Budget, &Problem{"private", "The household needs one budget everyone can see."}
		}
		owner = &user.ID
	case !d.Private:
		owner = nil
	}

	now := date.Now(ctx)
	err = db.Transaction(ctx, func(ctx context.Context) error {
		_, err := db.Table("budgets").WhereEq("id", b.Budget.ID).Update(ctx, db.Values{"name": strings.TrimSpace(d.Name), "owner_user_id": owner, "updated_at": now})
		if err != nil {
			return err
		}

		funding := []int64{}
		for _, deposit := range d.Deposits {
			funding = append(funding, deposit.MemberID)
		}
		_, err = db.Table("set_asides").WhereEq("budget_id", b.Budget.ID).WhereNotIn("member_id", funding).
			Update(ctx, db.Values{"member_id": nil, "updated_at": now})
		if err != nil {
			return err
		}
		if _, err := db.Table("deposits").WhereEq("budget_id", b.Budget.ID).Delete(ctx); err != nil {
			return err
		}

		return saveDeposits(ctx, b.Budget.ID, d.Deposits)
	})
	if err != nil {
		return b.Budget, err
	}
	// A budget that just turned private tells everyone, so it leaves their switcher too...
	live.HouseholdWide(ctx, b.Budget.HouseholdID, "")
	changedBudget(ctx, b.Budget.ID, "updated the "+strings.TrimSpace(d.Name)+" budget")

	return model.Find[models.Budget](ctx, b.Budget.ID)
}

// ArchiveBudget takes a budget out of use and keeps its records. The household always keeps one
// budget everyone can see.
func ArchiveBudget(ctx context.Context, account models.Budget) error {
	if account.OwnerUserID == nil {
		shared, err := sharedBudgetCount(ctx, account.HouseholdID)
		if err != nil {
			return err
		}
		if shared <= 1 {
			return &Problem{"budget", "The household needs one budget everyone can see."}
		}
	}

	now := date.Now(ctx)
	_, err := db.Table("budgets").WhereEq("id", account.ID).Update(ctx, db.Values{"archived_at": now, "updated_at": now})
	if err == nil {
		live.Changed(ctx, account, "put away the "+account.Name+" budget")
	}

	return err
}

// UpdateCushion sets a budget's cushion in cents, or nil for one month of bills.
func UpdateCushion(ctx context.Context, account models.Budget, cushion *int64) error {
	if cushion != nil && *cushion < 0 {
		return &Problem{"cushion", "The cushion can't be negative."}
	}

	_, err := db.Table("budgets").WhereEq("id", account.ID).Update(ctx, db.Values{"cushion": cushion, "updated_at": date.Now(ctx)})
	if err == nil {
		live.Changed(ctx, account, "changed the cushion")
	}

	return err
}

func saveDeposits(ctx context.Context, budgetID int64, deposits []DepositDetails) error {
	now := date.Now(ctx)
	for _, deposit := range deposits {
		amount := deposit.Amount
		if amount != nil && *amount == 0 {
			amount = nil
		}
		fixed := deposit.Fixed
		if fixed != nil && *fixed == 0 {
			fixed = nil
		}
		row := db.Values{"budget_id": budgetID, "member_id": deposit.MemberID, "amount": amount, "fixed": fixed, "created_at": now, "updated_at": now}
		if err := db.Table("deposits").Insert(ctx, row); err != nil {
			return err
		}
	}

	return nil
}

func sharedBudgetCount(ctx context.Context, householdID int64) (int, error) {
	return db.Table("budgets").WhereEq("household_id", householdID).WhereNull("archived_at").WhereNull("owner_user_id").Count(ctx)
}
