package tools

import (
	"context"
	"encoding/json/jsontext"

	"autobudget/actions"
	"autobudget/models"
)

func moveTools() []Tool {
	to := map[string]any{"type": []string{"integer", "string"}, "description": "The budget to move it to, by ID or name from budgets_list."}
	todo := map[string]any{"type": "integer", "description": "The to-do, from todos_list."}
	moved := " Returns notes on what else changed and any to-do it left for the bank side, such as switching which account pays it; tell the person about those."

	return []Tool{
		{
			Name: "setasides_move", Title: "Move a bill or goal to another budget",
			Description: "Move a bill or goal to another budget, keeping everything about it, instead of removing it and adding it again. " +
				"The loan it pays moves too. A paycheck that doesn't pay into the new budget stops paying it alone, and a card the new budget doesn't use is shared with it." + moved,
			Schema: object(map[string]any{"set_aside_id": map[string]any{"type": "integer", "description": "The bill or goal, from setasides_list."}, "to_budget": to},
				"set_aside_id", "to_budget"), Effect: Write, Household: true, Run: moveSetAsideTool,
		},
		{
			Name: "cards_move", Title: "Move a credit card to another budget",
			Description: "Move a card to another budget, whose account pays its autopay from then on, keeping its details. " +
				"With bills true (the default) the bills its old budget charges to it move too; with false they stay, and the card is shared with their budget so they stay on it. " +
				"To use one card for bills in several budgets without moving it, use cards_update with shared_with." + moved,
			Schema: object(map[string]any{
				"card_id":   map[string]any{"type": "integer", "description": "The card, from cards_list."},
				"to_budget": to,
				"bills":     map[string]any{"type": "boolean", "description": "Move the bills charged to it along with it. Defaults to true."},
			}, "card_id", "to_budget"), Effect: Write, Household: true, Run: moveCardTool,
		},
		{
			Name: "loans_move", Title: "Move a loan to another budget",
			Description: "Move a loan to another budget with the bill that pays it, and for a debt management plan the closed cards in it." + moved,
			Schema: object(map[string]any{"loan_id": map[string]any{"type": "integer", "description": "The loan, from loans_list."}, "to_budget": to},
				"loan_id", "to_budget"), Effect: Write, Household: true, Run: moveLoanTool,
		},
		{
			Name: "todos_list", Title: "List to-dos",
			Description: "The household's to-dos: things to do at the bank after moving something between budgets, such as switching which account pays a bill. " +
				"Open ones first, then ones ticked off in the last two weeks.",
			Schema: object(map[string]any{}), Effect: Read, Household: true, Run: listTodosTool,
		},
		{
			Name: "todos_update", Title: "Tick off a to-do",
			Description: "Mark a to-do done once the person says they've done it, or not done again with done false.",
			Schema: object(map[string]any{"todo_id": todo, "done": map[string]any{"type": "boolean", "description": "True when it's done."}},
				"todo_id", "done"), Effect: Write, Household: true, Run: updateTodoTool,
		},
	}
}

type moveInput struct {
	ToBudget jsontext.Value `json:"to_budget"`
}

func (in moveInput) budget(ctx context.Context, call Call) (models.Budget, error) {
	if len(in.ToBudget) == 0 || string(in.ToBudget) == "null" {
		return models.Budget{}, InvalidInput("to_budget is required")
	}

	return findBudget(ctx, call.User, in.ToBudget, "to_budget")
}

func movedRow(kind string, id int64, name string, to models.Budget, moved actions.Moved) map[string]any {
	todos := []map[string]any{}
	for _, t := range moved.Todos {
		todos = append(todos, todoRow(t))
	}

	return map[string]any{kind: map[string]any{"id": id, "name": name}, "budget": to.Name, "notes": moved.Notes, "todos": todos}
}

func moveSetAsideTool(ctx context.Context, call Call) (any, error) {
	in, err := Input[struct {
		moveInput  `json:",inline"`
		SetAsideID int64 `json:"set_aside_id"`
	}](call)
	if err != nil {
		return nil, err
	}
	to, err := in.budget(ctx, call)
	if err != nil {
		return nil, err
	}
	setAside, _, err := activeSetAside(ctx, call.User, in.SetAsideID)
	if err != nil {
		return nil, err
	}
	setAside, moved, err := actions.MoveSetAside(ctx, call.User, setAside, to)
	if err != nil {
		return nil, err
	}

	return movedRow("set_aside", setAside.ID, setAside.Name, to, moved), nil
}

func moveCardTool(ctx context.Context, call Call) (any, error) {
	in, err := Input[struct {
		moveInput `json:",inline"`
		CardID    int64 `json:"card_id"`
		Bills     *bool `json:"bills"`
	}](call)
	if err != nil {
		return nil, err
	}
	to, err := in.budget(ctx, call)
	if err != nil {
		return nil, err
	}
	card, _, err := actions.FindCard(ctx, call.User, in.CardID)
	if err != nil {
		return nil, err
	}
	card, moved, err := actions.MoveCard(ctx, call.User, card, to, in.Bills == nil || *in.Bills)
	if err != nil {
		return nil, err
	}

	return movedRow("card", card.ID, card.Name, to, moved), nil
}

func moveLoanTool(ctx context.Context, call Call) (any, error) {
	in, err := Input[struct {
		moveInput `json:",inline"`
		LoanID    int64 `json:"loan_id"`
	}](call)
	if err != nil {
		return nil, err
	}
	to, err := in.budget(ctx, call)
	if err != nil {
		return nil, err
	}
	loan, _, err := actions.FindLoan(ctx, call.User, in.LoanID)
	if err != nil {
		return nil, err
	}
	loan, moved, err := actions.MoveLoan(ctx, call.User, loan, to)
	if err != nil {
		return nil, err
	}

	return movedRow("loan", loan.ID, loan.Name, to, moved), nil
}

func todoRow(t models.Todo) map[string]any {
	return map[string]any{"id": t.ID, "text": t.Text, "budget_id": t.BudgetID, "done": t.DoneAt != nil, "done_at": t.DoneAt, "created_at": t.CreatedAt}
}

func listTodosTool(ctx context.Context, call Call) (any, error) {
	todos, err := actions.Todos(ctx, call.User)
	if err != nil {
		return nil, err
	}
	rows := []map[string]any{}
	for _, t := range todos {
		rows = append(rows, todoRow(t))
	}

	return map[string]any{"todos": rows}, nil
}

func updateTodoTool(ctx context.Context, call Call) (any, error) {
	in, err := Input[struct {
		TodoID int64 `json:"todo_id"`
		Done   bool  `json:"done"`
	}](call)
	if err != nil {
		return nil, err
	}
	todo, err := actions.FindTodo(ctx, call.User, in.TodoID)
	if err != nil {
		return nil, err
	}
	todo, err = actions.UpdateTodo(ctx, call.User, todo, in.Done)
	if err != nil {
		return nil, err
	}

	return todoRow(todo), nil
}
