package actions

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"autobudget/budget"
	"autobudget/live"
	"autobudget/models"
)

// Moved is what moving something to another budget did beyond the move itself: notes worth telling
// the person, and the to-dos it left for what has to change at the bank.
type Moved struct {
	Notes []string      `json:"notes"`
	Todos []models.Todo `json:"todos"`
}

func (m *Moved) note(text string) { m.Notes = append(m.Notes, text) }

// MoveSetAside moves a bill or goal to another budget with everything about it kept: its card, the
// loan it pays, and the paycheck that pays it alone when that paycheck pays into the new budget
// too. A card the new budget doesn't use yet is shared with it, since the bill is still charged
// there. A bill paid from the account directly leaves a to-do to pay it from the new budget's
// account, and a goal one to transfer what's saved for it.
func MoveSetAside(ctx context.Context, user *models.User, s models.SetAside, to models.Budget) (models.SetAside, Moved, error) {
	moved := Moved{Notes: []string{}, Todos: []models.Todo{}}
	if s.BudgetID == to.ID {
		return s, moved, &Problem{"budget_id", s.Name + " is already in " + to.Name + "."}
	}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		return moveSetAside(ctx, user, s, to, &moved, true)
	})
	if err != nil {
		return s, moved, err
	}
	announceMove(ctx, s.BudgetID, to, "moved "+s.Name+" to "+to.Name)
	s, err = model.Find[models.SetAside](ctx, s.ID)

	return s, moved, err
}

func moveSetAside(ctx context.Context, user *models.User, s models.SetAside, to models.Budget, moved *Moved, todo bool) error {
	target, err := LoadBudget(ctx, to)
	if err != nil {
		return err
	}

	values := db.Values{"budget_id": to.ID, "updated_at": date.Now(ctx)}
	if s.MemberID != nil && !slices.ContainsFunc(target.Members, func(m models.Member) bool { return m.ID == *s.MemberID }) {
		values["member_id"] = nil
		if member, err := model.Find[models.Member](ctx, *s.MemberID); err == nil {
			moved.note(member.Name + "'s paycheck doesn't pay into " + to.Name + ", so " + s.Name + " is shared there.")
		}
	}
	if s.CardID != nil && !slices.ContainsFunc(target.Cards, func(c models.Card) bool { return c.ID == *s.CardID }) {
		card, err := model.Find[models.Card](ctx, *s.CardID)
		if err != nil {
			return err
		}
		now := date.Now(ctx)
		if err := db.Table("budget_cards").Insert(ctx, db.Values{"budget_id": to.ID, "card_id": card.ID, "created_at": now, "updated_at": now}); err != nil {
			return err
		}
		moved.note("The " + card.Name + " card is shared with " + to.Name + " now, so " + s.Name + " stays on it.")
	}
	if _, err := db.Table("set_asides").WhereEq("id", s.ID).Update(ctx, values); err != nil {
		return err
	}
	if _, err := db.Table("loans").WhereEq("set_aside_id", s.ID).Update(ctx, db.Values{"budget_id": to.ID, "updated_at": date.Now(ctx)}); err != nil {
		return err
	}

	if !todo || s.ArchivedAt != nil || s.CardID != nil {
		return nil
	}
	account, err := accountNameOf(ctx, to)
	if err != nil {
		return err
	}
	text := "Switch " + s.Name + " to pay from " + account
	if s.Kind == models.Goal {
		text = "Transfer what's saved for " + s.Name + " to " + account
	}
	t, err := addTodo(ctx, user, to, text)
	if err != nil {
		return err
	}
	moved.Todos = append(moved.Todos, t)

	return nil
}

// MoveCard moves a card to another budget, whose account pays its autopay from then on. With
// bills, the bills the old budget charges to it move too; without, the old budget keeps them, and
// the card is shared with it so they stay on the card. Either way it leaves a to-do to pay the
// autopay from the new account.
func MoveCard(ctx context.Context, user *models.User, c models.Card, to models.Budget, bills bool) (models.Card, Moved, error) {
	moved := Moved{Notes: []string{}, Todos: []models.Todo{}}
	if c.BudgetID == to.ID {
		return c, moved, &Problem{"budget_id", "The " + c.Name + " card is already in " + to.Name + "."}
	}
	if c.DebtPlanID != nil {
		return c, moved, &Problem{"budget_id", "This card is closed in a debt management plan. Move the plan and the card goes with it."}
	}

	from := c.BudgetID
	err := db.Transaction(ctx, func(ctx context.Context) error {
		now := date.Now(ctx)
		if _, err := db.Table("budget_cards").WhereEq("card_id", c.ID).WhereEq("budget_id", to.ID).Delete(ctx); err != nil {
			return err
		}
		if _, err := db.Table("cards").WhereEq("id", c.ID).Update(ctx, db.Values{"budget_id": to.ID, "updated_at": now}); err != nil {
			return err
		}

		charged, err := model.Query[models.SetAside]().WhereEq("budget_id", from).WhereEq("card_id", c.ID).WhereNull("archived_at").OrderBy("id").Get(ctx)
		if err != nil {
			return err
		}
		switch {
		case bills:
			for _, s := range charged {
				if err := moveSetAside(ctx, user, s, to, &moved, false); err != nil {
					return err
				}
			}
			if len(charged) > 0 {
				moved.note(countOf(len(charged), "bill") + " on it moved too.")
			}
		case len(charged) > 0:
			if err := db.Table("budget_cards").Insert(ctx, db.Values{"budget_id": from, "card_id": c.ID, "created_at": now, "updated_at": now}); err != nil {
				return err
			}
			moved.note("The bills on it stay where they are, and the card is shared with their budget.")
		}

		account, err := accountNameOf(ctx, to)
		if err != nil {
			return err
		}
		t, err := addTodo(ctx, user, to, "Switch the "+c.Name+" autopay to pay from "+account)
		if err != nil {
			return err
		}
		moved.Todos = append(moved.Todos, t)

		return nil
	})
	if err != nil {
		return c, moved, err
	}
	announceMove(ctx, from, to, "moved the "+c.Name+" card to "+to.Name)
	c, err = FindCardByID(ctx, c.ID)

	return c, moved, err
}

// MoveLoan moves a loan to another budget, with the bill that pays it, and for a debt management
// plan the closed cards in it.
func MoveLoan(ctx context.Context, user *models.User, l models.Loan, to models.Budget) (models.Loan, Moved, error) {
	moved := Moved{Notes: []string{}, Todos: []models.Todo{}}
	if l.BudgetID == to.ID {
		return l, moved, &Problem{"budget_id", l.Name + " is already in " + to.Name + "."}
	}

	from := l.BudgetID
	err := db.Transaction(ctx, func(ctx context.Context) error {
		now := date.Now(ctx)
		if l.SetAsideID != nil {
			bill, err := model.Find[models.SetAside](ctx, *l.SetAsideID)
			if err != nil {
				return err
			}
			if bill.BudgetID != to.ID {
				if err := moveSetAside(ctx, user, bill, to, &moved, true); err != nil {
					return err
				}
			}
		}
		if l.Kind == budget.DebtPlan {
			if _, err := db.Table("cards").WhereEq("debt_plan_id", l.ID).Update(ctx, db.Values{"budget_id": to.ID, "updated_at": now}); err != nil {
				return err
			}
		}
		_, err := db.Table("loans").WhereEq("id", l.ID).Update(ctx, db.Values{"budget_id": to.ID, "updated_at": now})

		return err
	})
	if err != nil {
		return l, moved, err
	}
	announceMove(ctx, from, to, "moved "+l.Name+" to "+to.Name)
	l, err = model.Find[models.Loan](ctx, l.ID)

	return l, moved, err
}

// accountNameOf names the bank account a budget's money is in: the ones it follows through bank
// sync, or the budget's own name.
func accountNameOf(ctx context.Context, b models.Budget) (string, error) {
	accounts, err := model.Query[models.BankAccount]().
		WhereIn("id", db.Table("budget_bank_accounts").WhereEq("budget_id", b.ID).Select("bank_account_id")).OrderBy("id").Get(ctx)
	if err != nil {
		return "", err
	}
	names := []string{}
	for _, a := range accounts {
		names = append(names, strings.TrimSpace(a.Bank+" "+a.Name))
	}
	switch len(names) {
	case 0:
		return "the " + b.Name + " account", nil
	case 1:
		return names[0], nil
	default:
		return strings.Join(names[:len(names)-1], ", ") + " or " + names[len(names)-1], nil
	}
}

func announceMove(ctx context.Context, from int64, to models.Budget, note string) {
	source, err := model.Find[models.Budget](ctx, from)
	if err == nil && source.OwnerUserID == nil && to.OwnerUserID == nil {
		live.HouseholdWide(ctx, to.HouseholdID, note)
		return
	}
	// A private budget on either side stays quiet to everyone but its owner.
	changedBudget(ctx, from, "")
	live.Changed(ctx, to, "")
}

func countOf(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}

	return strconv.Itoa(n) + " " + noun + "s"
}
