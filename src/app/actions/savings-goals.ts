'use server'

import { db } from '@/db'
import { savingsGoals } from '@/db/schema'
import { auth } from '@/lib/auth'
import { headers } from 'next/headers'
import { eq, and } from 'drizzle-orm'
import { revalidatePath } from 'next/cache'

async function requireUser() {
  const session = await auth.api.getSession({ headers: await headers() })
  if (!session?.user) throw new Error('Unauthorized')
  return session.user
}

export async function getGoals() {
  const user = await requireUser()
  return db.select().from(savingsGoals).where(eq(savingsGoals.userId, user.id))
}

export type GoalFormData = {
  name: string
  targetAmount: string
  currentBalance: string
  contributionPerPaycheck: string
}

export async function upsertGoal(id: string | null, data: GoalFormData) {
  const user = await requireUser()

  if (id) {
    await db
      .update(savingsGoals)
      .set({
        name: data.name,
        targetAmount: data.targetAmount,
        currentBalance: data.currentBalance,
        contributionPerPaycheck: data.contributionPerPaycheck,
      })
      .where(and(eq(savingsGoals.id, id), eq(savingsGoals.userId, user.id)))
  } else {
    await db.insert(savingsGoals).values({
      userId: user.id,
      name: data.name,
      targetAmount: data.targetAmount,
      currentBalance: data.currentBalance,
      contributionPerPaycheck: data.contributionPerPaycheck,
    })
  }

  revalidatePath('/app/goals')
  revalidatePath('/app')
}

export async function deleteGoal(id: string) {
  const user = await requireUser()
  await db.delete(savingsGoals).where(and(eq(savingsGoals.id, id), eq(savingsGoals.userId, user.id)))
  revalidatePath('/app/goals')
  revalidatePath('/app')
}
