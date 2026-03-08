import { getPayrollSettings, upsertPayrollSettings } from '@/app/actions/payroll'
import { getBufferGoal, upsertBufferGoal } from '@/app/actions/buffer'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { TooltipHint } from '@/components/tooltip-hint'

export default async function SettingsPage() {
  const [settings, bufferGoal] = await Promise.all([
    getPayrollSettings(),
    getBufferGoal(),
  ])

  async function saveSettings(formData: FormData) {
    'use server'
    const netPaycheck = formData.get('netPaycheck') as string
    await upsertPayrollSettings({
      frequency: formData.get('frequency') as 'weekly' | 'bi-weekly' | 'semi-monthly' | 'monthly',
      nextPayDate: formData.get('nextPayDate') as string,
      netPaycheck: netPaycheck !== '' ? netPaycheck : null,
      ddRoundUp: Number(formData.get('ddRoundUp') ?? 0),
    })
  }

  return (
    <div className="max-w-lg space-y-8">
      <div>
        <h1 className="text-2xl font-bold tracking-tight">Settings</h1>
        <p className="text-muted-foreground text-sm">Configure your payroll schedule.</p>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Payroll Schedule</CardTitle>
          <CardDescription>
            This determines how often you receive a paycheck and how we calculate your direct deposit split.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <form action={saveSettings} className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="frequency">Pay Frequency</Label>
              <Select name="frequency" defaultValue={settings?.frequency ?? 'bi-weekly'}>
                <SelectTrigger id="frequency">
                  <SelectValue placeholder="Select frequency" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="weekly">Weekly</SelectItem>
                  <SelectItem value="bi-weekly">Bi-weekly (every 2 weeks)</SelectItem>
                  <SelectItem value="semi-monthly">Semi-monthly (1st & 15th)</SelectItem>
                  <SelectItem value="monthly">Monthly</SelectItem>
                </SelectContent>
              </Select>
            </div>

            <div className="space-y-2">
              <Label htmlFor="nextPayDate">Next Pay Date</Label>
              <Input
                id="nextPayDate"
                name="nextPayDate"
                type="date"
                defaultValue={settings?.nextPayDate ?? ''}
                required
              />
            </div>

            <div className="space-y-2">
              <Label htmlFor="netPaycheck">Net Paycheck Amount ($) <span className="text-muted-foreground text-xs">(optional)</span></Label>
              <Input
                id="netPaycheck"
                name="netPaycheck"
                type="number"
                step="0.01"
                min="0"
                placeholder="Your take-home pay per paycheck"
                defaultValue={settings?.netPaycheck ?? ''}
              />
            </div>

            <div className="space-y-2">
              <Label htmlFor="ddRoundUp">Round Up DD to Nearest</Label>
              <Select name="ddRoundUp" defaultValue={String(settings?.ddRoundUp ?? 0)}>
                <SelectTrigger id="ddRoundUp">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="0">No rounding</SelectItem>
                  <SelectItem value="1">Nearest $1</SelectItem>
                  <SelectItem value="5">Nearest $5</SelectItem>
                  <SelectItem value="10">Nearest $10</SelectItem>
                </SelectContent>
              </Select>
            </div>

            <Button type="submit">Save Settings</Button>
          </form>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Bills Buffer Goal</CardTitle>
          <CardDescription>
            Build a cushion in your Bills account. The contribution amount is added to your DD split.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <form action={async (formData: FormData) => {
            'use server'
            await upsertBufferGoal({
              goalType: formData.get('goalType') as 'flat' | 'months',
              goalValue: formData.get('goalValue') as string,
              contributionPerPaycheck: formData.get('contributionPerPaycheck') as string,
              currentBalance: formData.get('currentBalance') as string,
            })
          }} className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="goalType" className="flex items-center">
                Goal Type
                <TooltipHint>
                  &quot;X months of bills&quot; sets your target as a multiple of your average monthly bill total.
                  For example, 2 months means you want 2× your monthly bills saved as a cushion.
                </TooltipHint>
              </Label>
              <Select name="goalType" defaultValue={bufferGoal?.goalType ?? 'months'}>
                <SelectTrigger id="goalType">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="months">X months of monthly bills</SelectItem>
                  <SelectItem value="flat">Flat dollar amount</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div className="space-y-2">
              <Label htmlFor="goalValue">Goal Value</Label>
              <Input id="goalValue" name="goalValue" type="number" step="0.01" min="0"
                placeholder="e.g. 6 for 6 months, or 10000 for flat"
                defaultValue={bufferGoal?.goalValue ?? ''} required />
            </div>
            <div className="space-y-2">
              <Label htmlFor="contributionPerPaycheck">Contribution per Paycheck ($)</Label>
              <Input id="contributionPerPaycheck" name="contributionPerPaycheck" type="number" step="0.01" min="0"
                defaultValue={bufferGoal?.contributionPerPaycheck ?? ''} required />
            </div>
            <div className="space-y-2">
              <Label htmlFor="currentBalance">Current Bills Account Balance ($)</Label>
              <Input id="currentBalance" name="currentBalance" type="number" step="0.01" min="0"
                defaultValue={bufferGoal?.currentBalance ?? '0'} required />
            </div>
            <Button type="submit">Save Buffer Goal</Button>
          </form>
        </CardContent>
      </Card>
    </div>
  )
}
