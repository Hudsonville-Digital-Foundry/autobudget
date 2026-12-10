import { useForm } from '@inertiajs/react';

import { Button, Field, Input } from '@/components/ui';

/** Records what's in the bills account now, so the plan starts from the real balance. */
export default function CheckInForm({ today }: { today: string }) {
    const form = useForm({ balance: '', on: today, note: '' });

    return (
        <form
            className="flex flex-wrap items-start gap-3"
            onSubmit={(event) => {
                event.preventDefault();
                form.transform((data) => ({ ...data, note: data.note.trim() === '' ? null : data.note }));
                form.post('/check-ins', { preserveScroll: true, onSuccess: () => form.reset('balance', 'note') });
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
