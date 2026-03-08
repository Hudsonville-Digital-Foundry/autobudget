'use server'

import { db } from '@/db'
import { bufferGoals } from '@/db/schema'
import { auth } from '@/lib/auth'
import { headers } from 'next/headers'
import { eq } from 'drizzle-orm'
import { revalidatePath } from 'next/cache'

async function requireUser() {
  const session = await auth.api.getSession({ headers: await headers() })
  if (!session?.user) throw new Error('Unauthorized')
  return session.user
}

export async function getBufferGoal() {
  const user = await requireUser()
  const [goal] = await db.select().from(bufferGoals).where(eq(bufferGoals.userId, user.id))
  return goal ?? null
}

export async function upsertBufferGoal(data: {
  goalType: 'flat' | 'months'
  goalValue: string
  contributionPerPaycheck: string
  currentBalance: string
}) {
  const user = await requireUser()

  await db
    .insert(bufferGoals)
    .values({ userId: user.id, ...data })
    .onConflictDoUpdate({
      target: bufferGoals.userId,
      set: data,
    })

  revalidatePath('/app')
}

export async function updateBufferBalance(currentBalance: string) {
  const user = await requireUser()

  await db
    .update(bufferGoals)
    .set({ currentBalance })
    .where(eq(bufferGoals.userId, user.id))

  revalidatePath('/app')
}
