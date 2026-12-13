import { PageHeader, Panel } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { money, monthName, shortDate } from '@/lib/format';
import { cn } from '@/lib/utils';
import type { MonthTotal, Paycheck, SteadyChange } from '@/types';

export default function Forecast({
    months,
    cushion,
    paychecks,
    steady,
    changes = [],
}: {
    months: MonthTotal[];
    cushion: number;
    paychecks: Paycheck[];
    steady: number;
    changes?: SteadyChange[];
}) {
    const highest = Math.max(1, ...months.map((month) => month.end), cushion);
    const catchUp = paychecks.filter((paycheck) => paycheck.catch_up > 0);

    return (
        <AppLayout title="Forecast">
            <PageHeader
                title="The year ahead"
                description="Where the account should stand each month if every transfer goes in as planned."
            />
            <Panel
                title="Month by month"
                description={`The balance at the end of each month. Amber months dip below your ${money(cushion, true)} cushion for a little while as it builds back up. The plan already counts on that.`}
            >
                <ul className="space-y-3">
                    {months.map((month) => (
                        <li
                            key={month.month}
                            className="grid grid-cols-[8rem_1fr_6rem] items-center gap-3 text-sm max-sm:grid-cols-[6rem_1fr_5rem]"
                        >
                            <span className="text-muted-foreground">{monthName(month.month)}</span>
                            <div className="relative h-3 rounded-full bg-muted" aria-hidden="true">
                                <div
                                    className={cn(
                                        'absolute inset-y-0 left-0 rounded-full',
                                        month.lowest < cushion ? 'bg-warning/60' : 'bg-primary/70',
                                    )}
                                    style={{ width: `${Math.max(2, (Math.max(0, month.end) / highest) * 100)}%` }}
                                />
                            </div>
                            <span className="text-right tabular-nums">
                                {money(month.end, true)}
                                {month.lowest < cushion && (
                                    <span className="block text-xs text-muted-foreground">
                                        low {money(month.lowest, true)}
                                    </span>
                                )}
                            </span>
                        </li>
                    ))}
                </ul>
            </Panel>
            {changes.length > 0 && (
                <Panel
                    title="Plans ending"
                    description={`Payment plans and loans with a last payment. Each one that finishes lowers the steady transfer, ${money(steady)} a payday today.`}
                    className="mt-6"
                >
                    <ul className="divide-y">
                        {changes.map((change) => (
                            <li key={change.on} className="flex flex-wrap items-baseline gap-x-4 gap-y-1 py-3 text-sm">
                                <span className="w-28 text-muted-foreground">From {shortDate(change.on)}</span>
                                <span className="min-w-0 flex-1">{change.ending.join(', ')} paid off</span>
                                <span className="text-right tabular-nums">
                                    {money(change.to)} a payday
                                    <span className="block text-xs text-success">{money(change.to - change.from)}</span>
                                </span>
                            </li>
                        ))}
                    </ul>
                </Panel>
            )}
            {catchUp.length > 0 && (
                <Panel
                    title="Catch-up"
                    description="Paychecks that carry extra until the account is caught up."
                    className="mt-6"
                >
                    <p className="text-sm text-muted-foreground">
                        {catchUp.length} {catchUp.length === 1 ? 'paycheck carries' : 'paychecks carry'} a total of{' '}
                        {money(catchUp.reduce((sum, paycheck) => sum + paycheck.catch_up, 0))} in catch-up.
                    </p>
                </Panel>
            )}
        </AppLayout>
    );
}
