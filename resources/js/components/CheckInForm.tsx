import { useForm } from '@inertiajs/react';

import { Button, Field, Input } from '@/components/ui';
import type { Member } from '@/types';

/**
 * Records what's in the bills account now, so the plan starts from the real balance. Paychecks
 * that vary can also say what their latest check came to, which builds their range.
 */
export default function CheckInForm({ today, members = [] }: { today: string; members?: Member[] }) {
    const varying = members.filter((member) => member.variable_pay);
    const form = useForm({
        balance: '',
        on: today,
        note: '',
        pay: Object.fromEntries(varying.map((member) => [member.id, ''])) as Record<string, string>,
    });

    return (
        <form
            className="flex flex-wrap items-start gap-3"
            onSubmit={(event) => {
                event.preventDefault();
                form.transform((data) => ({
                    ...data,
                    note: data.note.trim() === '' ? null : data.note,
                    pay: Object.entries(data.pay)
                        .filter(([, amount]) => amount.trim() !== '')
                        .map(([id, amount]) => ({ member_id: Number(id), amount })),
                }));
                form.post('/check-ins', {
                    preserveScroll: true,
                    onSuccess: () => form.reset('balance', 'note', 'pay'),
                });
            }}
        >
            <div className="w-40">
                <Field label="Balance now" error={form.errors.balance}>
                    <Input
                        inputMode="decimal"
                        placeholder="0.00"
                        value={form.data.balance}
                        onChange={(e) => form.setData('balance', e.target.value)}
                    />
                </Field>
            </div>
            <div className="w-44">
                <Field label="As of" error={form.errors.on}>
                    <Input
                        type="date"
                        max={today}
                        value={form.data.on}
                        onChange={(e) => form.setData('on', e.target.value)}
                    />
                </Field>
            </div>
            {varying.map((member) => (
                <div key={member.id} className="w-48">
                    <Field
                        label={`${member.name}'s last check (optional)`}
                        error={(form.errors as Record<string, string>).pay}
                    >
                        <Input
                            inputMode="decimal"
                            placeholder="Take-home"
                            value={form.data.pay[member.id] ?? ''}
                            onChange={(e) => form.setData('pay', { ...form.data.pay, [member.id]: e.target.value })}
                        />
                    </Field>
                </div>
            ))}
            <div className="min-w-40 flex-1">
                <Field label="Note (optional)" error={form.errors.note}>
                    <Input value={form.data.note} onChange={(e) => form.setData('note', e.target.value)} />
                </Field>
            </div>
            <Button type="submit" disabled={form.processing} className="field-offset">
                Save balance
            </Button>
        </form>
    );
}
