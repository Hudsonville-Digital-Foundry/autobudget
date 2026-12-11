import { router } from '@inertiajs/react';
import { Plus } from 'lucide-react';
import { useEffect, useState } from 'react';

import SetAsideFields from '@/components/SetAsideFields';
import { Badge, Button, Dialog, Field, Input, PageHeader, Panel } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { blankSetAside, setAsideDraft, setAsidePayload, type SetAsideDraft } from '@/lib/drafts';
import { money, repeatLabel, shortDate } from '@/lib/format';
import { postJSON } from '@/lib/http';
import type { Card, CardState, Member, SetAside, SetAsideState } from '@/types';

interface Props {
    set_asides: SetAside[];
    states: SetAsideState[];
    members: Member[];
    cards: Card[];
    card_states: CardState[];
    steady: number;
    today: string;
}

interface Totals {
    steady: number;
    status: string;
}

interface Editing {
    id: number;
    draft: SetAsideDraft;
}

export default function SetAsides({ set_asides, states, members, cards, card_states, steady, today }: Props) {
    const [editing, setEditing] = useState<Editing | null>(null);
    const stateOf = (id: number) => states.find((state) => state.id === id);
    const bills = set_asides.filter((s) => s.kind === 'bill');
    const goals = set_asides.filter((s) => s.kind === 'goal');
    const memberName = (id: number | null) => members.find((m) => m.id === id)?.name;

    const list = (items: SetAside[], empty: string) =>
        items.length === 0 ? (
            <p className="py-4 text-center text-sm text-muted-foreground">{empty}</p>
        ) : (
            <ul className="divide-y">
                {items.map((setAside) => {
                    const state = stateOf(setAside.id);
                    const perPaycheck = Object.values(state?.per_paycheck ?? {}).reduce((sum, cents) => sum + cents, 0);

                    return (
                        <li key={setAside.id}>
                            <button
                                type="button"
                                onClick={() => setEditing({ id: setAside.id, draft: setAsideDraft(setAside) })}
                                className="flex w-full flex-wrap items-center gap-x-4 gap-y-1 py-3 text-left hover:bg-muted/50"
                            >
                                <span className="min-w-0 flex-1">
                                    <span className="font-medium">{setAside.name}</span>
                                    <span className="block text-sm text-muted-foreground">
                                        {money(setAside.amount)} {repeatLabel(setAside.every, setAside.unit)}
                                        {state?.next_due && `, next ${shortDate(state.next_due)}`}
                                    </span>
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
                description={`Everything this account saves for. Together they take ${money(steady)} each payday.`}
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
                <Panel title="Bills">{list(bills, 'No bills yet.')}</Panel>
                <Panel
                    title="Goals"
                    description="Savings for something coming up, spread over the paydays before it as catch-up."
                >
                    {list(goals, 'No goals yet.')}
                </Panel>
                <CardsPanel cards={cards} states={card_states} />
            </div>
            {editing && (
                <SetAsideDialog editing={editing} members={members} cards={cards} onClose={() => setEditing(null)} />
            )}
        </AppLayout>
    );
}

function SetAsideDialog({
    editing,
    members,
    cards,
    onClose,
}: {
    editing: Editing;
    members: Member[];
    cards: Card[];
    onClose: () => void;
}) {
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
                        <Button
                            variant={confirming ? 'destructive' : 'ghost'}
                            disabled={busy}
                            onClick={() => (confirming ? remove() : setConfirming(true))}
                        >
                            {confirming ? 'Remove it' : 'Remove'}
                        </Button>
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

const dayLabel = (day: number) => (day >= 31 ? 'the last day' : `day ${day}`);

/** Credit cards this account pays in full by autopay. Bills charged to one leave on its autopay. */
function CardsPanel({ cards, states }: { cards: Card[]; states: CardState[] }) {
    const [editing, setEditing] = useState<Card | null>(null);

    return (
        <Panel
            title="Credit cards"
            description="Cards this account pays in full by autopay. A bill charged to a card leaves the account on the card's payment day."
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
                            <span className="min-w-0 flex-1">
                                <span className="font-medium">{card.name}</span>
                                <span className="block text-sm text-muted-foreground">
                                    Closes on {dayLabel(card.close_day)}, autopays on {dayLabel(card.due_day)}
                                </span>
                            </span>
                            {state && (
                                <span className="text-right text-sm tabular-nums">
                                    {money(state.statement)} on the statement closing {shortDate(state.closes_on)}
                                    <span className="block text-xs text-muted-foreground">
                                        Next autopay {money(state.payment)} on {shortDate(state.payment_on)}
                                    </span>
                                </span>
                            )}
                            <Button size="sm" variant="ghost" onClick={() => setEditing(card)}>
                                Edit
                            </Button>
                        </li>
                    );
                })}
            </ul>
            {editing && <CardForm key={editing.id} card={editing} onDone={() => setEditing(null)} />}
        </Panel>
    );
}

function CardForm({ card, onDone }: { card: Card; onDone: () => void }) {
    const [name, setName] = useState(card.name);
    const [closeDay, setCloseDay] = useState(String(card.close_day));
    const [dueDay, setDueDay] = useState(String(card.due_day));
    const [errors, setErrors] = useState<Record<string, string>>({});
    const options = { preserveScroll: true, onError: setErrors, onSuccess: onDone };
    const payload = { name, close_day: Number(closeDay), due_day: Number(dueDay) };

    return (
        <form
            className="mt-4 space-y-4 rounded-lg border p-4"
            onSubmit={(event) => {
                event.preventDefault();
                if (card.id) router.put(`/cards/${card.id}`, payload, options);
                else router.post('/cards', payload, options);
            }}
        >
            <h3 className="text-sm font-semibold">{card.id ? `Edit ${card.name}` : 'Add a card'}</h3>
            <div className="grid items-start gap-4 sm:grid-cols-3">
                <Field label="Name" error={errors.name}>
                    <Input value={name} placeholder="Visa" onChange={(e) => setName(e.target.value)} />
                </Field>
                <Field label="Statement closes on day" error={errors.close_day} hint="31 for the last day.">
                    <Input
                        type="number"
                        min={1}
                        max={31}
                        value={closeDay}
                        onChange={(e) => setCloseDay(e.target.value)}
                    />
                </Field>
                <Field label="Autopay on day" error={errors.due_day}>
                    <Input type="number" min={1} max={31} value={dueDay} onChange={(e) => setDueDay(e.target.value)} />
                </Field>
            </div>
            <div className="flex flex-wrap justify-between gap-2">
                {card.id ? (
                    <Button
                        type="button"
                        variant="ghost"
                        onClick={() => router.delete(`/cards/${card.id}`, { preserveScroll: true, onSuccess: onDone })}
                    >
                        Remove
                    </Button>
                ) : (
                    <span />
                )}
                <div className="flex gap-2">
                    <Button type="button" variant="outline" onClick={onDone}>
                        Cancel
                    </Button>
                    <Button type="submit">Save</Button>
                </div>
            </div>
        </form>
    );
}
