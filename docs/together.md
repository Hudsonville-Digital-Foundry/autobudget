# Using it together

Autobudget is built for a household, so when two of you have it open at the same time it feels like one shared screen.

## Pages that keep up

When anyone in the household changes something, every open page shows it within a second or two: a new bill, a paycheck, the cushion, a check-in, a loan or card, a budget, or a bank sync. Nobody needs to reload. A note in the corner says who changed what, such as "Hannah added Netflix", so a number never changes out of nowhere, and the rows that changed glow for a moment.

Changes from Claude or another AI connection show the same way, under the name of the person who connected it. Changes the app makes by itself, such as a bank sync, update the pages quietly.

A private budget's changes reach only its owner.

## Who's here

When someone else in the household has Autobudget open, their name shows at the top of the page with a small green dot, along with the page they're on. Tap it to:

- **Follow along.** Your screen goes wherever they go, which is handy when one of you is walking the other through the bills. You see the same page, the same budget, the same part of the page as they scroll, and the same bill, card, loan or paycheck they open. If they switch to a private budget of their own, you stay where you are and the bar says so. Going to another page yourself, or tapping **Stop**, ends it. Two people can't follow each other at once.
- **Send a high five.** It pops up on their screen with a button to send one back. Nothing is saved.

A tab that's in the background doesn't count as here, so "here" means someone is really looking.

## How it works

Autobudget uses the framework's broadcast events and Inertia live props, with its own transport instead of a WebSocket server, so a self-hosted install needs nothing extra.

1. Every change in `actions/` calls `live.Changed` or `live.HouseholdWide`, which dispatches a `live.HouseholdChanged` broadcast event after the change commits. It goes out on the household's channel, or on the owner's own channel for a private budget.
2. A listener writes each one to the `live_events` table, which keeps the last hour.
3. Each page's props follow those channels (`live.Page`), and each open tab keeps one server-sent events stream at `GET /live`. The stream checks for new changes once a second, and Inertia reloads the page's props when one arrives.
4. While someone else is here, each tab tells the server where it is with `PUT /presence`: its budget, the window it has open (such as `set-aside:12`), and the section at the top of the screen (any element with `data-follow`, such as a panel or a bill) with how far down it the screen is. A follower scrolls to the same section, so a phone and a laptop line up on the same content even though their pages are laid out differently.
5. Who's here, where they are and high fives only matter while a page is open, so they stay in the server's memory and go straight down the same stream. That relies on Autobudget running as one process, which is how the container runs it.

Streams close after five minutes and the page opens a new one from the last change it saw, so proxy timeouts don't matter. Responses send `X-Accel-Buffering: no`, so nginx passes them straight through. A proxy that buffers responses (some Cloudflare settings do) delays updates until the stream ends; turn buffering off for `/live` if pages lag.
