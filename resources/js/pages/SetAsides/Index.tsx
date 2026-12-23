import { router, usePage } from '@inertiajs/react';
import { Plus } from 'lucide-react';
import { useEffect, useState } from 'react';

import CardForm from '@/components/CardForm';
import MoveDialog, { useBudgets, type MoveKind } from '@/components/MoveDialog';
import SetAsideFields from '@/components/SetAsideFields';
import { periodLabel, spendingLine } from '@/components/Spending';
import { Badge, Button, Dialog, PageHeader, Panel } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { useSharedWindow, windowId } from '@/lib/follow';
import { blankSetAside, setAsideDraft, setAsidePayload, type SetAsideDraft } from '@/lib/drafts';
import { money, repeatLabel, shortDate } from '@/lib/format';
import { postJSON } from '@/lib/http';
import { useLiveHighlight } from '@/lib/live-highlight';
import { cn } from '@/lib/utils';
import type { Card, CardState, Member, SetAside, SetAsideSpending, SetAsideState, SharedProps } from '@/types';

interface Props {
    set_asides: SetAside[];
    states: SetAsideState[];
    members: Member[];
    cards: Card[];
    card_states: CardState[];
    steady: number;
    today: string;
    spending: SetAsideSpending[];
}

interface Totals {
    steady: number;
    status: string;
}

interface Editing {
    id: number;
    draft: SetAsideDraft;
}

interface Moving {
    kind: MoveKind;
    id: number;
    name: string;
}

export default function SetAsides({ set_asides, states, members, cards, card_states, steady, today, spending }: Props) {
    const [editing, setEditing] = useState<Editing | null>(null);
    const [moving, setMoving] = useState<Moving | null>(null);
    const current = usePage<SharedProps>().props.current_budget ?? 0;
    const stateOf = (id: number) => states.find((state) => state.id === id);
    const bills = set_asides.filter((s) => s.kind === 'bill');
    const goals = set_asides.filter((s) => s.kind === 'goal');
    const highlight = useLiveHighlight(set_asides, (s) => s.id);
    const memberName = (id: number | null) => members.find((m) => m.id === id)?.name;
    const windowKey = editing ? (editing.id ? `set-aside:${editing.id}` : `set-aside:new-${editing.draft.kind}`) : null;
    useSharedWindow(['set-aside:'], windowKey, (key) => {
        if (!key) return setEditing(null);
        if (key.startsWith('set-aside:new-')) {
            return setEditing({ id: 0, draft: blankSetAside(today, key.endsWith('goal') ? 'goal' : 'bill') });
        }
        const setAside = set_asides.find((s) => s.id === windowId(key));
        if (setAside) setEditing({ id: setAside.id, draft: setAsideDraft(setAside) });
    });

    const list = (items: SetAside[], empty: string) =>
        items.length === 0 ? (
            <p className="py-4 text-center text-sm text-muted-foreground">{empty}</p>
        ) : (
            <ul className="divide-y">
                {items.map((setAside) => {
                    const state = stateOf(setAside.id);
                    const spent = spending.find((row) => row.id === setAside.id && row.spent !== 0);
                    const perPaycheck = Object.values(state?.per_paycheck ?? {}).reduce((sum, cents) => sum + cents, 0);

                    return (
                        <li key={setAside.id} data-follow={`set-aside:${setAside.id}`}>
                            <button
                                type="button"
                                onClick={() => setEditing({ id: setAside.id, draft: setAsideDraft(setAside) })}
                                className={cn(
                                    'flex w-full flex-wrap items-center gap-x-4 gap-y-1 rounded-lg py-3 text-left hover:bg-muted/50',
                                    highlight(setAside),
                                )}
                            >
                                <span className="min-w-0 flex-1">
                                    <span className="font-medium">{setAside.name}</span>
                                    <span className="block text-sm text-muted-foreground">
                                        {money(setAside.amount)} {repeatLabel(setAside.every, setAside.unit)}
                                        {state?.next_due && `, next ${shortDate(state.next_due)}`}
                                    </span>
                                    {state?.last_due && (
                                        <span className="block text-sm text-muted-foreground">
                                            {endNote(state, setAside)}
                                        </span>
                                    )}
                                    {spent && (
                                        <span
                                            className={cn(
                                                'block text-sm',
                                                spent.level === 'over' ? 'text-warning' : 'text-primary',
                                            )}
                                        >
                                            {spendingLine(spent)}, {periodLabel(spent)}
                                        </span>
                                    )}
                                    {(setAside.variable || setAside.card_id || setAside.member_id) && (
                                        <span className="mt-1 flex flex-wrap gap-1">
                                            {setAside.variable && <Badge>Varies</Badge>}
                                            {setAside.card_id && (
                                                <Badge variant="outline">
                                                    {cards.find((c) => c.id === setAside.card_id)?.name}
                                                </Badge>
                                            )}
                                            {setAside.member_id && (
                                                <Badge variant="outline">{memberName(setAside.member_id)}</Badge>
                                            )}
                                        </span>
                                    )}
                                </span>
                                {setAside.unit === 'once' ? (
                                    <span className="w-32 text-right text-sm tabular-nums">
                                        {money(state?.should_have ?? 0)}
                                        <span className="block text-xs text-muted-foreground">saved by now</span>
                                    </span>
                                ) : (
                                    <span className="w-32 text-right text-sm tabular-nums">
                                        {money(perPaycheck)}
                                        <span className="block text-xs text-muted-foreground">per payday</span>
                                    </span>
                                )}
                            </button>
                        </li>
                    );
                })}
            </ul>
        );

    return (
        <AppLayout title="Bills and goals">
            <PageHeader
                title="Bills and goals"
                description={`Everything this account quietly saves for. Together they take ${money(steady)} each payday.`}
                actions={
                    <>
                        <Button onClick={() => setEditing({ id: 0, draft: blankSetAside(today) })}>
                            <Plus /> Add a bill
                        </Button>
                        <Button
                            variant="outline"
                            onClick={() => setEditing({ id: 0, draft: blankSetAside(today, 'goal') })}
                        >
                            <Plus /> Add a goal
                        </Button>
                    </>
                }
            />
            <div className="space-y-6">
                <Panel title="Bills">{list(bills, 'No bills yet. Add one and Autobudget starts saving for it.')}</Panel>
                <Panel
                    title="Goals"
                    description="Savings for something coming up, spread over the paydays before it as catch-up."
                >
                    {list(goals, 'No goals yet. A trip, a gift, a rainy day: add one when you’re ready.')}
                </Panel>
                <CardsPanel
                    cards={cards}
                    states={card_states}
                    current={current}
                    onMove={(card) => setMoving({ kind: 'card', id: card.id, name: `the ${card.name} card` })}
                />
            </div>
            {editing && (
                <SetAsideDialog
                    editing={editing}
                    members={members}
                    cards={cards}
                    onClose={() => setEditing(null)}
                    onMove={() => {
                        setMoving({ kind: 'set_aside', id: editing.id, name: editing.draft.name });
                        setEditing(null);
                    }}
                />
            )}
            {moving && <MoveDialog {...moving} from={current} onClose={() => setMoving(null)} />}
        </AppLayout>
    );
}

function SetAsideDialog({
    editing,
    members,
    cards,
    onClose,
    onMove,
}: {
    editing: Editing;
    members: Member[];
    cards: Card[];
    onClose: () => void;
    onMove: () => void;
}) {
    const budgets = useBudgets();
    const [draft, setDraft] = useState(editing.draft);
    const [errors, setErrors] = useState<Record<string, string>>({});
    const [comparison, setComparison] = useState<{ before: Totals; after: Totals } | null>(null);
    const [busy, setBusy] = useState(false);
    const [confirming, setConfirming] = useState(false);

    useEffect(() => {
        if (draft.name.trim() === '' || Number(draft.amount) <= 0 || !draft.next_due) {
            setComparison(null);

            return;
        }
        const timer = setTimeout(async () => {
            const answer = await postJSON<{ before: Totals; after: Totals }>('/set-aside-trials', {
                set_aside: setAsidePayload(draft),
                replaces: editing.id,
            });
            setComparison(answer.ok ? answer.data : null);
        }, 400);

        return () => clearTimeout(timer);
    }, [draft, editing.id]);

    const options = {
        preserveScroll: true,
        onError: (found: Record<string, string>) => setErrors(found),
        onSuccess: onClose,
        onFinish: () => setBusy(false),
    };
    const save = () => {
        setBusy(true);
        if (editing.id) router.put(`/set-asides/${editing.id}`, setAsidePayload(draft), options);
        else router.post('/set-asides', setAsidePayload(draft), options);
    };
    const remove = () => {
        setBusy(true);
        router.delete(`/set-asides/${editing.id}`, options);
    };

    const change = comparison ? comparison.after.steady - comparison.before.steady : 0;

    return (
        <Dialog
            open
            onClose={onClose}
            title={editing.id ? `Edit ${editing.draft.name}` : draft.kind === 'goal' ? 'Add a goal' : 'Add a bill'}
            className="max-w-2xl"
            footer={
                <div className="flex w-full flex-wrap items-center justify-between gap-2">
                    {editing.id ? (
                        <div className="flex gap-2">
                            <Button
                                variant={confirming ? 'destructive' : 'ghost'}
                                disabled={busy}
                                onClick={() => (confirming ? remove() : setConfirming(true))}
                            >
                                {confirming ? 'Remove it' : 'Remove'}
                            </Button>
                            {budgets.length > 1 && (
                                <Button variant="ghost" disabled={busy} onClick={onMove}>
                                    Move to another budget
                                </Button>
                            )}
                        </div>
                    ) : (
                        <span />
                    )}
                    <div className="flex gap-2">
                        <Button variant="outline" onClick={onClose}>
                            Cancel
                        </Button>
                        <Button onClick={save} disabled={busy}>
                            Save
                        </Button>
                    </div>
                </div>
            }
        >
            <SetAsideFields draft={draft} onChange={setDraft} errors={errors} members={members} cards={cards} />
            {comparison && change !== 0 && (
                <p className="mt-4 rounded-md bg-muted px-3 py-2 text-sm">
                    Steady transfers go from {money(comparison.before.steady)} to {money(comparison.after.steady)} per
                    payday ({change > 0 ? '+' : ''}
                    {money(change)}).
                </p>
            )}
        </Dialog>
    );
}

/** How much of a payment plan is left, or that it's done. */
function endNote(state: SetAsideState, setAside: SetAside): string {
    if (state.ended || !state.last_due) return 'Paid off. It leaves the list shortly.';
    const last = setAside.final_amount ? ` (the last one ${money(setAside.final_amount)})` : '';
    const count = state.payments_left === 1 ? '1 payment left' : `${state.payments_left} payments left`;

    return `${count}${last}, ${money(state.left)} in all, ending ${shortDate(state.last_due)}`;
}

const dayLabel = (day: number) => (day >= 31 ? 'the last day' : `day ${day}`);

/** Credit cards this account pays in full by autopay. Bills charged to one leave on its autopay. */
function CardsPanel({
    cards,
    states,
    current,
    onMove,
}: {
    cards: Card[];
    states: CardState[];
    current: number;
    onMove: (card: Card) => void;
}) {
    const [editing, setEditing] = useState<Card | null>(null);
    const budgets = useBudgets();
    const budgetName = (id?: number) => budgets.find((budget) => budget.id === id)?.name;
    useSharedWindow(['card:'], editing ? `card:${editing.id || 'new'}` : null, (key) => {
        if (!key) return setEditing(null);
        if (key === 'card:new') return setEditing({ id: 0, name: '', close_day: 20, due_day: 15 });
        const card = cards.find((c) => c.id === windowId(key));
        if (card) setEditing(card);
    });

    return (
        <Panel
            title="Credit cards"
            description="Cards this budget's bills go on, paid in full by autopay. A bill charged to a card leaves the account on the card's payment day."
            actions={
                !editing && (
                    <Button
                        size="sm"
                        variant="outline"
                        onClick={() => setEditing({ id: 0, name: '', close_day: 20, due_day: 15 })}
                    >
                        <Plus /> Add a card
                    </Button>
                )
            }
        >
            {cards.length === 0 && !editing && (
                <p className="py-2 text-sm text-muted-foreground">
                    Charge bills to a rewards card and Autobudget plans for the autopay instead of each bill.
                </p>
            )}
            <ul className="divide-y">
                {cards.map((card) => {
                    const state = states.find((s) => s.id === card.id);
                    return (
                        <li key={card.id} className="flex flex-wrap items-center gap-x-4 gap-y-1 py-3">
                            <span className="min-w-0 flex-1 basis-48">
                                <span className="font-medium">{card.name}</span>
                                <span className="block text-sm text-muted-foreground">
                                    Closes on {dayLabel(card.close_day)}, autopays on {dayLabel(card.due_day)}
                                </span>
                                {card.budget_id !== undefined && card.budget_id !== current && (
                                    <span className="block text-sm text-muted-foreground">
                                        Shared: {budgetName(card.budget_id) ?? 'another budget'} pays its autopay
                                    </span>
                                )}
                            </span>
                            {state && (
                                <span className="text-sm tabular-nums max-sm:order-last max-sm:w-full sm:text-right">
                                    {money(state.statement)} on the statement closing {shortDate(state.closes_on)}, paid{' '}
                                    {shortDate(state.statement_paid_on)}
                                    {state.payment_closed_on !== state.closes_on && (
                                        <span className="block text-xs text-muted-foreground">
                                            Next autopay {money(state.payment)} on {shortDate(state.payment_on)}, for
                                            the statement closed {shortDate(state.payment_closed_on)}
                                        </span>
                                    )}
                                </span>
                            )}
                            <span className="flex gap-1">
                                <Button size="sm" variant="ghost" onClick={() => setEditing(card)}>
                                    Edit
                                </Button>
                                {budgets.length > 1 && card.budget_id === current && (
                                    <Button size="sm" variant="ghost" onClick={() => onMove(card)}>
                                        Move
                                    </Button>
                                )}
                            </span>
                        </li>
                    );
                })}
            </ul>
            {editing && <CardForm key={editing.id} card={editing} onDone={() => setEditing(null)} />}
        </Panel>
    );
}
