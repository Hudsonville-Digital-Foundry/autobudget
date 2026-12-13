package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"autobudget/live"
	"autobudget/models"
)

// todosKeptDone is how long a ticked-off to-do stays in the list, so it can be unticked.
const todosKeptDone = 14 * 24 * time.Hour

// Todos are the household's to-dos this person can see, open ones first, oldest first, then the
// ones ticked off in the last two weeks.
func Todos(ctx context.Context, user *models.User) ([]models.Todo, error) {
	visible, err := visibleBudgetIDs(ctx, user)
	if err != nil {
		return nil, err
	}
	since := date.Now(ctx).Add(-todosKeptDone)

	return model.Query[models.Todo]().WhereEq("household_id", user.HouseholdID).
		WhereGroup(func(q *model.Builder[models.Todo]) *model.Builder[models.Todo] {
			return q.WhereNull("budget_id").OrWhereGroup(func(q *model.Builder[models.Todo]) *model.Builder[models.Todo] {
				return q.WhereIn("budget_id", visible)
			})
		}).
		WhereGroup(func(q *model.Builder[models.Todo]) *model.Builder[models.Todo] {
			return q.WhereNull("done_at").OrWhere("done_at", ">=", since)
		}).
		OrderByRaw("done_at is not null").OrderBy("id").Get(ctx)
}

// FindTodo finds a to-do this person can see.
func FindTodo(ctx context.Context, user *models.User, id int64) (models.Todo, error) {
	todo, err := model.Query[models.Todo]().WhereEq("household_id", user.HouseholdID).WhereEq("id", id).First(ctx)
	if db.IsNotFound(err) {
		return todo, ErrNotFound
	}
	if err != nil {
		return todo, err
	}
	if todo.BudgetID != nil {
		if _, err := FindBudget(ctx, user, *todo.BudgetID); err != nil {
			return todo, err
		}
	}

	return todo, nil
}

// UpdateTodo ticks a to-do off, or back on.
func UpdateTodo(ctx context.Context, user *models.User, todo models.Todo, done bool) (models.Todo, error) {
	values := db.Values{"done_at": nil, "done_by_user_id": nil, "updated_at": date.Now(ctx)}
	note := ""
	if done {
		values["done_at"], values["done_by_user_id"] = date.Now(ctx), user.ID
		note = "ticked off \"" + todo.Text + "\""
	}
	if _, err := db.Table("todos").WhereEq("id", todo.ID).Update(ctx, values); err != nil {
		return todo, err
	}
	announceTodo(ctx, todo, note)

	return model.Find[models.Todo](ctx, todo.ID)
}

func addTodo(ctx context.Context, user *models.User, b models.Budget, text string) (models.Todo, error) {
	todo := models.Todo{HouseholdID: b.HouseholdID, BudgetID: &b.ID, Text: text}
	if user != nil {
		todo.CreatedByUserID = &user.ID
	}
	err := model.Create(ctx, &todo)

	return todo, err
}

func announceTodo(ctx context.Context, todo models.Todo, note string) {
	if todo.BudgetID == nil {
		live.HouseholdWide(ctx, todo.HouseholdID, note)
		return
	}
	changedBudget(ctx, *todo.BudgetID, note)
}
