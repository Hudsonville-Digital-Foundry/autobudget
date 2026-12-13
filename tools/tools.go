// Package tools describes what Claude and other MCP clients can do in Autobudget. Anything a
// person can do in the app has a tool here, and tests/feature/tool_coverage_test.go fails when a
// route that changes something has none.
//
// Tools are named <area>_<verb>, such as setasides_create, in snake_case so every MCP client and
// the Claude API accept them. Each runs as the signed-in person, inside their household. Most act
// on one budget: they take an optional budget argument, by ID or name, and use the person's first
// budget without one.
package tools

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"slices"
	"strconv"

	"go.laravel.com/auth"

	"autobudget/actions"
	"autobudget/models"
)

// Effect says whether a tool only reads, or changes something.
type Effect string

const (
	Read  Effect = "read"
	Write Effect = "write"
)

type Tool struct {
	Name  string
	Title string
	// Description says what the tool does and when to use it, written for the model that calls it.
	Description string
	// Schema is a JSON Schema for the tool's arguments.
	Schema map[string]any
	Effect Effect
	// Household tools act on the whole household, or on the budget of the record they name, so
	// they take no budget argument.
	Household bool
	Run       func(ctx context.Context, call Call) (any, error)
}

// Call is one call of a tool: who is calling, and with what.
type Call struct {
	User *models.User
	// Budget is the budget the call acts on. Household tools get none.
	Budget    models.Budget
	Arguments jsontext.Value
}

var budgetArgument = map[string]any{
	"type":        []string{"integer", "string"},
	"description": "The budget to use, by ID or name from budgets_list. Leave it out for the first budget, usually the main bills account.",
}

// All is every tool, in a stable order.
func All() []Tool {
	all := slices.Concat(budgetTools(), budgetsTools(), setAsideTools(), cardTools(), debtTools(), accountTools(), spendingTools(), suggestionTools(), moveTools(), householdTools())
	for i, tool := range all {
		if !tool.Household {
			properties, _ := tool.Schema["properties"].(map[string]any)
			schema := map[string]any{}
			for k, v := range tool.Schema {
				schema[k] = v
			}
			schema["properties"] = with(properties, map[string]any{"budget": budgetArgument})
			all[i].Schema = schema
		}
	}

	return all
}

func Find(name string) (Tool, bool) {
	for _, tool := range All() {
		if tool.Name == name {
			return tool, true
		}
	}

	return Tool{}, false
}

// Run calls a tool by name for a user.
func Run(ctx context.Context, user *models.User, name string, arguments jsontext.Value) (any, error) {
	tool, ok := Find(name)
	if !ok {
		return nil, &Error{Kind: KindUnknownTool, Message: name}
	}

	// Actions read the signed-in person from the context, such as to tell the household who changed something...
	ctx = auth.WithUser(ctx, user)
	call := Call{User: user, Arguments: arguments}
	if !tool.Household {
		account, err := budgetOf(ctx, call)
		if err != nil {
			return nil, err
		}
		call.Budget = account
	}

	result, err := tool.Run(ctx, call)
	if problem, ok := actions.AsProblem(err); ok {
		return nil, InvalidInput(problem.Field + ": " + problem.Message)
	}
	if errors.Is(err, actions.ErrNotFound) {
		return nil, &Error{Kind: KindNotFound, Message: "Nothing in this household matches that ID."}
	}

	return result, err
}

// budgetOf finds the budget a call names, or the person's first.
func budgetOf(ctx context.Context, call Call) (models.Budget, error) {
	input, err := Input[struct {
		Budget jsontext.Value `json:"budget"`
	}](call)
	if err != nil {
		return models.Budget{}, err
	}

	return findBudget(ctx, call.User, input.Budget, "budget")
}

// findBudget finds the budget an argument names by ID or name, or the person's first when it's
// left out.
func findBudget(ctx context.Context, user *models.User, value jsontext.Value, argument string) (models.Budget, error) {
	var (
		account models.Budget
		id      int64
		name    string
		err     error
	)
	switch {
	case len(value) == 0 || string(value) == "null":
		account, err = actions.CurrentBudget(ctx, user, 0)
	case json.Unmarshal(value, &id) == nil:
		account, err = actions.FindBudget(ctx, user, id)
	case json.Unmarshal(value, &name) == nil:
		if id, convErr := strconv.ParseInt(name, 10, 64); convErr == nil {
			account, err = actions.FindBudget(ctx, user, id)
		} else {
			account, err = actions.FindBudgetNamed(ctx, user, name)
		}
	default:
		return account, InvalidInput(argument + " is an ID or a name")
	}
	if errors.Is(err, actions.ErrNotFound) {
		return account, &Error{Kind: KindNotFound, Message: "No budget matches that. budgets_list shows them."}
	}

	return account, err
}

// Input decodes the call's arguments into T, or returns an error the model can read and correct.
// numeric.Decimal fields accept numbers and strings, and date.Date fields accept 2026-12-31.
func Input[T any](call Call) (T, error) {
	var input T

	arguments := call.Arguments
	if len(arguments) == 0 || string(arguments) == "null" {
		arguments = jsontext.Value("{}")
	}

	if err := json.Unmarshal(arguments, &input); err != nil {
		return input, InvalidInput(err.Error())
	}

	return input, nil
}

// Kind is how a tool failed. Every kind reaches the caller as a tool error rather than a protocol
// error, so a model can adjust and try again.
type Kind string

const (
	KindUnknownTool  Kind = "unknown_tool"
	KindInvalidInput Kind = "invalid_input"
	KindNotFound     Kind = "not_found"
	KindFailed       Kind = "failed"
)

type Error struct {
	Kind    Kind
	Message string
}

func (e *Error) Error() string {
	switch e.Kind {
	case KindUnknownTool:
		return fmt.Sprintf("There is no tool named %s.", e.Message)
	case KindInvalidInput:
		return "The arguments are invalid: " + e.Message
	default:
		return e.Message
	}
}

func InvalidInput(message string) error { return &Error{Kind: KindInvalidInput, Message: message} }

// KindOf returns how err failed, treating any error a tool didn't classify as a failure.
func KindOf(err error) Kind {
	if toolErr, ok := errors.AsType[*Error](err); ok {
		return toolErr.Kind
	}

	return KindFailed
}

func object(properties map[string]any, required ...string) map[string]any {
	schema := map[string]any{"type": "object", "properties": properties}
	if len(required) > 0 {
		schema["required"] = required
	}

	return schema
}

func with(properties map[string]any, more map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range properties {
		out[k] = v
	}
	for k, v := range more {
		out[k] = v
	}

	return out
}

var (
	integer = map[string]any{"type": "integer"}
	text    = map[string]any{"type": "string"}
	money   = map[string]any{"type": "string", "description": "Dollars, such as 612.00."}
	day     = map[string]any{"type": "string", "description": "A date, such as 2027-03-03."}
)

// optional is an argument that can be left out to keep a value, or sent as null to clear it.
type optional[T any] struct {
	Set   bool
	Value *T
}

func (o *optional[T]) UnmarshalJSON(data []byte) error {
	o.Set = true
	if string(data) == "null" {
		o.Value = nil
		return nil
	}
	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	o.Value = &v

	return nil
}

// setOptional sets a field when its argument was sent, converting the value; null clears it.
func setOptional[T, U any](o optional[T], field **U, convert func(T) U) {
	if !o.Set {
		return
	}
	if o.Value == nil {
		*field = nil
		return
	}
	v := convert(*o.Value)
	*field = &v
}

func same[T any](v T) T { return v }
