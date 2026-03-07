import { pgTable, text, numeric, timestamp } from 'drizzle-orm/pg-core'
import { user } from './auth'

export const savingsGoals = pgTable('savings_goals', {
  id: text('id').primaryKey().$defaultFn(() => crypto.randomUUID()),
  userId: text('user_id').notNull().references(() => user.id, { onDelete: 'cascade' }),
  name: text('name').notNull(),
  targetAmount: numeric('target_amount', { precision: 10, scale: 2 }).notNull(),
  currentBalance: numeric('current_balance', { precision: 10, scale: 2 }).default('0').notNull(),
  contributionPerPaycheck: numeric('contribution_per_paycheck', { precision: 10, scale: 2 }).notNull(),
  createdAt: timestamp('created_at').defaultNow().notNull(),
})

export type SavingsGoal = typeof savingsGoals.$inferSelect
export type NewSavingsGoal = typeof savingsGoals.$inferInsert
