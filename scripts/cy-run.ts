// scripts/cy-run.ts
import { GenericContainer, Wait } from 'testcontainers'
import { execa } from 'execa'
const open = process.argv.includes('--open')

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
  console.log('[cy-run] Starting postgres container...')
  const container = await new GenericContainer('postgres:16-alpine')
    .withExposedPorts(5432)
    .withEnvironment({
      POSTGRES_USER: 'postgres',
      POSTGRES_PASSWORD: 'postgres',
      POSTGRES_DB: 'autobudget_test',
    })
    .withWaitStrategy(Wait.forLogMessage('database system is ready to accept connections'))
    .start()

  const pgPort = container.getMappedPort(5432)
  const testDbUrl = `postgresql://postgres:postgres@localhost:${pgPort}/autobudget_test`

  console.log(`[cy-run] Container ready on port ${pgPort}`)

  // Run Drizzle migrations against the test DB
  console.log('[cy-run] Running migrations...')
  await execa('bun', ['run', 'db:migrate'], {
    env: { ...process.env, DATABASE_URL: testDbUrl },
    stdio: 'inherit',
  })

  // Start Next.js dev server with test DB URL
  console.log('[cy-run] Starting Next.js dev server...')
  const server = execa('bun', ['run', 'dev'], {
    env: {
      ...process.env,
      TEST_DATABASE_URL: testDbUrl,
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
  }

  process.exit(exitCode)
}

main().catch(err => {
  console.error('[cy-run] Fatal error:', err)
  process.exit(1)
})
