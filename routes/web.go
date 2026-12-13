package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"autobudget/handlers/bankaccounts"
	"autobudget/handlers/bankaccountsharing"
	"autobudget/handlers/banks"
	"autobudget/handlers/banksyncs"
	"autobudget/handlers/budgets"
	"autobudget/handlers/cards"
	"autobudget/handlers/checkins"
	"autobudget/handlers/claudesettings"
	"autobudget/handlers/currentbudget"
	"autobudget/handlers/cushion"
	"autobudget/handlers/debts"
	"autobudget/handlers/debtsettings"
	"autobudget/handlers/emailsettings"
	"autobudget/handlers/forecast"
	"autobudget/handlers/forgotpasswords"
	"autobudget/handlers/highfives"
	"autobudget/handlers/home"
	"autobudget/handlers/liveupdates"
	"autobudget/handlers/loans"
	"autobudget/handlers/logins"
	"autobudget/handlers/matchrules"
	"autobudget/handlers/members"
	"autobudget/handlers/moves"
	"autobudget/handlers/passwords"
	"autobudget/handlers/presence"
	"autobudget/handlers/resetpasswords"
	"autobudget/handlers/rulesuggestions"
	"autobudget/handlers/sessions"
	"autobudget/handlers/setasides"
	"autobudget/handlers/setasidetrials"
	"autobudget/handlers/settings"
	"autobudget/handlers/setup"
	"autobudget/handlers/setuppreviews"
	"autobudget/handlers/singlesignon"
	"autobudget/handlers/singlesignonconfirmations"
	"autobudget/handlers/singlesignonlinks"
	"autobudget/handlers/spending"
	"autobudget/handlers/suggestionruns"
	"autobudget/handlers/todos"
	"autobudget/handlers/transactionmatches"
	"autobudget/handlers/transactionsuggestions"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Get("/login/sso", singlesignon.Create)
		route.Get("/forgot-password", forgotpasswords.Create)
		route.Post("/forgot-password", forgotpasswords.Store)
		route.Get("/reset-password/{token}", resetpasswords.Create).Name("password.reset").Middleware(middleware.ThrottlePerMinute(30).WithBucket("password-reset-link"))
		route.Post("/reset-password", resetpasswords.Store)
		route.Get("/start", setup.Create).Name("setup")
		route.Post("/start", setup.Store)
		route.Post("/start/preview", setuppreviews.Store).Middleware(middleware.ThrottlePerMinute(60).WithBucket("setup-preview"))
	})

	// The provider sends people back here both to sign in and to link a login, so it takes either.
	route.Get("/login/sso/callback", singlesignon.Callback)

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/", home.Show).Name("home")
		route.Post("/logout", sessions.Destroy)
		route.Get("/live", liveupdates.Show)
		route.Put("/presence", presence.Update).Middleware(middleware.ThrottlePerMinute(600).WithBucket("presence"))
		route.Post("/high-fives", highfives.Store).Middleware(middleware.ThrottlePerMinute(30).WithBucket("high-fives"))

		route.Get("/set-asides", setasides.Index)
		route.Post("/set-asides", setasides.Store)
		route.Put("/set-asides/{setAside}", setasides.Update)
		route.Delete("/set-asides/{setAside}", setasides.Destroy)
		route.Post("/set-aside-trials", setasidetrials.Store)
		route.Post("/moves", moves.Store)
		route.Put("/todos/{todo}", todos.Update)

		route.Get("/spending", spending.Index)
		route.Put("/transactions/{transaction}/matches", transactionmatches.Update)
		route.Delete("/match-rules/{rule}", matchrules.Destroy)
		route.Put("/transactions/{transaction}/suggestion", transactionsuggestions.Update)
		route.Delete("/transactions/{transaction}/suggestion", transactionsuggestions.Destroy)
		route.Put("/rule-suggestions/{suggestion}", rulesuggestions.Update)
		route.Delete("/rule-suggestions/{suggestion}", rulesuggestions.Destroy)
		route.Post("/suggestion-runs", suggestionruns.Store).Middleware(middleware.ThrottlePerMinute(6).WithBucket("suggestion-runs"))

		route.Get("/forecast", forecast.Show)

		route.Get("/check-ins", checkins.Index)
		route.Post("/check-ins", checkins.Store)

		route.Post("/members", members.Store)
		route.Put("/members/{member}", members.Update)
		route.Delete("/members/{member}", members.Destroy)
		route.Put("/cushion", cushion.Update)

		route.Post("/budgets", budgets.Store)
		route.Put("/budgets/{budget}", budgets.Update)
		route.Delete("/budgets/{budget}", budgets.Destroy)
		route.Put("/current-budget", currentbudget.Update)

		route.Post("/cards", cards.Store)
		route.Put("/cards/{card}", cards.Update)
		route.Delete("/cards/{card}", cards.Destroy)

		route.Get("/debts", debts.Index)
		route.Post("/loans", loans.Store)
		route.Put("/loans/{loan}", loans.Update)
		route.Delete("/loans/{loan}", loans.Destroy)
		route.Put("/debt-settings", debtsettings.Update)

		route.Get("/settings", settings.Show)
		route.Post("/settings/logins", logins.Store)
		route.Delete("/settings/logins/{user}", logins.Destroy)
		route.Put("/settings/emails", emailsettings.Update)
		route.Put("/settings/password", passwords.Update)
		route.Get("/settings/banks", banks.Index)
		route.Post("/settings/banks", banks.Store).Middleware(middleware.ThrottlePerMinute(10).WithBucket("bank-connect"))
		route.Delete("/settings/banks/{connection}", banks.Destroy)
		route.Put("/settings/claude", claudesettings.Update).Middleware(middleware.ThrottlePerMinute(10).WithBucket("claude-key"))
		route.Delete("/settings/claude", claudesettings.Destroy)
		route.Put("/bank-accounts/{account}", bankaccounts.Update)
		route.Put("/bank-accounts/{account}/sharing", bankaccountsharing.Update)
		route.Post("/bank-syncs", banksyncs.Store)
		route.Get("/settings/sso", singlesignonlinks.Create)
		route.Delete("/settings/sso", singlesignonlinks.Destroy)
		route.Get("/settings/sso/confirm", singlesignonconfirmations.Create)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
