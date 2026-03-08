# Cypress Testing Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add Cypress component tests (BillForm, SignInPage, SignUpPage) and e2e tests (auth, bills, dashboard) backed by a real Postgres database via the Neon local Docker container.

**Architecture:** A `scripts/cy-run.ts` orchestrator starts the `ghcr.io/neondatabase/local-neon` Docker container (which bundles Postgres + the Neon HTTP proxy), runs Drizzle migrations, starts `next dev` with the test DB URL injected, then hands off to Cypress. `src/db/index.ts` is updated to prefer `TEST_DATABASE_URL` and point the Neon driver at the local proxy when `NEON_PROXY_URL` is set. Component tests run via Cypress's Next.js framework adapter with `cy.intercept` to stub auth API calls. E2e tests each create a unique user to avoid shared state.

**Tech Stack:** Cypress 13, testcontainers (Node.js), execa, `ghcr.io/neondatabase/local-neon` Docker image, `@neondatabase/serverless` neonConfig, Next.js 16 App Router

---

## Task 1: Install Dependencies

**Files:**
- Modify: `package.json`

**Step 1: Install Cypress and testcontainers**

```bash
bun add -d cypress testcontainers execa
```

**Step 2: Verify**

```bash
bunx cypress --version
```

Expected: prints Cypress version (13.x)

**Step 3: Commit**

```bash
git add package.json bun.lock
git commit -m "chore: add cypress, testcontainers, execa"
```

---

## Task 2: Update DB client to support test environment

**Files:**
- Modify: `src/db/index.ts`

Background: `@neondatabase/serverless` in HTTP mode sends queries to Neon's cloud endpoint by default. When `NEON_PROXY_URL` is set, we redirect those HTTP queries to the local Neon proxy container instead. `TEST_DATABASE_URL` replaces the production `DATABASE_URL`.

**Step 1: Read the current file first**

Read `src/db/index.ts` before editing (required by tooling).

**Step 2: Update the file**

```typescript
// src/db/index.ts
import { drizzle } from "drizzle-orm/neon-http"
import { neon, neonConfig } from "@neondatabase/serverless"
import { config } from "dotenv"

config({ path: ".env" })

// In test mode, redirect HTTP queries to the local Neon proxy container
// instead of the production Neon endpoint.
if (process.env.NEON_PROXY_URL) {
  neonConfig.fetchEndpoint = process.env.NEON_PROXY_URL
}

const sql = neon(process.env.TEST_DATABASE_URL ?? process.env.DATABASE_URL!)
export const db = drizzle({ client: sql })
```

**Step 3: Verify typecheck still passes**

```bash
bun run typecheck
```

Expected: no errors

**Step 4: Commit**

```bash
git add src/db/index.ts
git commit -m "feat: support TEST_DATABASE_URL and NEON_PROXY_URL for test environment"
```

---

## Task 3: Create the test orchestrator script

**Files:**
- Create: `scripts/cy-run.ts`

This script starts the Docker container, runs migrations, starts the Next.js dev server with test env vars, then invokes Cypress. It tears everything down when Cypress exits.

The `ghcr.io/neondatabase/local-neon` image ships Postgres + the Neon HTTP proxy together:
- Port **5432**: direct Postgres connection (used by Drizzle migrations)
- Port **4444**: HTTP proxy endpoint (used by `@neondatabase/serverless` at runtime)
- Default credentials: user `cloud_admin`, password `cloud_admin`, db `neondb`

**Step 1: Create `scripts/` directory**

```bash
mkdir -p scripts
```

**Step 2: Create the script**

```typescript
// scripts/cy-run.ts
import { GenericContainer, Wait } from 'testcontainers'
import { execa } from 'execa'
import { writeFileSync, unlinkSync, existsSync } from 'fs'

const open = process.argv.includes('--open')
const ENV_FILE = '.env.test.local'

async function waitForServer(url: string, timeout = 60_000) {
  const deadline = Date.now() + timeout
  while (Date.now() < deadline) {
    try {
      await fetch(url)
      return
    } catch {
      await new Promise(r => setTimeout(r, 500))
    }
  }
  throw new Error(`Server did not become ready at ${url} within ${timeout}ms`)
}

async function main() {
  console.log('[cy-run] Starting local-neon container...')
  const container = await new GenericContainer('ghcr.io/neondatabase/local-neon')
    .withExposedPorts(5432, 4444)
    .withWaitStrategy(Wait.forLogMessage('accepting connections'))
    .start()

  const pgPort = container.getMappedPort(5432)
  const proxyPort = container.getMappedPort(4444)
  const testDbUrl = `postgresql://cloud_admin:cloud_admin@localhost:${pgPort}/neondb`
  const neonProxyUrl = `http://localhost:${proxyPort}`

  console.log(`[cy-run] Container ready. Postgres: ${pgPort}, Proxy: ${proxyPort}`)

  // Run Drizzle migrations against the test DB (direct Postgres connection)
  console.log('[cy-run] Running migrations...')
  await execa('bun', ['run', 'db:migrate'], {
    env: { ...process.env, DATABASE_URL: testDbUrl },
    stdio: 'inherit',
  })

  // Start Next.js dev server with test env vars
  console.log('[cy-run] Starting Next.js dev server...')
  const server = execa('bun', ['run', 'dev'], {
    env: {
      ...process.env,
      TEST_DATABASE_URL: testDbUrl,
      NEON_PROXY_URL: neonProxyUrl,
    },
    stdio: 'inherit',
  })

  await waitForServer('http://localhost:3000')
  console.log('[cy-run] Dev server ready.')

  let exitCode = 0
  try {
    const cypressArgs = open
      ? ['cypress', 'open']
      : ['cypress', 'run']
    const result = await execa('bunx', cypressArgs, { stdio: 'inherit', reject: false })
    exitCode = result.exitCode ?? 0
  } finally {
    console.log('[cy-run] Shutting down...')
    server.kill()
    await container.stop()
    if (existsSync(ENV_FILE)) unlinkSync(ENV_FILE)
  }

  process.exit(exitCode)
}

main().catch(err => {
  console.error('[cy-run] Fatal error:', err)
  process.exit(1)
})
```

**Step 3: Add scripts to `package.json`**

Add to the `"scripts"` object:

```json
"cy:run": "tsx scripts/cy-run.ts",
"cy:open": "tsx scripts/cy-run.ts --open"
```

**Step 4: Commit**

```bash
git add scripts/cy-run.ts package.json
git commit -m "feat: add cypress test orchestrator with local-neon testcontainer"
```

---

## Task 4: Create `cypress.config.ts`

**Files:**
- Create: `cypress.config.ts`

**Step 1: Create the config**

```typescript
// cypress.config.ts
import { defineConfig } from 'cypress'

export default defineConfig({
  e2e: {
    baseUrl: 'http://localhost:3000',
    supportFile: 'cypress/support/e2e.ts',
    specPattern: 'cypress/e2e/**/*.cy.ts',
  },
  component: {
    devServer: {
      framework: 'next',
      bundler: 'webpack',
    },
    supportFile: 'cypress/support/component.ts',
    specPattern: 'cypress/component/**/*.cy.tsx',
  },
})
```

**Step 2: Commit**

```bash
git add cypress.config.ts
git commit -m "chore: add cypress config"
```

---

## Task 5: Create Cypress support files

**Files:**
- Create: `cypress/support/e2e.ts`
- Create: `cypress/support/component.ts`
- Create: `cypress/support/commands.ts`

**Step 1: Create `cypress/support/commands.ts`**

These custom commands handle the repetitive auth setup in e2e tests.

```typescript
// cypress/support/commands.ts
Cypress.Commands.add('signUp', (email: string, password: string, name = 'Test User') => {
  cy.visit('/sign-up')
  cy.get('input[id="name"]').type(name)
  cy.get('input[id="email"]').type(email)
  cy.get('input[id="password"]').type(password)
  cy.get('button[type="submit"]').click()
})

Cypress.Commands.add('signIn', (email: string, password: string) => {
  cy.visit('/sign-in')
  cy.get('input[id="email"]').type(email)
  cy.get('input[id="password"]').type(password)
  cy.get('button[type="submit"]').click()
})

declare global {
  namespace Cypress {
    interface Chainable {
      signUp(email: string, password: string, name?: string): Chainable<void>
      signIn(email: string, password: string): Chainable<void>
    }
  }
}
```

**Step 2: Create `cypress/support/e2e.ts`**

```typescript
// cypress/support/e2e.ts
import './commands'
```

**Step 3: Create `cypress/support/component.ts`**

```typescript
// cypress/support/component.ts
import { mount } from 'cypress/react18'

Cypress.Commands.add('mount', mount)

declare global {
  namespace Cypress {
    interface Chainable {
      mount: typeof mount
    }
  }
}
```

**Step 4: Commit**

```bash
git add cypress/support/
git commit -m "chore: add cypress support files and custom commands"
```

---

## Task 6: Component test — BillForm

**Files:**
- Create: `cypress/component/bill-form.cy.tsx`

The `BillForm` receives `onSubmit` as a prop so no server actions are involved. `useRouter().back()` is called on cancel — Cypress's Next.js adapter mocks `useRouter` automatically.

**Step 1: Create the test file**

```tsx
// cypress/component/bill-form.cy.tsx
import { BillForm } from '../../src/components/bill-form'

describe('BillForm', () => {
  const submitSpy = cy.stub().as('onSubmit')

  beforeEach(() => {
    submitSpy.reset()
    cy.mount(
      <BillForm
        onSubmit={async (data) => { submitSpy(data) }}
        submitLabel="Add Bill"
      />
    )
  })

  it('renders all required fields', () => {
    cy.get('input[name="name"]').should('exist')
    cy.get('input[name="amount"]').should('exist')
    cy.get('input[name="dueDay"]').should('exist')
    cy.get('input[name="startDate"]').should('exist')
    cy.contains('Add Bill').should('exist')
  })

  it('hides due months picker for monthly frequency (default)', () => {
    cy.contains('Due Months').should('not.exist')
  })

  it('shows due months picker when frequency is quarterly', () => {
    cy.get('[id="frequency"]').click()
    cy.contains('Quarterly').click()
    cy.contains('Due Months').should('exist')
    cy.contains('Jan').should('exist')
    cy.contains('Dec').should('exist')
  })

  it('hides due months picker when switching back to monthly', () => {
    cy.get('[id="frequency"]').click()
    cy.contains('Quarterly').click()
    cy.contains('Due Months').should('exist')
    cy.get('[id="frequency"]').click()
    cy.contains('Monthly').click()
    cy.contains('Due Months').should('not.exist')
  })

  it('toggles month button selection', () => {
    cy.get('[id="frequency"]').click()
    cy.contains('Annual').click()
    cy.contains('Jun').click()
    cy.contains('Jun').should('have.class', 'bg-primary')
    cy.contains('Jun').click()
    cy.contains('Jun').should('not.have.class', 'bg-primary')
  })

  it('calls onSubmit with correct shape on valid submit', () => {
    cy.get('input[name="name"]').type('Mortgage')
    cy.get('input[name="amount"]').type('2866.75')
    cy.get('input[name="dueDay"]').type('1')
    cy.get('input[name="startDate"]').type('2026-01-01')
    cy.contains('Add Bill').click()
    cy.get('@onSubmit').should('have.been.calledOnce')
    cy.get('@onSubmit').its('firstCall.args.0').should('deep.include', {
      name: 'Mortgage',
      amount: '2866.75',
      frequency: 'monthly',
      dueDay: 1,
    })
  })
})
```

**Step 2: Run component tests to verify**

```bash
bunx cypress run --component --spec "cypress/component/bill-form.cy.tsx"
```

Expected: all 6 tests pass

**Step 3: Commit**

```bash
git add cypress/component/bill-form.cy.tsx
git commit -m "test: add BillForm component tests"
```

---

## Task 7: Component test — SignInPage

**Files:**
- Create: `cypress/component/sign-in.cy.tsx`

`authClient.signIn.email` calls `POST /api/auth/sign-in/email`. Stub it with `cy.intercept`.

**Step 1: Create the test file**

```tsx
// cypress/component/sign-in.cy.tsx
import SignInPage from '../../src/app/(auth)/sign-in/page'

describe('SignInPage', () => {
  it('renders email, password fields and submit button', () => {
    cy.mount(<SignInPage />)
    cy.get('input[type="email"]').should('exist')
    cy.get('input[type="password"]').should('exist')
    cy.contains('Sign in').should('exist')
  })

  it('calls sign-in endpoint with credentials on submit', () => {
    cy.intercept('POST', '/api/auth/sign-in/email', {
      statusCode: 200,
      body: { user: { id: '1', email: 'test@test.com' }, session: {} },
    }).as('signIn')

    cy.mount(<SignInPage />)
    cy.get('input[type="email"]').type('test@test.com')
    cy.get('input[type="password"]').type('password123')
    cy.contains('Sign in').click()
    cy.wait('@signIn').its('request.body').should('include', { email: 'test@test.com' })
  })

  it('shows error message when sign-in fails', () => {
    cy.intercept('POST', '/api/auth/sign-in/email', {
      statusCode: 401,
      body: { error: { message: 'Invalid credentials' } },
    }).as('signInFail')

    cy.mount(<SignInPage />)
    cy.get('input[type="email"]').type('bad@test.com')
    cy.get('input[type="password"]').type('wrongpassword')
    cy.contains('Sign in').click()
    cy.wait('@signInFail')
    cy.contains('Invalid credentials').should('be.visible')
  })
})
```

**Step 2: Run component tests**

```bash
bunx cypress run --component --spec "cypress/component/sign-in.cy.tsx"
```

Expected: 3 tests pass

**Step 3: Commit**

```bash
git add cypress/component/sign-in.cy.tsx
git commit -m "test: add SignInPage component tests"
```

---

## Task 8: Component test — SignUpPage

**Files:**
- Create: `cypress/component/sign-up.cy.tsx`

**Step 1: Create the test file**

```tsx
// cypress/component/sign-up.cy.tsx
import SignUpPage from '../../src/app/(auth)/sign-up/page'

describe('SignUpPage', () => {
  it('renders name, email, password fields and submit button', () => {
    cy.mount(<SignUpPage />)
    cy.get('input[id="name"]').should('exist')
    cy.get('input[type="email"]').should('exist')
    cy.get('input[type="password"]').should('exist')
    cy.contains('Create account').should('exist')
  })

  it('calls sign-up endpoint with credentials on submit', () => {
    cy.intercept('POST', '/api/auth/sign-up/email', {
      statusCode: 200,
      body: { user: { id: '1', email: 'new@test.com' }, session: {} },
    }).as('signUp')

    cy.mount(<SignUpPage />)
    cy.get('input[id="name"]').type('Alice')
    cy.get('input[type="email"]').type('new@test.com')
    cy.get('input[type="password"]').type('password123')
    cy.contains('Create account').click()
    cy.wait('@signUp').its('request.body').should('include', {
      email: 'new@test.com',
      name: 'Alice',
    })
  })

  it('shows error message when sign-up fails', () => {
    cy.intercept('POST', '/api/auth/sign-up/email', {
      statusCode: 422,
      body: { error: { message: 'Email already in use' } },
    }).as('signUpFail')

    cy.mount(<SignUpPage />)
    cy.get('input[id="name"]').type('Bob')
    cy.get('input[type="email"]').type('existing@test.com')
    cy.get('input[type="password"]').type('password123')
    cy.contains('Create account').click()
    cy.wait('@signUpFail')
    cy.contains('Email already in use').should('be.visible')
  })
})
```

**Step 2: Run component tests**

```bash
bunx cypress run --component --spec "cypress/component/sign-up.cy.tsx"
```

Expected: 3 tests pass

**Step 3: Commit**

```bash
git add cypress/component/sign-up.cy.tsx
git commit -m "test: add SignUpPage component tests"
```

---

## Task 9: E2e test — Auth flows

**Files:**
- Create: `cypress/e2e/auth.cy.ts`

Each test uses a unique email (`user-${Date.now()}@test.com`) to prevent interference. The dev server + containers must be running (`bun run cy:run` or `bun run cy:open`).

**Step 1: Create the test file**

```typescript
// cypress/e2e/auth.cy.ts
function uniqueEmail() {
  return `user-${Date.now()}@test.com`
}

const PASSWORD = 'password123'

describe('Auth flows', () => {
  it('sign up redirects to /app with welcome prompt', () => {
    cy.signUp(uniqueEmail(), PASSWORD)
    cy.url().should('include', '/app')
    cy.contains('Welcome to Autobudget').should('be.visible')
  })

  it('sign in redirects to /app', () => {
    const email = uniqueEmail()
    cy.signUp(email, PASSWORD)
    cy.visit('/sign-out').then(() => {
      // Better Auth sign-out via API
      cy.request('POST', '/api/auth/sign-out')
    })
    cy.signIn(email, PASSWORD)
    cy.url().should('include', '/app')
  })

  it('sign out redirects to /sign-in', () => {
    cy.signUp(uniqueEmail(), PASSWORD)
    cy.url().should('include', '/app')
    cy.contains('Sign out').click()
    cy.url().should('include', '/sign-in')
  })

  it('unauthenticated visit to /app redirects to /sign-in', () => {
    cy.clearCookies()
    cy.visit('/app')
    cy.url().should('include', '/sign-in')
  })

  it('authenticated visit to /sign-in redirects to /app', () => {
    cy.signUp(uniqueEmail(), PASSWORD)
    cy.url().should('include', '/app')
    cy.visit('/sign-in')
    cy.url().should('include', '/app')
  })
})
```

**Step 2: Run with orchestrator**

```bash
bun run cy:run --spec "cypress/e2e/auth.cy.ts"
```

Expected: 5 tests pass

**Step 3: Commit**

```bash
git add cypress/e2e/auth.cy.ts
git commit -m "test: add auth e2e tests"
```

---

## Task 10: E2e test — Bills CRUD

**Files:**
- Create: `cypress/e2e/bills.cy.ts`

**Step 1: Create the test file**

```typescript
// cypress/e2e/bills.cy.ts
function uniqueEmail() {
  return `bills-${Date.now()}@test.com`
}

const PASSWORD = 'password123'

describe('Bills CRUD', () => {
  beforeEach(() => {
    cy.signUp(uniqueEmail(), PASSWORD)
    cy.url().should('include', '/app')
  })

  it('adds a monthly bill and sees it in the table as Active', () => {
    cy.visit('/app/bills/new')
    cy.get('input[name="name"]').type('Internet')
    cy.get('input[name="amount"]').type('89.99')
    cy.get('input[name="dueDay"]').type('15')
    cy.get('input[name="startDate"]').type('2026-01-01')
    cy.contains('Add Bill').click()

    cy.url().should('include', '/app/bills')
    cy.contains('Internet').should('be.visible')
    cy.contains('Active').should('be.visible')
    cy.contains('$89.99').should('be.visible')
  })

  it('edits a bill name and sees the update in the table', () => {
    // Add a bill first
    cy.visit('/app/bills/new')
    cy.get('input[name="name"]').type('Old Name')
    cy.get('input[name="amount"]').type('50.00')
    cy.get('input[name="dueDay"]').type('1')
    cy.get('input[name="startDate"]').type('2026-01-01')
    cy.contains('Add Bill').click()

    // Edit it
    cy.contains('tr', 'Old Name').find('a[href*="/edit"]').click()
    cy.get('input[name="name"]').clear().type('New Name')
    cy.contains('Save Changes').click()

    cy.url().should('include', '/app/bills')
    cy.contains('New Name').should('be.visible')
    cy.contains('Old Name').should('not.exist')
  })

  it('pauses a bill and sees the Paused badge', () => {
    cy.visit('/app/bills/new')
    cy.get('input[name="name"]').type('Netflix')
    cy.get('input[name="amount"]').type('22.99')
    cy.get('input[name="dueDay"]').type('5')
    cy.get('input[name="startDate"]').type('2026-01-01')
    cy.contains('Add Bill').click()

    cy.contains('tr', 'Netflix').find('a[href*="/edit"]').click()
    cy.contains('Pause Bill').click()

    cy.url().should('include', '/app/bills')
    cy.contains('tr', 'Netflix').contains('Paused').should('be.visible')
  })

  it('deletes a bill and confirms it is removed from the table', () => {
    cy.visit('/app/bills/new')
    cy.get('input[name="name"]').type('ToDelete')
    cy.get('input[name="amount"]').type('10.00')
    cy.get('input[name="dueDay"]').type('10')
    cy.get('input[name="startDate"]').type('2026-01-01')
    cy.contains('Add Bill').click()

    cy.contains('tr', 'ToDelete').find('a[href*="/edit"]').click()
    cy.contains('Delete').click()

    cy.url().should('include', '/app/bills')
    cy.contains('ToDelete').should('not.exist')
  })
})
```

**Step 2: Run**

```bash
bun run cy:run --spec "cypress/e2e/bills.cy.ts"
```

Expected: 4 tests pass

**Step 3: Commit**

```bash
git add cypress/e2e/bills.cy.ts
git commit -m "test: add bills CRUD e2e tests"
```

---

## Task 11: E2e test — Dashboard

**Files:**
- Create: `cypress/e2e/dashboard.cy.ts`

**Step 1: Create the test file**

```typescript
// cypress/e2e/dashboard.cy.ts
function uniqueEmail() {
  return `dash-${Date.now()}@test.com`
}

const PASSWORD = 'password123'

describe('Dashboard', () => {
  beforeEach(() => {
    cy.signUp(uniqueEmail(), PASSWORD)
    cy.url().should('include', '/app')
  })

  it('shows Set Up Payroll prompt when no payroll settings exist', () => {
    cy.visit('/app')
    cy.contains('Set Up Payroll').should('be.visible')
    cy.contains('Welcome to Autobudget').should('be.visible')
  })

  it('shows DD amount card after payroll and bills are configured', () => {
    // Set up payroll
    cy.visit('/app/settings')
    cy.get('[id="frequency"]').click()
    cy.contains('Bi-weekly').click()
    cy.get('input[name="nextPayDate"]').type('2026-04-01')
    cy.contains('Save Settings').click()

    // Add a bill
    cy.visit('/app/bills/new')
    cy.get('input[name="name"]').type('Mortgage')
    cy.get('input[name="amount"]').type('2866.75')
    cy.get('input[name="dueDay"]').type('1')
    cy.get('input[name="startDate"]').type('2026-01-01')
    cy.contains('Add Bill').click()

    // Dashboard shows DD amount
    cy.visit('/app')
    cy.contains('Recommended direct deposit').should('be.visible')
    // DD amount should be non-zero (Mortgage $2866.75/mo ÷ 26 paychecks ≈ $1323.12)
    cy.get('[class*="font-mono"]').first().invoke('text').then(text => {
      const amount = parseFloat(text.replace(/[^0-9.]/g, ''))
      expect(amount).to.be.greaterThan(0)
    })
  })

  it('shows bill in Upcoming Bills card when due in next pay period', () => {
    // Set up payroll starting today so the period includes today's date
    const today = new Date()
    const nextPayDate = new Date(today)
    nextPayDate.setDate(today.getDate() + 1)
    const nextPayStr = nextPayDate.toISOString().split('T')[0]

    cy.visit('/app/settings')
    cy.get('[id="frequency"]').click()
    cy.contains('Monthly').click()
    cy.get('input[name="nextPayDate"]').type(nextPayStr)
    cy.contains('Save Settings').click()

    // Add a bill due on the 1st of next month (within the monthly period)
    const nextMonth = new Date(nextPayDate)
    nextMonth.setMonth(nextMonth.getMonth() + 1)

    cy.visit('/app/bills/new')
    cy.get('input[name="name"]').type('Rent')
    cy.get('input[name="amount"]').type('1500.00')
    cy.get('input[name="dueDay"]').type('1')
    cy.get('input[name="startDate"]').type('2026-01-01')
    cy.contains('Add Bill').click()

    cy.visit('/app')
    cy.contains('Upcoming Bills').should('be.visible')
    cy.contains('Rent').should('be.visible')
  })
})
```

**Step 2: Run**

```bash
bun run cy:run --spec "cypress/e2e/dashboard.cy.ts"
```

Expected: 3 tests pass

**Step 3: Commit**

```bash
git add cypress/e2e/dashboard.cy.ts
git commit -m "test: add dashboard e2e tests"
```

---

## Task 12: Final verification — run all Cypress tests

**Step 1: Run all tests together**

```bash
bun run cy:run
```

Expected: all component + e2e tests pass, clean exit

**Step 2: Confirm unit tests still pass**

```bash
bun run test
```

Expected: 21/21 passing

**Step 3: Commit**

```bash
git commit --allow-empty -m "chore: verify all cypress and vitest tests passing"
```
