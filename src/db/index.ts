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
