import { getGoals, upsertGoal, deleteGoal } from '@/app/actions/savings-goals'
import { getPayrollSettings } from '@/app/actions/payroll'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Progress } from '@/components/ui/progress'

export default async function GoalsPage() {
  const [goals, settings] = await Promise.all([getGoals(), getPayrollSettings()])

  const periodLabel = settings
    ? ({ weekly: 'week', 'bi-weekly': 'paycheck', 'semi-monthly': 'paycheck', monthly: 'month' } as Record<string, string>)[settings.frequency] ?? 'paycheck'
    : 'paycheck'

  return (
    <div className="space-y-6 max-w-3xl">
      <div>
        <h1 className="text-2xl font-bold tracking-tight">Savings Goals</h1>
        <p className="text-sm text-muted-foreground">
          Each goal&apos;s contribution is added to your direct deposit split.
        </p>
      </div>

      {goals.length > 0 && (
        <div className="grid sm:grid-cols-2 gap-6">
          {goals.map(goal => {
            const current = Number(goal.currentBalance)
            const target = Number(goal.targetAmount)
            const progress = target > 0 ? Math.min((current / target) * 100, 100) : 0
            const remaining = Math.max(0, target - current)
            const contribution = Number(goal.contributionPerPaycheck)
            const periodsLeft = contribution > 0 ? Math.ceil(remaining / contribution) : null

            return (
              <Card key={goal.id}>
                <CardHeader className="pb-2">
                  <div className="flex items-start justify-between">
                    <CardTitle className="text-base">{goal.name}</CardTitle>
                    <form action={async () => {
                      'use server'
                      await deleteGoal(goal.id)
                    }}>
                      <Button type="submit" variant="ghost" size="sm" className="text-muted-foreground hover:text-destructive h-auto py-0">
                        Remove
                      </Button>
                    </form>
                  </div>
                </CardHeader>
                <CardContent className="space-y-3">
                  <Progress value={progress} className="h-2" />
                  <div className="flex justify-between text-sm">
                    <span className="text-muted-foreground">${current.toFixed(2)} saved</span>
                    <span className="font-medium">${target.toFixed(2)} goal</span>
                  </div>
                  <p className="text-xs text-muted-foreground">
                    ${contribution.toFixed(2)} / {periodLabel}
                    {periodsLeft !== null && periodsLeft > 0 && ` · ~${periodsLeft} paychecks to go`}
                    {progress >= 100 && ' · Goal reached!'}
                  </p>

                  {/* Inline edit form */}
                  <details className="text-sm">
                    <summary className="cursor-pointer text-muted-foreground hover:text-foreground">Edit</summary>
                    <form
                      action={async (formData: FormData) => {
                        'use server'
                        await upsertGoal(goal.id, {
                          name: formData.get('name') as string,
                          targetAmount: formData.get('targetAmount') as string,
                          currentBalance: formData.get('currentBalance') as string,
                          contributionPerPaycheck: formData.get('contributionPerPaycheck') as string,
                        })
                      }}
                      className="mt-3 space-y-3"
                    >
                      <div className="grid grid-cols-2 gap-2">
                        <div className="space-y-1">
                          <Label className="text-xs">Goal name</Label>
                          <Input name="name" defaultValue={goal.name} required />
                        </div>
                        <div className="space-y-1">
                          <Label className="text-xs">Target ($)</Label>
                          <Input name="targetAmount" type="number" step="0.01" min="0" defaultValue={goal.targetAmount} required />
                        </div>
                        <div className="space-y-1">
                          <Label className="text-xs">Current balance ($)</Label>
                          <Input name="currentBalance" type="number" step="0.01" min="0" defaultValue={goal.currentBalance} required />
                        </div>
                        <div className="space-y-1">
                          <Label className="text-xs">Contribution / {periodLabel} ($)</Label>
                          <Input name="contributionPerPaycheck" type="number" step="0.01" min="0" defaultValue={goal.contributionPerPaycheck} required />
                        </div>
                      </div>
                      <Button type="submit" size="sm">Save</Button>
                    </form>
                  </details>
                </CardContent>
              </Card>
            )
          })}
        </div>
      )}

      <Card className="bg-accent">
        <CardHeader>
          <CardTitle className="text-base">Add a Savings Goal</CardTitle>
        </CardHeader>
        <CardContent>
          <form
            action={async (formData: FormData) => {
              'use server'
              await upsertGoal(null, {
                name: formData.get('name') as string,
                targetAmount: formData.get('targetAmount') as string,
                currentBalance: formData.get('currentBalance') as string,
                contributionPerPaycheck: formData.get('contributionPerPaycheck') as string,
              })
            }}
            className="space-y-3"
          >
            <div className="grid grid-cols-2 gap-2">
              <div className="space-y-1 col-span-2">
                <Label>Goal name</Label>
                <Input name="name" placeholder="e.g. Family vacation, Emergency fund" required />
              </div>
              <div className="space-y-1">
                <Label>Target amount ($)</Label>
                <Input name="targetAmount" type="number" step="0.01" min="0" placeholder="5000" required />
              </div>
              <div className="space-y-1">
                <Label>Current balance ($)</Label>
                <Input name="currentBalance" type="number" step="0.01" min="0" placeholder="0" defaultValue="0" required />
              </div>
              <div className="space-y-1 col-span-2">
                <Label>Contribution per {periodLabel} ($)</Label>
                <Input name="contributionPerPaycheck" type="number" step="0.01" min="0" placeholder="100" required />
              </div>
            </div>
            <Button type="submit">Add Goal</Button>
          </form>
        </CardContent>
      </Card>
    </div>
  )
}
