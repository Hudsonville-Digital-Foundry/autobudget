# How it works

Autobudget runs a bills account the way a mortgage servicer runs an escrow account. Money for every bill and goal goes into one account on payday, the bills come out of it when they're due, and the app works out the transfer that keeps the account from ever running short.

## Set-asides

Everything the account pays for is a set-aside. A set-aside is either a bill (rent, car insurance, the water bill every three months) or a goal (new tires by June, holiday gifts). Each has an amount and a due date, and repeats every so many weeks, months, or years, or happens once.

A bill whose amount changes, such as electric, is marked as varying. Enter a typical or high month; the cushion absorbs the difference.

## Plans that end

A payment plan or loan, such as an Affirm or Klarna plan, ends. Give its bill an end: after so many more payments, or on the date of the last one. If the last payment is different, like a plan of $209.65 a month that ends with $89.05, enter that too.

- The projection places only the real payments, with the last one at its own amount, so catch-up follows the schedule.
- The bill counts in the steady transfer through its last due date. Paydays after that leave it out, so the transfer drops once the plan is paid off. The home page says when the next drop comes, and the Forecast lists each one.
- After the last payment, the bill archives itself within a few hours, along with its pay-later loan on the Loans and cards page.
- Bills and goals shows how many payments are left and what they add up to.

Claude can set one up from the plan's schedule, typed in or read from a screenshot, with the `setasides_from_schedule` tool. It shows what it would save first and saves once you confirm.

## Paychecks

Each member of the household has a pay schedule: every week, every two weeks, twice a month (two days of the month, with "last day" allowed), or once a month. A payday that falls on a weekend moves to the Friday before for twice-a-month and monthly schedules. Weekly and every-two-weeks schedules count from the next payday.

## Paychecks that vary

Hourly pay changes from check to check. Mark a paycheck as varying in Settings and Autobudget learns what its checks come to:

- From bank sync: give the text its deposits show on the bank statement, such as the employer's name. Autobudget looks for money coming in with that text in your own synced accounts, now and after each sync. A paycheck split across accounts lands as several deposits on one day, and those add up to one check.
- From a check-in: the payday check-in asks what the latest check came to. A check someone enters wins over the bank's for the same payday.

Settings shows the range over the last six months (low, typical, high) and, once there are three checks, a safe take-home: a check about four in five beat. Planning on it keeps the split from asking more of a lean check than it can cover, and one click sets it. Everyone in the household sees the amounts, and nothing changes until someone saves.

Two more things keep a varying paycheck steady:

- **A fixed bills amount.** On a budget, give that paycheck a fixed amount toward the shared bills. It puts in the same amount every payday, whatever it comes to, and the other paychecks cover the rest. Bills assigned to that member alone still come on top.
- **A cushion.** When the cushion is smaller than one of that paycheck's steady transfers, the home page suggests one at least that big, so a short week doesn't touch a bill.

## Budgets

A household can run more than one account this way, such as the bills account, a house escrow account, or one person's own money. Each is a budget with its own set-asides, cushion, and check-ins. The paychecks belong to the household, and each budget lists the ones that pay into it; a shared set-aside splits only across those. A budget marked "only I can see it" is private to the login that made it. The household always keeps one budget everyone can see.

## Moving things between budgets

A bill, goal, card, or loan can move to another budget with everything about it kept, from its edit dialog or the Loans and cards page:

- A bill or goal keeps its card, and the loan it pays moves with it. If the paycheck that pays it alone doesn't pay into the new budget, it becomes shared there. If the new budget doesn't use its card yet, the card is shared with it, since the bill is still charged there.
- A card moves to the budget whose account pays its autopay from then on. Its bills can come along, or stay where they are, with the card shared with their budget so they stay on it.
- A loan brings the bill that pays it, and a debt management plan the closed cards in it.

Moving something in Autobudget doesn't change anything at the bank, so a move leaves a to-do on the home page, such as "Switch Netflix to pay from Checking" or "Switch the Visa autopay to pay from Checking". A goal's to-do is to transfer what's saved for it. Tick each one off once it's done. A to-do for a private budget is its owner's alone.

## Cards shared across budgets

A card can carry bills from several budgets. The budget it's in pays its autopay, and in its edit form other budgets can be allowed to put bills on it. Each budget plans only for its own bills on the card, around the card's statement and autopay dates. A balance the card carries counts once, in the budget that pays it.

## Direct-deposit splits

When part of a paycheck lands in a budget's account by itself, give that paycheck's direct-deposit split on the budget. The plan counts the split as arriving every payday: catch-up is only what has to be transferred by hand on top, and a split above the steady transfer puts the account ahead. When a split no longer matches the steady transfer, the home page says to raise or lower it to that amount.

## Credit cards

A budget can pay off credit cards in full by autopay, for example a rewards card that carries the bills. Give each card the day its statement closes and the day its autopay runs. A bill charged to a card leaves the account on the autopay after the statement it lands on, so the plan makes sure the money is there for that payment and not on the day the bill is charged. The yearly cost, and so the steady transfer, doesn't change. Bills and goals shows each card's expected statement and the autopay that pays it. Between a statement's close and its autopay, the next autopay pays the statement that just closed, and anything charged after the close is on the open statement, paid an autopay later.

Link a card to its account from bank sync and the plan works from what the card owes. Purchases posted since the last statement closed go on the next statement's autopay, and the rest of the balance is the closed statement, paid on its autopay unless that has already happened. Bills charged to the card after the sync are planned on top, and so is one charged in the few days before it that isn't in the card's transactions yet. Everything else charged to the card, bills or not, is already in the balance, so there's no need for a bill for the statement itself. A card that carries a balance, or that other budgets share, is planned from its bills alone.

## The steady transfer

Each set-aside costs a fixed amount per year: the amount times how often it comes due (a weekly bill 52 times, a bill every 6 months twice). The yearly cost is divided across paychecks:

- A set-aside assigned to one member is paid from that member's checks only.
- A paycheck with a fixed bills amount puts that amount toward the shared set-asides, up to their whole cost.
- The rest of the shared set-asides splits across the other paychecks by take-home pay when every one's take-home pay is known, and evenly otherwise.
- Each member's share is divided by their paychecks per year (52, 26, 24, or 12).

That is the steady transfer: what each member transfers every payday once the account is caught up. A one-time goal adds nothing to the steady transfer; it's saved as catch-up over the paydays before it.

## The cushion

The account keeps a cushion on top of what the bills need, for a bill that comes in high or a transfer that's late. By default it's one month of recurring set-asides and follows them as they change. A household can set its own amount instead. A new cushion builds over six paychecks rather than all at once.

## The projection and catch-up

The plan walks the next 400 days of paydays and due dates, starting from the last balance a person entered (a check-in) and assuming every planned transfer since then went in. Where the balance would dip below the cushion, the shortfall is spread across the paydays before that date as catch-up, as evenly as possible, so the transfer starts higher and tapers off. When a bill is due before the next payday and the account can't cover it, the plan says how much to transfer right away.

Weekly and every-two-weeks bills are projected on every date they fall due, so the projection and the steady transfer always agree.

## Status

- **On track**: the account has what it needs and the plan carries no catch-up.
- **Catching up**: some paychecks carry catch-up. The amount shown is the total still to come.
- **Ahead**: the account holds more than it needs at its lowest point in the next year (by more than a dollar). That extra can come out or stay as a bigger cushion.

## Check-ins

After a payday, enter what the account holds. The plan starts from that number, so a late transfer or a bill that came in high shows up as catching up instead of being hidden. Each check-in keeps a snapshot of the status and next transfer, which the History page and the `budget_history` AI tool show. Until the first check-in, a budget starts empty at the end of yesterday, so a paycheck that lands today still counts as one to transfer.

## Bank sync

A budget can keep its own balance current. Connect a bank through [SimpleFIN Bridge](https://bridge.simplefin.org) in Settings > Bank sync by pasting a setup token, then tick the budgets each account keeps up to date. Every six hours or so Autobudget reads balances and the last few days of transactions, and checks each linked budget in on its own. That's what lets the direct-deposit splits do the work with nobody typing a balance.

- A budget can follow several accounts, and its balance is its share of each, added up.
- An account can keep several budgets up to date, such as a checking account that holds both the bills money and the house escrow. Its balance is split in proportion to what each budget needs that day: what it would have to hold to be on track, with no catch-up. When none needs anything, they split it evenly. So a budget with its own account behaves just as before, and when a shared account runs low, each budget sharing it shows its part.

- The check-in is for the end of the day before the bank's balance date: the bank balance less anything that posted that day. A check-in means the end of a day, after that day's payday, so a balance read before this morning's deposit landed would otherwise count it twice or miss it.
- A check-in a person enters wins. Bank sync skips a budget that someone checked in that day or later, and replaces its own check-in for the same day instead of adding another.
- A connection belongs to the login that made it. At first only that person sees its accounts and transactions, in the app and through AI tools. They can share an account with the household, so one SimpleFIN subscription and one sync serve everyone: others then see its balance and transactions and can link it to a budget they can see, and can press Sync now. Only the person who connected it can share, stop sharing, or disconnect. Everyone who can see a linked budget sees its check-ins.
- Every account SimpleFIN shares comes in on the next sync, including one added at SimpleFIN after connecting. The first read of an account reaches back about 88 days, inside the Bridge's 90-day limit; after that each sync reads the last few days.
- Purchases can be matched to the bills and goals they paid for, to see spent against planned. See [Spending](spending.md).
- SimpleFIN only reads; it can't transfer money. The Bridge expects at most 24 reads a day, so "Sync now" waits 10 minutes between reads. Problems SimpleFIN reports, such as a bank that needs signing in again, show on the Bank sync page.

## Payday email

Direct-deposit splits are meant to do the work, so nobody has to act on a normal payday. The payday email is off by default. Anyone can turn it on in Settings, and then it goes out on the morning of a payday only when that payday needs a hand: a transfer the split doesn't cover, money needed now, or a split to raise or lower. It covers each budget the person can see (a private budget goes only to its owner) and also lists any card autopay in the next 10 days.

## Trying a change

Before saving a new or changed set-aside, the edit dialog shows how the steady transfers would change. The `budget_try_change` AI tool does the same for Claude.
