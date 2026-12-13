import { router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { Button, Checkbox, Dialog, Field, Select } from '@/components/ui';
import type { SharedProps } from '@/types';

export type MoveKind = 'set_aside' | 'card' | 'loan';

const explain: Record<MoveKind, string> = {
    set_aside:
        'Everything about it comes along. If it’s paid from the account, you’ll get a to-do to switch it to the new account at the bank.',
    card: 'Its autopay comes from the new budget’s account from then on, and you’ll get a to-do to switch it at the bank.',
    loan: 'The bill that pays it comes along too.',
};

/**
 * Moves a bill, goal, card, or loan to another budget the person can see, keeping everything about
 * it, instead of removing it and adding it again.
 */
export default function MoveDialog({
    kind,
    id,
    name,
    from,
    onClose,
}: {
    kind: MoveKind;
    id: number;
    name: string;
    /** The budget it's in now. */
    from: number;
    onClose: () => void;
}) {
    const budgets = useBudgets();
    const others = budgets.filter((budget) => budget.id !== from);
    const [to, setTo] = useState(others[0]?.id ?? 0);
    const [bills, setBills] = useState(true);
    const [errors, setErrors] = useState<Record<string, string>>({});
    const [busy, setBusy] = useState(false);

    const move = () => {
        setBusy(true);
        router.post(
            '/moves',
            { kind, id, budget_id: to, bills },
            { preserveScroll: true, onError: setErrors, onSuccess: onClose, onFinish: () => setBusy(false) },
        );
    };

    return (
        <Dialog
            open
            onClose={onClose}
            title={`Move ${name}`}
            description={explain[kind]}
            footer={
                <div className="flex gap-2">
                    <Button variant="outline" onClick={onClose}>
                        Cancel
                    </Button>
                    <Button onClick={move} disabled={busy || !to}>
                        Move
                    </Button>
                </div>
            }
        >
            <div className="space-y-4">
                <Field label="Move it to" error={errors.budget_id}>
                    <Select value={to} onChange={(e) => setTo(Number(e.target.value))}>
                        {others.map((budget) => (
                            <option key={budget.id} value={budget.id}>
                                {budget.name}
                            </option>
                        ))}
                    </Select>
                </Field>
                {kind === 'card' && (
                    <label className="flex items-start gap-2 text-sm">
                        <Checkbox checked={bills} onChange={(e) => setBills(e.target.checked)} />
                        <span>
                            Bring the bills on it along
                            <span className="block text-muted-foreground">
                                Leave this off to keep them in their budget. The card is then shared, so they stay on
                                it.
                            </span>
                        </span>
                    </label>
                )}
            </div>
        </Dialog>
    );
}

/** The budgets this person can see, for choosing where something goes. */
export function useBudgets() {
    return usePage<SharedProps>().props.budgets ?? [];
}
