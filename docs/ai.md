# AI connections

Autobudget is an MCP server, so Claude or another MCP client can check on your budget, run reports, and make changes for you. The tools act as the person who connected them, on that person's household.

## Connecting Claude

In Autobudget, open **Settings**, then **Manage AI connections**, and copy the MCP server address (your Autobudget address plus `/mcp`). In Claude, add a custom connector with that address and sign in when asked.

Clients that take a header instead, such as Claude Code, can use a personal token from the same page, sent as `Authorization: Bearer <token>`.

## Keeping Autobudget private

claude.ai, Claude Desktop's custom connectors and the Claude phone apps reach MCP servers from Anthropic's servers, so they need an address on the internet. Apps that run on your own computer, such as Claude Code, can use your private address with a personal token.

To connect claude.ai without making the whole app public, set `AUTOBUDGET_MCP_URL` to a second https address that reaches the same Autobudget, such as `https://autobudget-mcp.example.com`, through a tunnel or proxy. At that address Autobudget answers only:

- `/mcp`
- `/.well-known/oauth-protected-resource` and `/.well-known/oauth-protected-resource/mcp`
- `/.well-known/oauth-authorization-server`
- `/oauth/register` and `/oauth/token`

Everything else there is a 404. The OAuth metadata at that address sends people to `APP_URL` to sign in and approve the connection, so when you add the connector, use a browser that can reach your private address (at home or on your VPN). Claude's servers then trade the approval for tokens at the public address and refresh them there. Settings > Manage AI connections shows the public address to give Claude.

For a tighter fence, let only [Anthropic's outbound IP addresses](https://platform.claude.com/docs/en/api/ip-addresses#outbound-ip-addresses) reach the public address at your proxy or firewall.

## Tools

| Tool | What it does |
| --- | --- |
| `budget_status` | The status, each member's next transfer, the estimated balance, the cushion, and what's coming up. |
| `budget_forecast` | Month-by-month projected balances and every planned paycheck for the next year. |
| `budget_history` | Past check-ins with the status and transfer at the time. |
| `budget_try_change` | How the transfers would change if a set-aside were added, changed, or removed, without saving. |
| `checkins_record` | Records a budget's account balance, and optionally what paychecks that vary came to. |
| `setasides_list`, `setasides_create`, `setasides_update`, `setasides_archive` | Bills and goals, including the end of a payment plan (`ends_on` or `payments_left`, and `final_amount`). |
| `setasides_from_schedule` | Turns a payment plan's schedule, typed in or read from a screenshot, into a bill that ends. Previews first; saves with `save`, and lists it under debts with `add_to_debts`. |
| `members_list`, `members_create`, `members_update`, `members_archive` | Paychecks and pay schedules, including whether pay varies and how its deposits read at the bank. |
| `members_pay_history` | What a paycheck that varies has come to: each check, the range, and a safe take-home. |
| `cushion_update` | Sets the cushion, or puts it back to one month of bills. |
| `cards_list`, `cards_create`, `cards_update`, `cards_archive` | Credit cards a budget pays by autopay, with rates, rewards, and any balance carried. Charge a bill to one with `setasides_update` and `card_id`, and let other budgets' bills go on it with `shared_with`. |
| `setasides_move`, `cards_move`, `loans_move` | Move a bill, goal, card, or loan to another budget, keeping everything about it. Says what else changed and any to-do it left. |
| `todos_list`, `todos_update` | The to-dos moving things leaves, such as switching which account pays a bill, and ticking them off. |
| `loans_list`, `loans_create`, `loans_update`, `loans_archive` | Loans a budget pays, pay-later plans, and loans taken from a paycheck such as a 401(k) loan, debt management plans, with payoff dates and interest left. See [Debts](debts.md). |
| `debts_report`, `debts_update_settings` | Insights on loans and cards that carry a balance, payoff orders, and the budget's credit band and extra toward debts. |
| `accounts_list`, `accounts_list_transactions` | Your bank accounts and any shared with you, and their recent transactions from bank sync, with search, each with its ID and what it's matched to. |
| `spending_status` | Spent against planned for a budget's variable bills and goals, and any bill with spending matched, with a gentle level (close or over). See [Spending](spending.md). |
| `spending_match` | Matches a bank transaction to a bill or goal, or splits it across several, such as a receipt with groceries and a gift. `splits: []` unmatches it. |
| `spending_add_rule`, `spending_list_rules`, `spending_delete_rule` | Rules that match new transactions whose description contains some text, such as KROGER, after each bank sync. |
| `spending_list_suggestions`, `spending_suggest_matches` | With the household's own Claude API key: the matches and rules Claude suggests for unmatched purchases, and asking for them right away. |
| `spending_accept_suggestion`, `spending_dismiss_suggestion`, `spending_accept_rule_suggestion`, `spending_dismiss_rule_suggestion` | Accept or dismiss what Claude suggested. |
| `accounts_link`, `accounts_share`, `accounts_sync` | Set the budgets a bank account checks in after each sync, share it with the household, or sync now. |
| `budgets_list`, `budgets_create`, `budgets_update`, `budgets_archive` | The household's budgets, the paychecks paying into each, their direct-deposit splits, and any fixed bills amounts. |

Amounts go in and come out as dollars, such as `"612.00"`.

Most tools take an optional `budget` argument, an ID or a name from `budgets_list`, and use the first budget (usually the main bills account) without one. Tools that name a set-aside by ID use that set-aside's budget.

## Spot checks and reports

With bank sync on, ask things like "did this month's transfers go in on time?", "what did we spend at the grocery store last month?", "which bills went up this year?", or "what happens if we drop the second car?". The read tools give Claude the plan and history; the change tools need your go-ahead like any edit.
