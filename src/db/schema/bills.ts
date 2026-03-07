import {
  pgTable, pgEnum, text, numeric, integer, boolean, date, timestamp
} from "drizzle-orm/pg-core"
import { user } from "./auth"

export const billFrequencyEnum = pgEnum("bill_frequency", [
  "weekly", "bi-weekly", "semi-monthly", "monthly",
  "quarterly", "semi-annual", "annual",
])

export const bills = pgTable("bills", {
  id: text("id").primaryKey().$defaultFn(() => crypto.randomUUID()),
  userId: text("user_id").notNull().references(() => user.id, { onDelete: "cascade" }),
  name: text("name").notNull(),
  biller: text("biller"),
  amount: numeric("amount", { precision: 10, scale: 2 }).notNull(),
  frequency: billFrequencyEnum("frequency").notNull(),
  dueDay: integer("due_day").notNull(), // 1–31, day of month payment is due
  dueMonths: integer("due_months").array(), // null = every applicable period; [1,4,7,10] = Jan/Apr/Jul/Oct
  startDate: date("start_date").notNull(),
  notes: text("notes"),
  category: text("category"),
  isActive: boolean("is_active").default(true).notNull(),
  isDraft: boolean("is_draft").default(false).notNull(),
  createdAt: timestamp("created_at").defaultNow().notNull(),
  updatedAt: timestamp("updated_at").defaultNow().$onUpdate(() => new Date()).notNull(),
})

export type Bill = typeof bills.$inferSelect
export type NewBill = typeof bills.$inferInsert
