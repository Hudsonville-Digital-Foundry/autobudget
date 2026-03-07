import { pgTable, text, numeric, date, timestamp } from 'drizzle-orm/pg-core'
import { user } from './auth'
import { bills } from './bills'

export const billPayments = pgTable('bill_payments', {
  id: text('id').primaryKey().$defaultFn(() => crypto.randomUUID()),
  billId: text('bill_id').notNull().references(() => bills.id, { onDelete: 'cascade' }),
  userId: text('user_id').notNull().references(() => user.id, { onDelete: 'cascade' }),
  paidDate: date('paid_date').notNull(),
  amount: numeric('amount', { precision: 10, scale: 2 }).notNull(),
  createdAt: timestamp('created_at').defaultNow().notNull(),
})

export type BillPayment = typeof billPayments.$inferSelect
export type NewBillPayment = typeof billPayments.$inferInsert
