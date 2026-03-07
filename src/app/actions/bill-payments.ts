'use server'

import { db } from '@/db'
import { billPayments } from '@/db/schema'
import { auth } from '@/lib/auth'
import { headers } from 'next/headers'
import { eq, and, asc } from 'drizzle-orm'
import { revalidatePath } from 'next/cache'

async function requireUser() {
  const session = await auth.api.getSession({ headers: await headers() })
  if (!session?.user) throw new Error('Unauthorized')
  return session.user
}

export async function getPaymentsForBill(billId: string) {
  const user = await requireUser()
  return db
    .select()
    .from(billPayments)
    .where(and(eq(billPayments.billId, billId), eq(billPayments.userId, user.id)))
    .orderBy(asc(billPayments.paidDate))
}

export async function logPayment(billId: string, paidDate: string, amount: string) {
  const user = await requireUser()
  await db.insert(billPayments).values({ billId, userId: user.id, paidDate, amount })
  revalidatePath(`/app/bills/${billId}/payments`)
}

export async function deletePayment(id: string) {
  const user = await requireUser()
  await db.delete(billPayments).where(and(eq(billPayments.id, id), eq(billPayments.userId, user.id)))
}
