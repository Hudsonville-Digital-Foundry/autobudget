import { Link } from '@inertiajs/react';

import CheckInForm from '@/components/CheckInForm';
import PlanSummary, { StatusBadge } from '@/components/PlanSummary';
import { ButtonLink, PageHeader, Panel } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { dayMonth, money, shortDate, weekday } from '@/lib/format';
import { cn } from '@/lib/utils';
import type { CheckIn, Member, Plan, SetAside } from '@/types';

interface Props {
    plan: Plan;
    members: Member[];
    set_asides: SetAside[];
    last_check_in: CheckIn | null;
    today: string;
}

export default function Home({ plan, set_asides, last_check_in, today }: Props) {
    const checkedInToday = last_check_in?.on === today;

    return (
        <AppLayout title="Home">
            <PageHeader title="Your bills account" actions={<StatusBadge status={plan.status} plan={plan} />} />

            <div className="grid gap-6 md:grid-cols-[3fr_2fr]">
                <Panel title="Next payday">
                    {set_asides.length === 0 ? (
                        <div className="space-y-3 text-sm text-muted-foreground">
                            <p>Add your bills and goals and Autobudget works out what to move each payday.</p>
                            <ButtonLink href="/set-asides">Add bills</ButtonLink>
                        </div>
                    ) : (
                        <PlanSummary plan={plan} />
                    )}
                </Panel>
                <Panel title="In the account">
                    <p className="text-3xl font-semibold tracking-tight tabular-nums">
                        {money(plan.estimated_balance)}
                    </p>
                    <p className="mt-1 text-sm text-muted-foreground">
                        {plan.balance_on === today
                            ? 'As of today.'
                            : `Estimated from your balance on ${shortDate(plan.balance_on)}, assuming every transfer since went in.`}
                    </p>
                    <dl className="mt-4 space-y-1 text-sm">
                        <div className="flex justify-between gap-2">
                            <dt className="text-muted-foreground">Cushion</dt>
                            <dd className="tabular-nums">{money(plan.cushion, true)}</dd>
                        </div>
                        {plan.covered_through && (
                            <div className="flex justify-between gap-2">
                                <dt className="text-muted-foreground">Covered through</dt>
                                <dd>{shortDate(plan.covered_through)}</dd>
                            </div>
                        )}
                    </dl>
                </Panel>
            </div>

            <Panel
                title="Payday check-in"
                description={
                    checkedInToday
                        ? 'You already checked in today. Save again if the balance changed.'
                        : 'After each payday, enter what the account holds so the plan starts from the real number.'
                }
                className="mt-6"
            >
                <CheckInForm today={today} />
            </Panel>

            <Panel title="Coming up" description="The next 60 days, with the balance after each." className="mt-6">
                {plan.timeline.length === 0 ? (
                    <p className="py-4 text-center text-sm text-muted-foreground">Nothing in the next 60 days.</p>
                ) : (
                    <ul className="divide-y">
                        {plan.timeline.map((event, i) => (
                            <li key={i} className="flex items-center gap-3 py-2.5 text-sm">
                                <span className="w-24 shrink-0 text-muted-foreground">
                                    {weekday(event.date)} {dayMonth(event.date)}
                                </span>
                                <span className="min-w-0 flex-1 truncate">
                                    {event.kind === 'payday' ? `${event.label}'s payday` : event.label}
                                </span>
                                <span
                                    className={cn(
                                        'w-24 text-right tabular-nums',
                                        event.kind === 'payday' ? 'text-success' : 'text-foreground',
                                    )}
                                >
                                    {event.kind === 'payday' ? '+' : '-'}
                                    {money(event.amount)}
                                </span>
                                <span
                                    className={cn(
                                        'w-24 text-right tabular-nums max-sm:hidden',
                                        event.balance < 0 ? 'text-destructive' : 'text-muted-foreground',
                                    )}
                                >
                                    {money(event.balance)}
                                </span>
                            </li>
                        ))}
                    </ul>
                )}
                <p className="mt-3 text-sm">
                    <Link href="/forecast" className="text-primary hover:underline">
                        See the year ahead
                    </Link>
                </p>
            </Panel>
        </AppLayout>
    );
}
