import { router } from '@inertiajs/react';
import { Plus } from 'lucide-react';
import { useEffect, useState } from 'react';

import SetAsideFields from '@/components/SetAsideFields';
import { Badge, Button, Dialog, PageHeader, Panel } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { blankSetAside, setAsideDraft, setAsidePayload, type SetAsideDraft } from '@/lib/drafts';
import { money, repeatLabel, shortDate } from '@/lib/format';
import { postJSON } from '@/lib/http';
import type { Member, SetAside, SetAsideState } from '@/types';

interface Props {
    set_asides: SetAside[];
    states: SetAsideState[];
    members: Member[];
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

export default function SetAsides({ set_asides, states, members, steady, today }: Props) {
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
                                </span>
                                {setAside.variable && <Badge>Varies</Badge>}
                                {setAside.member_id && (
                                    <Badge variant="outline">{memberName(setAside.member_id)}</Badge>
                                )}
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
                description={`Everything the bills account saves for. Together they take ${money(steady)} each payday.`}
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
            </div>
            {editing && <SetAsideDialog editing={editing} members={members} onClose={() => setEditing(null)} />}
        </AppLayout>
    );
}

function SetAsideDialog({ editing, members, onClose }: { editing: Editing; members: Member[]; onClose: () => void }) {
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
            <SetAsideFields draft={draft} onChange={setDraft} errors={errors} members={members} />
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
