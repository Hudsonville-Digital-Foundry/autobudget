# Debts

The Loans and cards page lists a budget's loans and the credit cards it pays, works out when each is paid off, and points out what's worth a look: a rate that's high next to what similar borrowers pay, a promo rate that ends soon, interest on a card balance, and the order to pay things off.

Autobudget isn't a financial advisor. The comparisons use public averages and are rough. They aren't offers or advice, so check any change with your lender, a banker, or a financial professional before acting on it. The page and the AI tools both say so.

## Loans

A loan has a kind (a car bought new or used, a mortgage, a student loan, a personal loan, buy now pay later, a 401(k) loan, or other), a rate, the balance owed, and the monthly payment. The due day, term, start date, last payment date, and lender are optional.

A loan's payment can be paid by a monthly bill, so the plan sets money aside for it like any other bill. Adding a loan can add that bill for you, ending on the loan's last payment date, and changing the loan's payment or last payment date changes the bill too. A bill can carry more than the loan payment, such as a mortgage's escrow for taxes and insurance plus mortgage insurance. Enter that as the loan's escrow and the bill stays at the payment plus the escrow; linking a loan to a bill that's bigger than its payment fills the escrow in with the difference, so the bill keeps its full amount. Removing a loan (paid off or refinanced) leaves the bill until you remove it, since the last payment may still be due. A bill with an end archives itself after its last payment.

## Buy now, pay later

A pay-later plan is a bill with an end (see [How it works](how-it-works.md)) plus a loan of kind "Buy now, pay later" linked to it. The loan's balance and payments left come from the bill's schedule, so they stay current without typing, unless a bank account keeps the balance. Many plans charge no interest; for one that does, enter its APR. The payments already include the interest, so the balance is the payments still to come discounted by the APR, the payoff amount the lender shows, and the interest left is what the payments add up to beyond that. When the bill's last payment passes, the loan is archived with it.

## 401(k) loans

A 401(k) loan is usually repaid out of each paycheck before it's deposited, so it never touches a budget's account. Add it with "Paid from" set to that person's paycheck and enter what comes out of each check. It has no bill, the report shows its payment as a monthly amount, and it's left out of the share of take-home pay, since take-home pay is already after it.

## Debt management plans

A debt management plan from a credit counseling agency rolls several cards into one payment, usually at reduced rates, and the agency pays each card from it. Enter it as one loan of kind "Debt management plan" linked to the bill that pays it:

- the balance across the cards in the plan, the average of their reduced rates, and the payoff date from the agency's statement as the last payment
- the enrollment date as when it started
- what reaches the creditors each month as the payment, and the agency's monthly fee in "Agency fee each month"

The fee pays down nothing, so it's left out of the balance and interest; the report still counts it in what goes to debts each month. Left empty, the payment comes from the bill less the fee, and a bill every other week counts as its yearly total over 12 months.

Then edit each card in the plan and pick the plan under "Debt management plan". A card in a plan is closed: its balance counts once, as part of the plan's, it leaves the payoff plans and card insights, and no bill can be charged to it. Move any bills charged to a card before putting it in a plan. Removing the plan takes its cards out of it.

The payoff plans put extra money toward other debts before the plan. The report also reminds you that most plans ask you not to open new credit and that a creditor that stops getting payments through the plan can put its original rate back, and it flags any loan that started after the plan began. Your plan's agreement or counselor has the rules that apply to you.

## Cards

Cards still work the way they did: bills charged to a card leave the account on its autopay. A card can also hold its rate, rewards, annual fee, credit limit, and an introductory rate with the day it ends. A card that isn't paid in full each month carries a balance: give its rate, the balance, and what goes toward it each month, and it joins the payoff plan.

## Balances from the bank

SimpleFIN reports a balance for each account the bank shares, cards and loans included when the bank offers them, but no rates, limits, or loan terms. Link a loan or card to its bank account to keep the balance current; type in the rest. Only the person who connected the bank can link its accounts.

## Rates to compare with

Pick a credit score band for the budget (excellent, 781 and up; good, 661 to 780; fair, 601 to 660; building, 600 or below). No score is stored. The band picks what a debt is compared with:

| Debt | Compared with | Source |
| --- | --- | --- |
| Car loan | Average rate for the band, new or used | Experian, State of the Automotive Finance Market, bundled with each release |
| Mortgage | 30-year or 15-year average, by term | Freddie Mac weekly survey, through FRED |
| Personal loan | 24-month average at banks | Federal Reserve G.19, through FRED |
| Credit card | Average for cards that charge interest, for context | Federal Reserve G.19, through FRED |

Mortgage and personal loan averages describe borrowers with strong credit, so they're only used for the excellent and good bands, or when no band is given. Student loans aren't compared: federal loans have protections that a private refinance gives up.

A rate counts as high when it's more than a margin over the comparison (1 point for a new car, 1.5 for a used car, 2 for a personal loan, half a point for a mortgage), the balance is at least $2,000, and there's at least a year left. The savings figure assumes the same remaining months at the compared rate; for a mortgage it takes off an estimated 3% in closing costs. Suggestions name kinds of places to ask, such as a local credit union, rather than specific companies.

The server fetches the FRED series once a week from fred.stlouisfed.org, which needs no key. Set `AUTOBUDGET_RATE_BENCHMARKS=false` to keep the server from fetching; it then uses the values bundled with the release. `autobudget rates:refresh` fetches now.

## Paying it all off

The page compares three ways to pay off every debt with a monthly payment: highest rate first, smallest balance first, and only the regular payments. In the first two, when a debt is paid off its payment goes to the next one, along with any extra you set for the budget. Ordering uses each debt's regular rate, so a card on a promo rate still counts as costly. A promo that ends soon offers to add a goal set-aside for the balance, due the day the promo ends.
