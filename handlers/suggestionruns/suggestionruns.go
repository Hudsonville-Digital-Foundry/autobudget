// Package suggestionruns asks Claude about unmatched purchases right away, instead of after the
// next bank sync.
package suggestionruns

import (
	"fmt"

	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/handlers/problems"
	"autobudget/models"
)

func Store(r *web.Request) *web.Response {
	got, err := actions.SuggestNow(r, models.CurrentUser(r))
	if err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", Status(got))
}

// Status says what one look found, in a sentence.
func Status(got actions.Suggested) string {
	switch {
	case !got.Asked:
		return "Nothing new for Claude to look at."
	case got.Matches+got.Rules == 0:
		return "Claude looked and had nothing to suggest."
	default:
		return fmt.Sprintf("Claude has %s and %s for you.", plural(got.Matches, "match"), plural(got.Rules, "rule"))
	}
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	if word == "match" {
		return fmt.Sprintf("%d matches", n)
	}
	return fmt.Sprintf("%d %ss", n, word)
}
