// Package tools describes what Claude and other MCP clients can do in Autobudget. Anything a
// person can do in the app has a tool here, and tests/feature/tool_coverage_test.go fails when a
// route that changes something has none.
//
// Tools are named <area>_<verb>, such as setasides_create, in snake_case so every MCP client and
// the Claude API accept them. Each runs as the signed-in person, inside their household.
package tools

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"slices"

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
	Run    func(ctx context.Context, call Call) (any, error)
}

// Call is one call of a tool: who is calling, and with what.
type Call struct {
	User      *models.User
	Arguments jsontext.Value
}

// All is every tool, in a stable order.
func All() []Tool {
	return slices.Concat(budgetTools(), setAsideTools(), householdTools())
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

	result, err := tool.Run(ctx, Call{User: user, Arguments: arguments})
	if problem, ok := actions.AsProblem(err); ok {
		return nil, InvalidInput(problem.Field + ": " + problem.Message)
	}
	if errors.Is(err, actions.ErrNotFound) {
		return nil, &Error{Kind: KindNotFound, Message: "Nothing in this household matches that ID."}
	}

	return result, err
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
