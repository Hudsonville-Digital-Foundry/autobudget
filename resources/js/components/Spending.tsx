import { router } from '@inertiajs/react';
import { Plus, X } from 'lucide-react';
import { useState } from 'react';

import { Button, Checkbox, Dialog, Field, Input, Select } from '@/components/ui';
import { amountField, money, shortDate } from '@/lib/format';
import { cn } from '@/lib/utils';
import type { BankTransaction, SetAsideOption, SetAsideSpending } from '@/types';

/** The period that counts, in words: "Dec 5 to Dec 18", or "by Dec 24" for a one-time goal. */
export function periodLabel(row: SetAsideSpending): string {
    return row.from ? `${shortDate(row.from)} to ${shortDate(row.due_on)}` : `by ${shortDate(row.due_on)}`;
}

/** One calm line on where a bill or goal stands: "$215.21 left of $300.00". */
export function spendingLine(row: SetAsideSpending): string {
    if (row.left < 0) return `${money(-row.left)} over the ${money(row.planned)} planned`;
    if (row.spent === 0) return `${money(row.planned)} planned, nothing spent yet`;

    return `${money(row.left)} left of ${money(row.planned)}`;
}

/** A gentle heads-up for a bill or goal that's mostly spent or went past the plan, or null. */
export function spendingNote(row: SetAsideSpending): string | null {
    if (row.level === 'over')
        return `${row.name} went ${money(-row.left)} over. The plan already counts it, so nothing is missed.`;
    if (row.level === 'close') return `${row.name}: ${money(row.left)} left ${periodLabel(row)}.`;

    return null;
}

/** Spent against planned for one bill or goal, as a line and a bar. */
export function SpendingRow({ row, className }: { row: SetAsideSpending; className?: string }) {
    const share = row.planned > 0 ? Math.min(row.spent / row.planned, 1) : row.spent > 0 ? 1 : 0;

    return (
        <div className={cn('space-y-1.5', className)} data-follow={`spending:${row.id}`}>
            <div className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-0.5 text-sm">
                <span className="font-medium">{row.name}</span>
                <span className={cn('tabular-nums', row.level === 'over' ? 'text-warning' : 'text-foreground')}>
                    {spendingLine(row)}
                </span>
            </div>
            <div className="h-2 overflow-hidden rounded-full bg-muted" aria-hidden>
                <div
                    className={cn(
                        'h-full rounded-full transition-[width]',
                        row.level === 'over' ? 'bg-warning' : 'bg-primary',
                        row.level === '' && 'opacity-70',
                    )}
                    style={{ width: `${share * 100}%` }}
                />
            </div>
            <p className="text-xs text-muted-foreground">
                {money(row.spent)} spent {periodLabel(row)}
                {row.matches > 0 && ` across ${row.matches === 1 ? '1 transaction' : `${row.matches} transactions`}`}
            </p>
        </div>
    );
}

interface Part {
    set_aside_id: number;
    amount: string;
}

/**
 * Says which bills or goals a transaction paid for: one for the whole amount, or split across
 * several, such as a receipt with groceries and a gift on it.
 */
export function MatchDialog({
    transaction,
    options,
    onClose,
}: {
    transaction: BankTransaction;
    options: SetAsideOption[];
    onClose: () => void;
}) {
    const total = Math.abs(transaction.amount);
    const [parts, setParts] = useState<Part[]>(
        transaction.matches.length > 0
            ? transaction.matches.map((m) => ({
                  set_aside_id: m.set_aside_id,
                  amount: amountField(Math.abs(m.amount)),
              }))
            : [{ set_aside_id: options[0]?.id ?? 0, amount: amountField(total) }],
    );
    const [remember, setRemember] = useState(false);
    const [pattern, setPattern] = useState(suggestPattern(transaction.description));
    const [errors, setErrors] = useState<Record<string, string>>({});
    const [busy, setBusy] = useState(false);

    const used = parts.reduce((sum, part) => sum + Math.round(Number(part.amount || 0) * 100), 0);
    const rest = total - used;
    const budgets = [...new Set(options.map((o) => o.budget))];

    const update = (i: number, change: Partial<Part>) =>
        setParts(parts.map((part, j) => (j === i ? { ...part, ...change } : part)));
    const save = (list: Part[]) => {
        setBusy(true);
        router.put(
            `/transactions/${transaction.id}/matches`,
            {
                splits: list.map((p) => ({ set_aside_id: p.set_aside_id, amount: p.amount })),
                remember: remember && list.length === 1 ? pattern : '',
            },
            { preserveScroll: true, onError: setErrors, onSuccess: onClose, onFinish: () => setBusy(false) },
        );
    };
    const split = () => {
        const next = options.find((o) => !parts.some((p) => p.set_aside_id === o.id));
        setParts([...parts, { set_aside_id: next?.id ?? 0, amount: amountField(Math.max(rest, 0)) }]);
    };

    return (
        <Dialog
            open
            onClose={onClose}
            title={transaction.description}
            description={`${money(total)}${transaction.amount > 0 ? ' back' : ''} on ${
                transaction.posted_on ? shortDate(transaction.posted_on) : 'its way (pending)'
            }, ${transaction.account}`}
            className="max-w-xl"
            footer={
                <div className="flex w-full flex-wrap items-center justify-between gap-2">
                    {transaction.matches.length > 0 ? (
                        <Button variant="ghost" disabled={busy} onClick={() => save([])}>
                            Unmatch
                        </Button>
                    ) : (
                        <span />
                    )}
                    <div className="flex gap-2">
                        <Button variant="outline" onClick={onClose}>
                            Cancel
                        </Button>
                        <Button onClick={() => save(parts)} disabled={busy || parts.length === 0 || rest < 0}>
                            Save
                        </Button>
                    </div>
                </div>
            }
        >
            <div className="space-y-3">
                {parts.map((part, i) => (
                    <div key={i} className="flex items-end gap-2">
                        <div className="min-w-0 flex-1">
                            <Field label={i === 0 ? 'Paid for' : 'And'}>
                                <Select
                                    value={part.set_aside_id}
                                    onChange={(e) => update(i, { set_aside_id: Number(e.target.value) })}
                                >
                                    {budgets.map((budget) => (
                                        <optgroup key={budget} label={budget}>
                                            {options
                                                .filter((o) => o.budget === budget)
                                                .map((o) => (
                                                    <option key={o.id} value={o.id}>
                                                        {o.name}
                                                    </option>
                                                ))}
                                        </optgroup>
                                    ))}
                                </Select>
                            </Field>
                        </div>
                        <div className="w-28">
                            <Field label="Amount">
                                <Input
                                    inputMode="decimal"
                                    value={part.amount}
                                    onChange={(e) => update(i, { amount: e.target.value })}
                                    aria-label={`Amount for part ${i + 1}`}
                                />
                            </Field>
                        </div>
                        {parts.length > 1 && (
                            <Button
                                variant="ghost"
                                size="sm"
                                className="mb-0.5"
                                aria-label="Remove this part"
                                onClick={() => setParts(parts.filter((_, j) => j !== i))}
                            >
                                <X />
                            </Button>
                        )}
                    </div>
                ))}
                {errors.splits && <p className="text-sm text-destructive">{errors.splits}</p>}
                <div className="flex flex-wrap items-center justify-between gap-2 text-sm">
                    <Button variant="outline" size="sm" onClick={split} disabled={options.length <= parts.length}>
                        <Plus /> Split it
                    </Button>
                    <span className={cn('tabular-nums', rest < 0 ? 'text-warning' : 'text-muted-foreground')}>
                        {rest === 0
                            ? 'All of it is matched'
                            : rest > 0
                              ? `${money(rest)} left unmatched`
                              : `${money(-rest)} more than the transaction`}
                    </span>
                </div>
                {parts.length === 1 && (
                    <div className="space-y-2 rounded-md bg-muted/60 p-3">
                        <label className="flex items-start gap-2 text-sm">
                            <Checkbox checked={remember} onChange={(e) => setRemember(e.target.checked)} />
                            <span>
                                Match transactions like this one the same way
                                <span className="block text-muted-foreground">
                                    New ones whose description has this text go here after each bank sync.
                                </span>
                            </span>
                        </label>
                        {remember && (
                            <Field label="Description has" error={errors.remember}>
                                <Input value={pattern} onChange={(e) => setPattern(e.target.value)} />
                            </Field>
                        )}
                    </div>
                )}
            </div>
        </Dialog>
    );
}

/** The store's name from a bank description: COSTCO WHSE #1234 WYOMING MI becomes COSTCO WHSE. */
function suggestPattern(description: string): string {
    const words = description.split(/\s+/).filter((w) => w && !/\d/.test(w) && !w.startsWith('#'));

    return words.slice(0, 2).join(' ');
}
