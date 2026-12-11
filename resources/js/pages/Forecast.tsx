import { PageHeader, Panel } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { money, monthName } from '@/lib/format';
import { cn } from '@/lib/utils';
import type { MonthTotal, Paycheck } from '@/types';

export default function Forecast({
    months,
    cushion,
    paychecks,
}: {
    months: MonthTotal[];
    cushion: number;
    paychecks: Paycheck[];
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
                description={`The balance at the end of each month. Amber months dip below your ${money(cushion, true)} cushion at some point in the month while it builds.`}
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
                                        month.lowest < cushion ? 'bg-warning' : 'bg-primary/70',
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
