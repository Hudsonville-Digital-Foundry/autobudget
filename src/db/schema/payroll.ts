import {
  pgTable, pgEnum, text, numeric, integer, date, timestamp
} from "drizzle-orm/pg-core"
import { user } from "./auth"

export const payrollFrequencyEnum = pgEnum("payroll_frequency", [
  "weekly", "bi-weekly", "semi-monthly", "monthly",
])

export const bufferGoalTypeEnum = pgEnum("buffer_goal_type", ["flat", "months"])

export const payrollSettings = pgTable("payroll_settings", {
  id: text("id").primaryKey().$defaultFn(() => crypto.randomUUID()),
  userId: text("user_id").notNull().unique().references(() => user.id, { onDelete: "cascade" }),
  frequency: payrollFrequencyEnum("frequency").notNull(),
  nextPayDate: date("next_pay_date").notNull(),
  netPaycheck: numeric("net_paycheck", { precision: 10, scale: 2 }),
  ddRoundUp: integer("dd_round_up").default(0).notNull(),
  createdAt: timestamp("created_at").defaultNow().notNull(),
  updatedAt: timestamp("updated_at").defaultNow().$onUpdate(() => new Date()).notNull(),
})

export const bufferGoals = pgTable("buffer_goals", {
  id: text("id").primaryKey().$defaultFn(() => crypto.randomUUID()),
  userId: text("user_id").notNull().unique().references(() => user.id, { onDelete: "cascade" }),
  goalType: bufferGoalTypeEnum("goal_type").notNull(), // "flat" = dollar amount, "months" = X months of bills
  goalValue: numeric("goal_value", { precision: 10, scale: 2 }).notNull(),
  contributionPerPaycheck: numeric("contribution_per_paycheck", { precision: 10, scale: 2 }).notNull(),
  currentBalance: numeric("current_balance", { precision: 10, scale: 2 }).default("0").notNull(),
  createdAt: timestamp("created_at").defaultNow().notNull(),
  updatedAt: timestamp("updated_at").defaultNow().$onUpdate(() => new Date()).notNull(),
})

export type PayrollSettings = typeof payrollSettings.$inferSelect
export type NewPayrollSettings = typeof payrollSettings.$inferInsert
export type BufferGoal = typeof bufferGoals.$inferSelect
export type NewBufferGoal = typeof bufferGoals.$inferInsert
