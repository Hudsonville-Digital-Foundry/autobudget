import { Link, router } from '@inertiajs/react';
import { useState } from 'react';

import { MatchDialog, SpendingRow, spendingNote } from '@/components/Spending';
import { Badge, Button, Checkbox, PageHeader, Panel } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { dayMonth, money } from '@/lib/format';
import { useLiveHighlight } from '@/lib/live-highlight';
import { cn } from '@/lib/utils';
import type {
    BankTransaction,
    MatchRule,
    MatchSuggestion,
    RuleSuggestion,
    SetAsideOption,
    SetAsideSpending,
} from '@/types';

interface Props {
    spending: SetAsideSpending[];
    transactions: BankTransaction[];
    options: SetAsideOption[];
    rules: MatchRule[];
    suggestions: MatchSuggestion[];
    rule_suggestions: RuleSuggestion[];
    claude: { checked_at: string | null; last_error: string | null } | null;
    connected: boolean;
    today: string;
}

export default function Spending({
    spending,
    transactions,
    options,
    rules,
    suggestions,
    rule_suggestions,
    claude,
    connected,
}: Props) {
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

                {(claude || suggestions.length > 0 || rule_suggestions.length > 0) && (
                    <Suggestions suggestions={suggestions} ruleSuggestions={rule_suggestions} claude={claude} />
                )}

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
                    {connected && !claude && (
                        <p className="mt-3 text-xs text-muted-foreground">
                            Want a hand? Add a Claude API key in{' '}
                            <Link href="/settings/banks" className="text-primary hover:underline">
                                Settings, Bank sync
                            </Link>{' '}
                            and Claude suggests matches for you to accept.
                        </p>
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

function Suggestions({
    suggestions,
    ruleSuggestions,
    claude,
}: {
    suggestions: MatchSuggestion[];
    ruleSuggestions: RuleSuggestion[];
    claude: Props['claude'];
}) {
    const [asking, setAsking] = useState(false);
    const [remember, setRemember] = useState<Record<number, boolean>>({});
    const highlight = useLiveHighlight(suggestions, (s) => s.transaction_id);
    const empty = suggestions.length === 0 && ruleSuggestions.length === 0;

    return (
        <Panel
            title="Claude suggests"
            description="Purchases Claude thinks belong to a bill or goal. Nothing counts until you accept it."
            actions={
                claude && (
                    <Button
                        size="sm"
                        variant="outline"
                        disabled={asking}
                        onClick={() =>
                            router.post(
                                '/suggestion-runs',
                                {},
                                {
                                    preserveScroll: true,
                                    onStart: () => setAsking(true),
                                    onFinish: () => setAsking(false),
                                },
                            )
                        }
                    >
                        {asking ? 'Asking Claude…' : 'Ask Claude now'}
                    </Button>
                )
            }
        >
            {claude?.last_error && <p className="mb-3 rounded bg-warning/10 px-3 py-2 text-sm">{claude.last_error}</p>}
            {empty ? (
                <p className="py-4 text-center text-sm text-muted-foreground">
                    {claude?.checked_at
                        ? `Nothing to suggest right now. Claude last looked ${new Date(claude.checked_at).toLocaleString()}.`
                        : 'Claude looks at new purchases after each bank sync.'}
                </p>
            ) : (
                <ul className="divide-y">
                    {suggestions.map((s) => {
                        const keep = s.rule !== null && (remember[s.transaction_id] ?? true);
                        return (
                            <li
                                key={s.transaction_id}
                                data-follow={`suggestion:${s.transaction_id}`}
                                className={cn('space-y-2 rounded-lg py-3 text-sm', highlight(s))}
                            >
                                <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
                                    <span className="w-14 shrink-0 text-muted-foreground">
                                        {s.posted_on ? dayMonth(s.posted_on) : 'Pending'}
                                    </span>
                                    <span className="min-w-0 flex-1">
                                        <span className="block truncate">{s.description}</span>
                                        <span className="block truncate text-xs text-muted-foreground">
                                            {s.account}
                                        </span>
                                    </span>
                                    <span className="shrink-0 text-right tabular-nums sm:w-24">{money(s.amount)}</span>
                                </div>
                                <div className="flex flex-wrap items-center gap-x-3 gap-y-2 pl-17">
                                    <span className="w-full min-w-0 sm:w-auto sm:flex-1">
                                        <Badge variant="calm">{s.set_aside}</Badge>
                                        <span className="text-muted-foreground"> in {s.budget}</span>
                                        {s.reason && (
                                            <span className="mt-1 block text-xs text-muted-foreground">{s.reason}</span>
                                        )}
                                    </span>
                                    <span className="flex shrink-0 gap-2">
                                        <Button
                                            size="sm"
                                            onClick={() =>
                                                router.put(
                                                    `/transactions/${s.transaction_id}/suggestion`,
                                                    { remember: keep },
                                                    { preserveScroll: true },
                                                )
                                            }
                                        >
                                            Accept
                                        </Button>
                                        <Button
                                            size="sm"
                                            variant="ghost"
                                            onClick={() =>
                                                router.delete(`/transactions/${s.transaction_id}/suggestion`, {
                                                    preserveScroll: true,
                                                })
                                            }
                                        >
                                            Not this
                                        </Button>
                                    </span>
                                </div>
                                {s.rule && (
                                    <label className="flex items-center gap-2 pl-17 text-xs text-muted-foreground">
                                        <Checkbox
                                            checked={keep}
                                            onChange={(e) =>
                                                setRemember({ ...remember, [s.transaction_id]: e.target.checked })
                                            }
                                        />
                                        Match purchases with “{s.rule}” this way from now on
                                    </label>
                                )}
                            </li>
                        );
                    })}
                    {ruleSuggestions.map((r) => (
                        <li key={`rule-${r.id}`} className="flex flex-wrap items-center gap-x-3 gap-y-2 py-3 text-sm">
                            <span className="w-full min-w-0 sm:w-auto sm:flex-1">
                                New rule: <span className="font-medium">“{r.pattern}”</span> goes to {r.set_aside}
                                <span className="text-muted-foreground"> in {r.budget}</span>
                                <span className="mt-1 block text-xs text-muted-foreground">
                                    {r.reason ?? `You matched ${r.seen} like this by hand.`} Purchases like these would
                                    match on their own, without asking Claude.
                                </span>
                            </span>
                            <span className="flex shrink-0 gap-2">
                                <Button
                                    size="sm"
                                    onClick={() =>
                                        router.put(`/rule-suggestions/${r.id}`, {}, { preserveScroll: true })
                                    }
                                >
                                    Save rule
                                </Button>
                                <Button
                                    size="sm"
                                    variant="ghost"
                                    onClick={() => router.delete(`/rule-suggestions/${r.id}`, { preserveScroll: true })}
                                >
                                    No thanks
                                </Button>
                            </span>
                        </li>
                    ))}
                </ul>
            )}
        </Panel>
    );
}
