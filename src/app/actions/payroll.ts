'use server'

import { db } from '@/db'
import { payrollSettings } from '@/db/schema'
import { auth } from '@/lib/auth'
import { headers } from 'next/headers'
import { eq } from 'drizzle-orm'
import { revalidatePath } from 'next/cache'

async function requireUser() {
  const session = await auth.api.getSession({ headers: await headers() })
  if (!session?.user) throw new Error('Unauthorized')
  return session.user
}

export async function getPayrollSettings() {
  const user = await requireUser()
  const [settings] = await db
    .select()
    .from(payrollSettings)
    .where(eq(payrollSettings.userId, user.id))
  return settings ?? null
}

export async function upsertPayrollSettings(data: {
  frequency: 'weekly' | 'bi-weekly' | 'semi-monthly' | 'monthly'
  nextPayDate: string // ISO date string YYYY-MM-DD
  netPaycheck?: string | null
  ddRoundUp?: number
}) {
  const user = await requireUser()

  await db
    .insert(payrollSettings)
    .values({ userId: user.id, ...data })
    .onConflictDoUpdate({
      target: payrollSettings.userId,
      set: {
        frequency: data.frequency,
        nextPayDate: data.nextPayDate,
        netPaycheck: data.netPaycheck ?? null,
        ddRoundUp: data.ddRoundUp ?? 0,
      },
    })

  revalidatePath('/app')
  revalidatePath('/app/settings')
}
