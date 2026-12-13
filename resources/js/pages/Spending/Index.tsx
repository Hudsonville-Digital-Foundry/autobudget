import { Link, router } from '@inertiajs/react';
import { useState } from 'react';

import { MatchDialog, SpendingRow, spendingNote } from '@/components/Spending';
import { Badge, Button, PageHeader, Panel } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { dayMonth, money } from '@/lib/format';
import { useLiveHighlight } from '@/lib/live-highlight';
import { cn } from '@/lib/utils';
import type { BankTransaction, MatchRule, SetAsideOption, SetAsideSpending } from '@/types';

interface Props {
    spending: SetAsideSpending[];
    transactions: BankTransaction[];
    options: SetAsideOption[];
    rules: MatchRule[];
    connected: boolean;
    today: string;
}

export default function Spending({ spending, transactions, options, rules, connected }: Props) {
    const [matching, setMatching] = useState<BankTransaction | null>(null);
    const [all, setAll] = useState(false);
    const unmatched = transactions.filter((t) => t.matches.length === 0 && t.amount < 0);
    const shown = all ? transactions : unmatched;
    const notes = spending.map(spendingNote).filter((note): note is string => note !== null);
    const highlight = useLiveHighlight(transactions, (t) => t.id);

    return (
        <AppLayout title="Spending">
            <PageHeader
                title="Spending"
                description="What’s gone out for groceries, gifts, and the rest, next to what was planned. Match a purchase once and Autobudget keeps count."
            />

            {notes.length > 0 && (
                <ul className="mb-6 space-y-1 rounded-lg bg-primary/10 px-4 py-3 text-sm text-foreground">
                    {notes.map((note) => (
                        <li key={note}>{note}</li>
                    ))}
                </ul>
            )}

            <div className="space-y-6">
                <Panel
                    title="Spent so far"
                    description="Variable bills and goals, for the stretch up to each one’s next due date. What’s already spent from this account is already out, so the plan only sets aside the rest."
                >
                    {spending.length === 0 ? (
                        <p className="py-4 text-center text-sm text-muted-foreground">
                            Mark a bill as varying, or add a goal, and its spending shows here.
                        </p>
                    ) : (
                        <ul className="space-y-5">
                            {spending.map((row) => (
                                <li key={row.id}>
                                    <SpendingRow row={row} />
                                </li>
                            ))}
                        </ul>
                    )}
                </Panel>

                <Panel
                    title="Transactions"
                    description={
                        all
                            ? 'The last 45 days from bank sync.'
                            : 'Purchases from the last 45 days that aren’t matched to anything yet. Plenty of them never need to be.'
                    }
                    actions={
                        connected && (
                            <div className="flex rounded-md border p-0.5 text-sm" role="group">
                                {[false, true].map((value) => (
                                    <button
                                        key={String(value)}
                                        type="button"
                                        aria-pressed={all === value}
                                        onClick={() => setAll(value)}
                                        className={cn(
                                            'rounded px-2.5 py-1',
                                            all === value ? 'bg-accent font-medium' : 'text-muted-foreground',
                                        )}
                                    >
                                        {value ? 'All' : `Not matched (${unmatched.length})`}
                                    </button>
                                ))}
                            </div>
                        )
                    }
                >
                    {!connected ? (
                        <p className="py-4 text-center text-sm text-muted-foreground">
                            Connect a bank in{' '}
                            <Link href="/settings/banks" className="text-primary hover:underline">
                                Settings, Bank sync
                            </Link>{' '}
                            and its transactions show up here to match.
                        </p>
                    ) : shown.length === 0 ? (
                        <p className="py-4 text-center text-sm text-muted-foreground">
                            {all ? 'No transactions in the last 45 days.' : 'Everything is matched. Nice and tidy.'}
                        </p>
                    ) : (
                        <ul className="divide-y">
                            {shown.map((t) => (
                                <li key={t.id} data-follow={`transaction:${t.id}`}>
                                    <button
                                        type="button"
                                        onClick={() => setMatching(t)}
                                        disabled={options.length === 0}
                                        className={cn(
                                            'flex w-full flex-wrap items-center gap-x-3 gap-y-1 rounded-lg py-2.5 text-left text-sm hover:bg-muted/50',
                                            highlight(t),
                                        )}
                                    >
                                        <span className="w-14 shrink-0 text-muted-foreground">
                                            {t.posted_on ? dayMonth(t.posted_on) : 'Pending'}
                                        </span>
                                        <span className="min-w-0 flex-1">
                                            <span className="block truncate">{t.description}</span>
                                            <span className="block truncate text-xs text-muted-foreground">
                                                {t.account}
                                            </span>
                                        </span>
                                        <span
                                            className={cn(
                                                'shrink-0 text-right tabular-nums sm:w-24',
                                                t.amount > 0 && 'text-success',
                                            )}
                                        >
                                            {t.amount > 0 ? '+' : ''}
                                            {money(t.amount)}
                                        </span>
                                        <span className="flex w-full flex-wrap gap-1 pl-17 sm:w-auto sm:pl-0">
                                            {t.matches.length === 0 ? (
                                                <span className="text-xs text-primary">Match</span>
                                            ) : (
                                                t.matches.map((m) => (
                                                    <Badge key={m.set_aside_id} variant="calm">
                                                        {m.name}
                                                        {t.matches.length > 1 && ` ${money(Math.abs(m.amount))}`}
                                                    </Badge>
                                                ))
                                            )}
                                        </span>
                                    </button>
                                </li>
                            ))}
                        </ul>
                    )}
                </Panel>

                {rules.length > 0 && (
                    <Panel
                        title="Matching on its own"
                        description="New transactions with this text go straight to their bill or goal after each bank sync."
                    >
                        <ul className="divide-y">
                            {rules.map((rule) => (
                                <li
                                    key={rule.id}
                                    className="flex flex-wrap items-center gap-x-3 gap-y-1 py-2.5 text-sm"
                                >
                                    <span className="min-w-0 flex-1">
                                        <span className="font-medium">“{rule.pattern}”</span> goes to {rule.set_aside}
                                        <span className="text-muted-foreground"> in {rule.budget}</span>
                                    </span>
                                    <Button
                                        size="sm"
                                        variant="ghost"
                                        onClick={() =>
                                            router.delete(`/match-rules/${rule.id}`, { preserveScroll: true })
                                        }
                                    >
                                        Stop
                                    </Button>
                                </li>
                            ))}
                        </ul>
                    </Panel>
                )}
            </div>

            {matching && <MatchDialog transaction={matching} options={options} onClose={() => setMatching(null)} />}
        </AppLayout>
    );
}
