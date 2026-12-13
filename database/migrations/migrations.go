package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_households_and_users_tables", Run: createHouseholdsAndUsersTables},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_10_000000_create_budget_tables", Run: createBudgetTables},
	{Name: "2026_12_10_000002_add_oidc_subject_to_users", Run: addOIDCSubjectToUsers},
	{Name: "2026_12_11_000000_create_budgets_tables", Run: createBudgetsTables},
	{Name: "2026_12_11_000001_create_cards_table", Run: createCardsTable},
	{Name: "2026_12_11_000002_add_payday_emails", Run: addPaydayEmails},
	{Name: "2026_12_11_000003_create_bank_tables", Run: createBankTables},
	{Name: "2026_12_11_000004_create_debt_tables", Run: createDebtTables},
	{Name: "2026_12_12_000000_add_plan_ends", Run: addPlanEnds},
	{Name: "2026_12_12_000001_add_loan_escrow", Run: addLoanEscrow},
	{Name: "2026_12_12_000002_add_card_debt_plan", Run: addCardDebtPlan},
	{Name: "2026_12_12_000003_add_variable_pay", Run: addVariablePay},
	{Name: "2026_12_12_000004_add_bank_account_sharing", Run: addBankAccountSharing},
	{Name: "2026_12_13_000000_create_live_events_table", Run: createLiveEventsTable},
	{Name: "2026_12_13_000001_share_across_budgets", Run: shareAcrossBudgets},
	{Name: "2026_12_13_000002_create_spending_tables", Run: createSpendingTables},
	{Name: "2026_12_13_000003_create_claude_tables", Run: createClaudeTables},
}
