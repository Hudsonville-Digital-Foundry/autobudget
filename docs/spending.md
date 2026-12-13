# Spending

With bank sync on, Autobudget can keep count of what's been spent on a bill or goal, so groceries and holiday gifts show how much is left before the money runs low.

## Matching a purchase

Open **Spending** and pick a transaction. Say which bill or goal it paid for, and Save. A receipt that covered more than one thing, such as groceries and a gift on the same Costco run, can be split: press **Split it**, pick each bill or goal, and give each part its amount. The parts can add up to less than the transaction; the rest stays unmatched, which is fine for anything that wasn't planned for. Matching a transaction again replaces what it was matched to, and **Unmatch** clears it.

A refund matched to a bill or goal takes its amount back off what was spent.

A pending charge can be matched right away. When the bank posts it, often under a new ID, the match moves to the posted transaction: the one with the same amount, or for a charge matched whole, one from the same store whose amount changed a little, such as a tip added.

## Matching on its own

Tick **Match transactions like this one the same way** and give the text the description should contain, such as KROGER. After each bank sync, new purchases whose description contains it go straight to that bill or goal, and saving the rule also matches the unmatched ones from the last 60 days. When several rules fit, the longest text wins. A rule only reaches the bank accounts its maker can see. Stop a rule from the Spending page; what it already matched stays matched.

## Suggestions from Claude

A household can add its own Claude API key under **Settings, Bank sync**, with a monthly limit on what it may spend (it starts at $5). The key is checked with Anthropic before it's saved, stored encrypted, and never shown again; the page only shows its last four characters.

Every half hour, after rules have run, Claude looks at purchases from the last 30 days that nothing matched and suggests the bill or goal each one paid for. Most purchases belong to none, and Claude leaves those alone. Suggestions wait under **Claude suggests** on the Spending page: **Accept** matches the purchase, and **Not this** leaves it unmatched. Nothing is matched until someone accepts it. Each purchase is asked about once, and **Ask Claude now** looks right away instead of waiting.

Rules keep the cost down, since Claude only sees what they didn't catch:

- When Claude sees a merchant that will repeat, such as Kroger for groceries, its suggestion comes with a rule. Accepting with the box ticked saves the rule, and the next Kroger trip matches on its own.
- Claude also looks at purchases people keep matching by hand to the same bill or goal and proposes a rule for them, such as "costco whse" for Costco. **Save rule** saves it and matches the unmatched ones from the last 60 days; **No thanks** keeps Claude from proposing it again. A proposed rule has to fit at least two of those purchases and mostly ones matched to that bill or goal, so it can't pull another bill's purchases along.

Claude sees the bank accounts of the person who added the key (their own and the ones shared with them): each purchase's description, amount, date, and account, plus the names, amounts, due dates, and notes of the bills and goals in the budgets they can see. It never sees balances or bank sign-ins. When the month's limit is used up, Claude stops until the next month and the page says so. Pick the model on the same page: Claude Haiku 5.5 is the default and costs the least, and Claude Sonnet 5.5 or Opus 5.5 look more carefully for more.

## Spent against planned

Each variable bill and goal shows what was spent against what was planned:

- A bill that repeats counts the stretch up to its next due date: for groceries every two weeks due Dec 18, that's Dec 5 to Dec 18. Spending on the due date counts toward it, and the next day starts the next stretch.
- A one-time goal, such as Christmas gifts or New Year's Eve, counts everything matched to it.
- A fixed bill whose charge posts up to five days late still counts toward the due date it was for.

When most of a variable bill or goal is spent (three quarters), a gentle note says what's left, such as "Christmas gifts: $215.21 left by Dec 24." If spending goes past the plan, the note says by how much and that the plan already counts it. Home shows the same notes under **Spending so far**, and Bills and goals shows each one's line.

## How it changes the plan

Spending matched from a budget's own linked bank account has already left that account. So the plan takes it off the due date it counts toward and only sets aside the rest: buying $84.79 of gifts early leaves $215.21 to come out on Dec 24, and the account doesn't look short for money that was spent as planned. The home timeline shows it as "Christmas gifts ($84.79 already spent)".

Spending from another account, or charged to a card, still shows against the bill or goal, but doesn't change this budget's plan, because the money didn't come out of this account (a card's autopay still will).

## With Claude

Claude can do all of this through the [AI tools](ai.md): `spending_status` for spent against planned, `spending_match` to match or split a transaction (send it a photo of a receipt and it can work out the split, then shows it to you before saving), and `spending_add_rule`, `spending_list_rules` and `spending_delete_rule` for rules. With a key added, `spending_list_suggestions`, `spending_suggest_matches`, `spending_accept_suggestion`, `spending_dismiss_suggestion`, `spending_accept_rule_suggestion` and `spending_dismiss_rule_suggestion` work through Claude's suggestions. `accounts_list_transactions` lists each transaction's ID and what it's matched to.
