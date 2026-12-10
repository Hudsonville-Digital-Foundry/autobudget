package actions

import (
	"context"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"autobudget/budget"
	"autobudget/models"
)

// CardDetails are a credit card's name and the days its statement closes and is paid.
type CardDetails struct {
	Name     string
	CloseDay int
	DueDay   int
}

func (d CardDetails) Check() error {
	if strings.TrimSpace(d.Name) == "" {
		return &Problem{"name", "Give it a name."}
	}
	if d.CloseDay < 1 || d.CloseDay > budget.LastDay {
		return &Problem{"close_day", "Pick a day between 1 and 31."}
	}
	if d.DueDay < 1 || d.DueDay > budget.LastDay {
		return &Problem{"due_day", "Pick a day between 1 and 31."}
	}

	return nil
}

func (d CardDetails) values() db.Values {
	return db.Values{"name": strings.TrimSpace(d.Name), "close_day": d.CloseDay, "due_day": d.DueDay}
}

func CardDetailsOf(c models.Card) CardDetails {
	return CardDetails{Name: c.Name, CloseDay: c.CloseDay, DueDay: c.DueDay}
}

// CreateCard adds a credit card the budget's account pays off.
func CreateCard(ctx context.Context, b Budget, d CardDetails) (models.Card, error) {
	if err := d.Check(); err != nil {
		return models.Card{}, err
	}

	values := d.values()
	values["budget_id"] = b.Budget.ID
	now := date.Now(ctx)
	values["created_at"], values["updated_at"] = now, now
	id, err := db.Table("cards").InsertGetID(ctx, values)
	if err != nil {
		return models.Card{}, err
	}

	return model.Find[models.Card](ctx, id)
}

func UpdateCard(ctx context.Context, c models.Card, d CardDetails) (models.Card, error) {
	if err := d.Check(); err != nil {
		return c, err
	}

	values := d.values()
	values["updated_at"] = date.Now(ctx)
	if _, err := db.Table("cards").WhereEq("id", c.ID).Update(ctx, values); err != nil {
		return c, err
	}

	return model.Find[models.Card](ctx, c.ID)
}

// ArchiveCard stops using a card. What was charged to it is paid from the account directly.
func ArchiveCard(ctx context.Context, c models.Card) error {
	now := date.Now(ctx)
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table("set_asides").WhereEq("card_id", c.ID).Update(ctx, db.Values{"card_id": nil, "updated_at": now}); err != nil {
			return err
		}
		_, err := db.Table("cards").WhereEq("id", c.ID).Update(ctx, db.Values{"archived_at": now, "updated_at": now})

		return err
	})
}

// FindCard finds an active card in a budget this person can see, with that budget.
func FindCard(ctx context.Context, user *models.User, id int64) (models.Card, Budget, error) {
	card, err := model.Query[models.Card]().WhereEq("id", id).WhereNull("archived_at").First(ctx)
	if db.IsNotFound(err) {
		return card, Budget{}, ErrNotFound
	}
	if err != nil {
		return card, Budget{}, err
	}

	account, err := FindBudget(ctx, user, card.BudgetID)
	if err != nil {
		return card, Budget{}, err
	}
	b, err := LoadBudget(ctx, account)

	return card, b, err
}
