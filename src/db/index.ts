// src/db/index.ts
import { drizzle } from "drizzle-orm/neon-http"
import { neon } from "@neondatabase/serverless"
import { config } from "dotenv"

config({ path: ".env" })

function createDb() {
  if (process.env.TEST_DATABASE_URL) {
    // In test mode, use node-postgres against a plain Postgres container
    // (no Neon HTTP proxy needed).
    // eslint-disable-next-line @typescript-eslint/no-require-imports
    const { drizzle: pgDrizzle } = require("drizzle-orm/node-postgres")
    // eslint-disable-next-line @typescript-eslint/no-require-imports
    const { Pool } = require("pg")
    return pgDrizzle(new Pool({ connectionString: process.env.TEST_DATABASE_URL })) as ReturnType<typeof drizzle>
  }
  return drizzle({ client: neon(process.env.DATABASE_URL!) })
}

export const db = createDb()
