import { Checkbox, Field, Input, Select, Textarea } from '@/components/ui';
import type { SetAsideDraft } from '@/lib/drafts';
import type { Card, Member, Unit } from '@/types';

/**
 * The fields of a bill or goal. Members, when given, let it be paid from one person's checks, and
 * cards let it be charged to a card the account pays off.
 */
export default function SetAsideFields({
    draft,
    onChange,
    errors,
    members,
    cards = [],
}: {
    draft: SetAsideDraft;
    onChange: (draft: SetAsideDraft) => void;
    errors: Record<string, string>;
    members?: Member[];
    cards?: Card[];
}) {
    const set = (changes: Partial<SetAsideDraft>) => onChange({ ...draft, ...changes });
    const goal = draft.kind === 'goal';

    return (
        <div className="grid items-start gap-4 sm:grid-cols-2">
            <Field label="Name" error={errors.name}>
                <Input
                    value={draft.name}
                    onChange={(e) => set({ name: e.target.value })}
                    placeholder={goal ? 'New tires' : 'Car insurance'}
                    data-autofocus
                />
            </Field>
            <Field label="Bill or goal" error={errors.kind}>
                <Select
                    value={draft.kind}
                    onChange={(e) => {
                        const kind = e.target.value as 'bill' | 'goal';
                        set({ kind, unit: kind === 'goal' && draft.unit === 'month' ? 'once' : draft.unit });
                    }}
                >
                    <option value="bill">A bill</option>
                    <option value="goal">A goal to save for</option>
                </Select>
            </Field>
            <Field
                label={goal ? 'Amount to save' : 'Amount'}
                error={errors.amount}
                hint={draft.variable ? 'For a bill that changes, use a typical or high month.' : undefined}
            >
                <Input
                    inputMode="decimal"
                    value={draft.amount}
                    onChange={(e) => set({ amount: e.target.value })}
                    placeholder="0.00"
                />
            </Field>
            <Field label={draft.unit === 'once' ? 'Needed by' : 'Next due'} error={errors.next_due}>
                <Input type="date" value={draft.next_due} onChange={(e) => set({ next_due: e.target.value })} />
            </Field>
            <Field label="How often" error={errors.unit ?? errors.every}>
                <div className="flex items-center gap-2">
                    {draft.unit !== 'once' && (
                        <>
                            <span className="text-sm text-muted-foreground">Every</span>
                            <Input
                                type="number"
                                min={1}
                                value={draft.every}
                                onChange={(e) => set({ every: e.target.value })}
                                className="w-20"
                                aria-label="Every how many"
                            />
                        </>
                    )}
                    <Select value={draft.unit} onChange={(e) => set({ unit: e.target.value as Unit })}>
                        <option value="week">{Number(draft.every) > 1 ? 'weeks' : 'week'}</option>
                        <option value="month">{Number(draft.every) > 1 ? 'months' : 'month'}</option>
                        <option value="year">{Number(draft.every) > 1 ? 'years' : 'year'}</option>
                        <option value="once">Just once</option>
                    </Select>
                </div>
            </Field>
            {members && members.length > 1 && (
                <Field label="Paid from" error={errors.member_id}>
                    <Select value={draft.member_id} onChange={(e) => set({ member_id: e.target.value })}>
                        <option value="">Everyone's paychecks</option>
                        {members.map((member) => (
                            <option key={member.id} value={member.id}>
                                {member.name}'s paychecks
                            </option>
                        ))}
                    </Select>
                </Field>
            )}
            {cards.length > 0 && !goal && (
                <Field
                    label="Paid with"
                    error={errors.card_id}
                    hint={draft.card_id ? 'It leaves the account when the card autopays.' : undefined}
                >
                    <Select value={draft.card_id} onChange={(e) => set({ card_id: e.target.value })}>
                        <option value="">This account directly</option>
                        {cards.map((card) => (
                            <option key={card.id} value={card.id}>
                                {card.name}
                            </option>
                        ))}
                    </Select>
                </Field>
            )}
            {!goal && (
                <label className="flex items-center gap-2 text-sm text-foreground sm:col-span-2">
                    <Checkbox checked={draft.variable} onChange={(e) => set({ variable: e.target.checked })} />
                    The amount changes from bill to bill
                </label>
            )}
            {members && (
                <div className="sm:col-span-2">
                    <Field label="Notes (optional)" error={errors.notes}>
                        <Textarea value={draft.notes} onChange={(e) => set({ notes: e.target.value })} rows={2} />
                    </Field>
                </div>
            )}
        </div>
    );
}
