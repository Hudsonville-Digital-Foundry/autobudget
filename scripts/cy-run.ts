// scripts/cy-run.ts
import { GenericContainer, Wait } from 'testcontainers'
import { execa } from 'execa'
import { existsSync, unlinkSync } from 'fs'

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
