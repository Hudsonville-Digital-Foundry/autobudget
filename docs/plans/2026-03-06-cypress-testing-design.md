# Cypress Testing Design

**Date:** 2026-03-06
**Goal:** Add component and e2e tests to Autobudget using Cypress, backed by a real Postgres test database via testcontainers and the Neon local proxy.

---

## Architecture

Single Cypress installation handles both component and e2e tests. A `setupNodeEvents` hook in `cypress.config.ts` orchestrates the full test infrastructure lifecycle — no manual docker commands or separate scripts required.

**Single command to run all tests:**
```bash
bun run cy:run    # headless
bun run cy:open   # interactive
```

---

## Section 1: Test Infrastructure

### Containers

Two Docker containers managed by `testcontainers` in `setupNodeEvents`:

1. **PostgreSQL 16** (`postgres:16-alpine`)
   - Exposes a random host port
   - Credentials: `postgres` / `postgres` / db `testdb`

2. **Neon local proxy** (`ghcr.io/neondatabase/local-neon`)
   - Configured to forward to the Postgres container
   - Exposes the WebSocket proxy endpoint that `@neondatabase/serverless` connects to

### Lifecycle

```
cy:run
  └── setupNodeEvents
        ├── start postgres container
        ├── start neon-proxy container (linked to postgres)
        ├── run drizzle-kit migrate (against test DB URL)
        ├── set TEST_DATABASE_URL env var
        └── register after:run → stop both containers

next dev (started by cypress with TEST_DATABASE_URL)
  └── app connects to neon-proxy → postgres (identical code path to production)
```

### Environment

`cypress.config.ts` passes `TEST_DATABASE_URL` into the Next.js dev server env. `src/db/index.ts` prefers `TEST_DATABASE_URL` over `DATABASE_URL` when set.

---

## Section 2: Component Tests

**Location:** `cypress/component/`
**Mode:** Cypress component testing (Vite-based, no server required)
**Auth client:** stubbed at module level via `cy.stub` — zero network dependency

### `bill-form.cy.tsx`

| Test | Assertion |
|------|-----------|
| Renders empty form | All required fields visible |
| Monthly frequency (default) | Due Months picker hidden |
| Switch to quarterly | Due Months picker shown |
| Switch back to monthly | Due Months picker hidden |
| Toggle month buttons | Selected months update |
| Submit valid form | `onSubmit` called with correct shape |

### `sign-in.cy.tsx`

| Test | Assertion |
|------|-----------|
| Renders form | Email, password fields + submit button visible |
| Submit success (stub returns ok) | `authClient.signIn.email` called with credentials |
| Submit failure (stub returns error) | Error message rendered |

### `sign-up.cy.tsx`

| Test | Assertion |
|------|-----------|
| Renders form | Name, email, password fields visible |
| Submit success | `authClient.signUp.email` called |
| Submit failure | Error message rendered |

---

## Section 3: E2e Tests

**Location:** `cypress/e2e/`
**Isolation:** Each test creates a unique user (`user-${Date.now()}@test.com`) — no shared state, no ordering dependencies.

### Custom Commands (`cypress/support/commands.ts`)

```typescript
cy.signUp(email, password)   // fills + submits sign-up form
cy.signIn(email, password)   // fills + submits sign-in form
```

### `auth.cy.ts`

| Test | Assertion |
|------|-----------|
| Sign up | Redirected to `/app`, sees "Welcome to Autobudget" |
| Sign in | Redirected to `/app` |
| Sign out | Redirected to `/sign-in` |
| Unauthenticated visit to `/app` | Redirected to `/sign-in` |
| Authenticated visit to `/sign-in` | Redirected to `/app` |

### `bills.cy.ts`

| Test | Assertion |
|------|-----------|
| Add monthly bill | Appears in table with Active badge |
| Edit bill name | Updated name shown in table |
| Pause bill | Badge changes to Paused, row dims |
| Delete bill | Row removed from table |

### `dashboard.cy.ts`

| Test | Assertion |
|------|-----------|
| No payroll settings | "Set Up Payroll" prompt visible |
| After payroll + bills configured | DD amount card shows non-zero value |
| Bill due in next pay period | Appears in Upcoming Bills card |

---

## Files Created

```
cypress/
  component/
    bill-form.cy.tsx
    sign-in.cy.tsx
    sign-up.cy.tsx
  e2e/
    auth.cy.ts
    bills.cy.ts
    dashboard.cy.ts
  support/
    commands.ts
    e2e.ts
    component.ts
cypress.config.ts
```

**Modified:**
- `package.json` — add `cy:run`, `cy:open` scripts
- `src/db/index.ts` — prefer `TEST_DATABASE_URL` when set
