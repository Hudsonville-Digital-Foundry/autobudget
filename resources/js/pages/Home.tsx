import { Link, router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import CheckInForm from '@/components/CheckInForm';
import PlanSummary, { StatusBadge } from '@/components/PlanSummary';
import { SpendingRow, spendingNote } from '@/components/Spending';
import { Button, ButtonLink, Checkbox, PageHeader, Panel } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { dayMonth, money, shortDate, weekday } from '@/lib/format';
import { cn } from '@/lib/utils';
import type { CheckIn, Member, Plan, SetAside, SetAsideSpending, SharedProps, Status, Todo } from '@/types';

interface Props {
    plan: Plan;
    members: Member[];
    set_asides: SetAside[];
    last_check_in: CheckIn | null;
    today: string;
    others: { id: number; name: string; status: Status; short_by: number; ahead_by: number; needed_now: number }[];
    todos: Todo[];
    spending: SetAsideSpending[];
}

export default function Home({ plan, members, set_asides, last_check_in, today, others, todos, spending }: Props) {
    const checkedInToday = last_check_in?.on === today;
    const { budgets = [], current_budget, auth } = usePage<SharedProps>().props;
    const name = budgets.find((budget) => budget.id === current_budget)?.name ?? 'Your bills account';
    const [showAll, setShowAll] = useState(false);
    const timeline = showAll ? plan.timeline : plan.timeline.slice(0, 10);

    return (
        <AppLayout title="Home">
            <PageHeader
                title={greeting(auth.user?.name)}
                description={
                    set_asides.length === 0 ? 'Let’s get your bills in, one at a time.' : reassurance(plan, name)
                }
                actions={<StatusBadge status={plan.status} plan={plan} />}
            />

            <div className="grid gap-6 md:grid-cols-[3fr_2fr]">
                <Panel title={budgets.length > 1 ? `Next payday for ${name}` : 'Next payday'}>
                    {set_asides.length === 0 ? (
                        <div className="space-y-3 text-sm text-muted-foreground">
                            <p>Add your bills and goals and Autobudget works out what to transfer each payday.</p>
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

            {todos.some((todo) => !todo.done_at) && <TodoPanel todos={todos} />}

            <SpendingPanel spending={spending} />

            {plan.split_changes.length > 0 && (
                <Panel
                    title="Change a direct-deposit split"
                    description="A split that matches the steady amount means nothing to catch up and nothing piling up."
                    className="mt-6"
                >
                    <ul className="space-y-2 text-sm">
                        {plan.split_changes.map((change) => (
                            <li key={change.member_id}>
                                {change.split < change.steady ? 'Raise' : 'Lower'} {change.name}'s split into this
                                account from {money(change.split)} to {money(change.steady)} a paycheck.
                            </li>
                        ))}
                    </ul>
                </Panel>
            )}

            {plan.cushion_hint > 0 && (
                <Panel
                    title="Raise the cushion"
                    description="Someone's pay here varies from check to check."
                    className="mt-6"
                >
                    <p className="text-sm">
                        A cushion of at least {money(plan.cushion_hint, true)} covers a short week, when a transfer
                        comes in light, without touching a bill.{' '}
                        <Link href="/settings" className="text-primary hover:underline">
                            Change the cushion
                        </Link>
                    </p>
                </Panel>
            )}

            {plan.cards.length > 0 && (
                <Panel
                    title="Credit cards"
                    description="The cards this budget’s bills go on, paid in full by autopay."
                    className="mt-6"
                >
                    <ul className="divide-y">
                        {plan.cards.map((card) => (
                            <li key={card.id} className="flex flex-wrap items-center gap-x-4 gap-y-1 py-2.5 text-sm">
                                <span className="min-w-0 flex-1 font-medium">{card.name}</span>
                                <span className="tabular-nums">
                                    Autopay {money(card.payment)} on {shortDate(card.payment_on)}
                                </span>
                                <span className="w-full text-muted-foreground sm:w-auto">
                                    {card.payment_closed_on === card.closes_on
                                        ? `${money(card.statement)} expected on the statement closing ${shortDate(card.closes_on)}`
                                        : `For the statement closed ${shortDate(card.payment_closed_on)}. Then ${money(card.statement)} on the one closing ${shortDate(card.closes_on)}, paid ${shortDate(card.statement_paid_on)}`}
                                </span>
                            </li>
                        ))}
                    </ul>
                </Panel>
            )}

            <Panel
                title="Payday check-in"
                description={
                    checkedInToday
                        ? 'You already checked in today. Save again if the balance changed.'
                        : 'After each payday, glance at the account and enter what it holds. The plan starts fresh from the real number.'
                }
                className="mt-6"
            >
                <CheckInForm today={today} members={members} />
            </Panel>

            <Panel title="Coming up" description="The next 60 days, with the balance after each." className="mt-6">
                {plan.timeline.length === 0 ? (
                    <p className="py-4 text-center text-sm text-muted-foreground">
                        Nothing due in the next 60 days. Enjoy the quiet.
                    </p>
                ) : (
                    <ul className="divide-y">
                        {timeline.map((event, i) => (
                            <li key={i} className="flex items-center gap-3 py-2.5 text-sm">
                                <span className="w-24 shrink-0 text-muted-foreground">
                                    {weekday(event.date)} {dayMonth(event.date)}
                                </span>
                                <span className="min-w-0 flex-1 truncate">
                                    {event.kind === 'payday' ? `${event.label}'s payday` : event.label}
                                    {event.paid > 0 && (
                                        <span className="text-muted-foreground">
                                            {' '}
                                            ({money(event.paid)} already spent)
                                        </span>
                                    )}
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
                <p className="mt-3 flex flex-wrap gap-x-4 gap-y-1 text-sm">
                    {plan.timeline.length > timeline.length && (
                        <button type="button" onClick={() => setShowAll(true)} className="text-primary hover:underline">
                            Show all {plan.timeline.length}
                        </button>
                    )}
                    <Link href="/forecast" className="text-primary hover:underline">
                        See the year ahead
                    </Link>
                </p>
            </Panel>

            {others.length > 0 && (
                <Panel title="Your other budgets" className="mt-6">
                    <ul className="divide-y">
                        {others.map((other) => (
                            <li key={other.id} className="flex flex-wrap items-center gap-3 py-2.5 text-sm">
                                <span className="min-w-0 flex-1 font-medium">{other.name}</span>
                                {other.needed_now > 0 && (
                                    <span className="text-warning">Transfer {money(other.needed_now)} now</span>
                                )}
                                <StatusBadge status={other.status} plan={other} />
                                <Button
                                    size="sm"
                                    variant="ghost"
                                    onClick={() => router.put('/current-budget', { budget_id: other.id })}
                                >
                                    Open
                                </Button>
                            </li>
                        ))}
                    </ul>
                </Panel>
            )}
        </AppLayout>
    );
}

/** Spent against planned for the bills and goals that have spending, with any gentle heads-up. */
function SpendingPanel({ spending }: { spending: SetAsideSpending[] }) {
    const rows = spending.filter((row) => row.spent !== 0);
    if (rows.length === 0) return null;
    const notes = rows.map(spendingNote).filter((note): note is string => note !== null);

    return (
        <Panel
            title="Spending so far"
            description="From purchases matched to bills and goals."
            actions={
                <Link href="/spending" className="text-sm text-primary hover:underline">
                    Match purchases
                </Link>
            }
            className="mt-6"
        >
            {notes.length > 0 && (
                <ul className="mb-4 space-y-1 rounded-md bg-primary/10 px-3 py-2 text-sm">
                    {notes.map((note) => (
                        <li key={note}>{note}</li>
                    ))}
                </ul>
            )}
            <ul className="space-y-4">
                {rows.map((row) => (
                    <li key={row.id}>
                        <SpendingRow row={row} />
                    </li>
                ))}
            </ul>
        </Panel>
    );
}

/** Things to do at the bank after moving a bill or card to another budget, ticked off here. */
function TodoPanel({ todos }: { todos: Todo[] }) {
    return (
        <Panel
            title="To do at the bank"
            description="After moving things between budgets, these keep the money coming from the right account. Tick each one off once it’s done."
            className="mt-6"
        >
            <ul className="space-y-2">
                {todos.map((todo) => (
                    <li key={todo.id}>
                        <label className="flex items-start gap-2 text-sm">
                            <Checkbox
                                checked={!!todo.done_at}
                                onChange={(e) =>
                                    router.put(
                                        `/todos/${todo.id}`,
                                        { done: e.target.checked },
                                        { preserveScroll: true },
                                    )
                                }
                            />
                            <span className={cn(todo.done_at && 'text-muted-foreground line-through')}>
                                {todo.text}
                            </span>
                        </label>
                    </li>
                ))}
            </ul>
        </Panel>
    );
}

function greeting(name: string | undefined): string {
    const hour = new Date().getHours();
    const part = hour < 12 ? 'Good morning' : hour < 17 ? 'Good afternoon' : 'Good evening';
    const first = name?.split(' ')[0];

    return first ? `${part}, ${first}` : part;
}

/** One calm sentence on where things stand, so the first thing anyone reads is what it means. */
function reassurance(plan: Plan, name: string): string {
    if (plan.now_needed > 0)
        return `${name} needs a small top-up before the next payday. Everything after that is planned.`;
    if (plan.status === 'short')
        return `${name} is catching up gently. The next few paychecks carry a little extra, and every bill is planned for.`;
    if (plan.status === 'ahead') return `${name} has more than it needs right now. Nice work.`;

    return `${name} is on track. Every bill is covered by the usual transfers.`;
}
