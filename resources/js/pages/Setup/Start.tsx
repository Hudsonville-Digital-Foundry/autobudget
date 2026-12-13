import { router } from '@inertiajs/react';
import { Plus, Trash2 } from 'lucide-react';
import { useState } from 'react';

import PayScheduleFields from '@/components/PayScheduleFields';
import PlanSummary, { StatusBadge } from '@/components/PlanSummary';
import { Button, Card, CardContent, Checkbox, Field, Input, Select } from '@/components/ui';
import {
    blankMember,
    blankSetAside,
    errorsAt,
    memberPayload,
    setAsidePayload,
    type MemberDraft,
    type SetAsideDraft,
} from '@/lib/drafts';
import { addDays, money } from '@/lib/format';
import { postJSON } from '@/lib/http';
import GuestLayout from '@/layouts/GuestLayout';
import type { Plan, Unit } from '@/types';

const common: { name: string; how: string }[] = [
    { name: 'Rent or mortgage', how: '1-month' },
    { name: 'Electric', how: '1-month' },
    { name: 'Gas or heat', how: '1-month' },
    { name: 'Water and sewer', how: '3-month' },
    { name: 'Internet', how: '1-month' },
    { name: 'Phones', how: '1-month' },
    { name: 'Car payment', how: '1-month' },
    { name: 'Car insurance', how: '6-month' },
    { name: 'Home or renters insurance', how: '1-year' },
    { name: 'Property taxes', how: '6-month' },
    { name: 'Streaming', how: '1-month' },
    { name: 'Childcare', how: '1-month' },
];

const howOptions: { value: string; label: string }[] = [
    { value: '1-week', label: 'Every week' },
    { value: '2-week', label: 'Every two weeks' },
    { value: '1-month', label: 'Every month' },
    { value: '3-month', label: 'Every 3 months' },
    { value: '6-month', label: 'Every 6 months' },
    { value: '1-year', label: 'Every year' },
    { value: '1-once', label: 'Just once' },
];

const steps = ['Paychecks', 'Bills and goals', 'Balance', 'Your number'];

function how(draft: SetAsideDraft): string {
    return `${draft.every}-${draft.unit}`;
}

function withHow(draft: SetAsideDraft, value: string): SetAsideDraft {
    const [every, unit] = value.split('-');

    return { ...draft, every, unit: unit as Unit };
}

function sample(today: string) {
    const friday = (5 - new Date(`${today}T00:00`).getDay() + 7) % 7 || 7;
    const member: MemberDraft = { ...blankMember(addDays(today, friday), 'Sam'), take_home: '2100.00' };
    const bill = (name: string, amount: string, value: string, due: number): SetAsideDraft =>
        withHow({ ...blankSetAside(addDays(today, due)), name, amount }, value);

    return {
        members: [member],
        setAsides: [
            bill('Rent', '1450.00', '1-month', 12),
            bill('Electric', '120.00', '1-month', 20),
            bill('Internet', '70.00', '1-month', 8),
            bill('Phones', '85.00', '1-month', 16),
            bill('Car insurance', '612.00', '6-month', 45),
            bill('Streaming', '23.00', '1-month', 5),
            { ...bill('Holiday gifts', '600.00', '1-once', 300), kind: 'goal' as const },
        ],
        balance: '800.00',
    };
}

export default function Start({ today }: { today: string }) {
    const [step, setStep] = useState(-1);
    const [members, setMembers] = useState<MemberDraft[]>([blankMember(today)]);
    const [setAsides, setSetAsides] = useState<SetAsideDraft[]>([]);
    const [balance, setBalance] = useState('');
    const [fresh, setFresh] = useState(false);
    const [plan, setPlan] = useState<Plan | null>(null);
    const [errors, setErrors] = useState<Record<string, string>>({});
    const [busy, setBusy] = useState(false);
    const [account, setAccount] = useState({ name: '', email: '', password: '' });

    const timezone = Intl.DateTimeFormat().resolvedOptions().timeZone;
    const budget = () => ({
        timezone,
        members: members.map(memberPayload),
        set_asides: setAsides.filter((s) => s.name.trim() !== '' || s.amount.trim() !== '').map(setAsidePayload),
        balance: fresh || balance.trim() === '' ? '0' : balance.trim(),
    });

    const stepOf = (found: Record<string, string>) => {
        const keys = Object.keys(found);
        if (keys.some((key) => key.startsWith('members'))) return 0;
        if (keys.some((key) => key.startsWith('set_asides'))) return 1;
        if (keys.includes('balance')) return 2;

        return 3;
    };

    const preview = async () => {
        setBusy(true);
        const answer = await postJSON<Plan>('/start/preview', budget());
        setBusy(false);
        if (answer.ok) {
            setErrors({});
            setPlan(answer.data);
            setStep(3);
        } else {
            setErrors(answer.errors);
            setStep(stepOf(answer.errors));
        }
    };

    const create = () => {
        setBusy(true);
        router.post(
            '/start',
            { ...budget(), ...account },
            {
                onError: (found) => {
                    setErrors(found);
                    setStep(stepOf(found));
                },
                onFinish: () => setBusy(false),
            },
        );
    };

    const trySample = () => {
        const example = sample(today);
        setMembers(example.members);
        setSetAsides(example.setAsides);
        setBalance(example.balance);
        setStep(0);
    };

    if (step === -1) {
        return (
            <GuestLayout title="Get started" wide>
                <Card>
                    <CardContent className="space-y-5 text-center">
                        <h1 className="text-2xl font-semibold tracking-tight sm:text-3xl">Bills that pay themselves</h1>
                        <p className="mx-auto max-w-md text-muted-foreground">
                            Keep a separate account for bills. Tell Autobudget when you get paid and what's due, and it
                            works out one number: how much to transfer there each payday so every bill is covered, even
                            the ones that only come twice a year.
                        </p>
                        <p className="text-sm text-muted-foreground">Four short screens. About five minutes.</p>
                        <div className="flex flex-wrap justify-center gap-2">
                            <Button size="lg" onClick={() => setStep(0)}>
                                Get started
                            </Button>
                            <Button size="lg" variant="outline" onClick={trySample}>
                                Try it with sample bills
                            </Button>
                        </div>
                    </CardContent>
                </Card>
            </GuestLayout>
        );
    }

    return (
        <GuestLayout title={steps[step]} wide>
            <ol className="mb-6 flex gap-2" aria-label="Setup steps">
                {steps.map((label, i) => (
                    <li key={label} className="flex-1">
                        <div className={i <= step ? 'h-1.5 rounded-full bg-primary' : 'h-1.5 rounded-full bg-border'} />
                        <span
                            className={
                                i === step
                                    ? 'mt-1.5 block text-xs font-medium'
                                    : 'mt-1.5 block text-xs text-muted-foreground max-sm:sr-only'
                            }
                        >
                            {label}
                        </span>
                    </li>
                ))}
            </ol>

            <Card>
                <CardContent className="space-y-6">
                    {step === 0 && (
                        <>
                            <div>
                                <h1 className="text-xl font-semibold">When do you get paid?</h1>
                                <p className="mt-1 text-sm text-muted-foreground">
                                    Add everyone whose paycheck helps with the bills.
                                </p>
                            </div>
                            {members.map((member, i) => (
                                <div
                                    key={i}
                                    className="space-y-3 border-t pt-5 first-of-type:border-0 first-of-type:pt-0"
                                >
                                    {members.length > 1 && (
                                        <div className="flex justify-end">
                                            <Button
                                                variant="ghost"
                                                size="sm"
                                                onClick={() => setMembers(members.filter((_, j) => j !== i))}
                                            >
                                                <Trash2 /> Remove
                                            </Button>
                                        </div>
                                    )}
                                    <PayScheduleFields
                                        draft={member}
                                        errors={errorsAt(errors, `members.${i}.`)}
                                        onChange={(draft) => setMembers(members.map((m, j) => (j === i ? draft : m)))}
                                    />
                                </div>
                            ))}
                            {members.length < 6 && (
                                <Button variant="outline" onClick={() => setMembers([...members, blankMember(today)])}>
                                    <Plus /> Add another paycheck
                                </Button>
                            )}
                        </>
                    )}

                    {step === 1 && (
                        <>
                            <div>
                                <h1 className="text-xl font-semibold">What do you pay, and what are you saving for?</h1>
                                <p className="mt-1 text-sm text-muted-foreground">
                                    Tap the ones you have, then fill in amounts and the next due date. You can change
                                    all of this later.
                                </p>
                            </div>
                            <div className="flex flex-wrap gap-2">
                                {common
                                    .filter((bill) => !setAsides.some((s) => s.name === bill.name))
                                    .map((bill) => (
                                        <button
                                            key={bill.name}
                                            type="button"
                                            onClick={() =>
                                                setSetAsides([
                                                    ...setAsides,
                                                    withHow({ ...blankSetAside(today), name: bill.name }, bill.how),
                                                ])
                                            }
                                            className="rounded-full border px-3 py-1 text-sm hover:border-primary hover:text-primary"
                                        >
                                            + {bill.name}
                                        </button>
                                    ))}
                            </div>
                            {setAsides.length > 0 && (
                                <ul className="space-y-4">
                                    {setAsides.map((setAside, i) => {
                                        const found = errorsAt(errors, `set_asides.${i}.`);
                                        const update = (draft: SetAsideDraft) =>
                                            setSetAsides(setAsides.map((s, j) => (j === i ? draft : s)));

                                        return (
                                            <li
                                                key={i}
                                                className="grid items-start gap-2 border-t pt-4 sm:grid-cols-[1fr_7rem_10rem_9rem_auto]"
                                            >
                                                <Field
                                                    label={setAside.kind === 'goal' ? 'Goal' : 'Bill'}
                                                    error={found.name}
                                                >
                                                    <Input
                                                        value={setAside.name}
                                                        onChange={(e) => update({ ...setAside, name: e.target.value })}
                                                    />
                                                </Field>
                                                <Field label="Amount" error={found.amount}>
                                                    <Input
                                                        inputMode="decimal"
                                                        placeholder="0.00"
                                                        value={setAside.amount}
                                                        onChange={(e) =>
                                                            update({ ...setAside, amount: e.target.value })
                                                        }
                                                    />
                                                </Field>
                                                <Field label="How often" error={found.unit}>
                                                    <Select
                                                        value={how(setAside)}
                                                        onChange={(e) => update(withHow(setAside, e.target.value))}
                                                    >
                                                        {howOptions.map((option) => (
                                                            <option key={option.value} value={option.value}>
                                                                {option.label}
                                                            </option>
                                                        ))}
                                                    </Select>
                                                </Field>
                                                <Field
                                                    label={setAside.unit === 'once' ? 'Needed by' : 'Next due'}
                                                    error={found.next_due}
                                                >
                                                    <Input
                                                        type="date"
                                                        value={setAside.next_due}
                                                        onChange={(e) =>
                                                            update({ ...setAside, next_due: e.target.value })
                                                        }
                                                    />
                                                </Field>
                                                <Button
                                                    variant="ghost"
                                                    size="icon"
                                                    className="sm:field-offset"
                                                    aria-label={`Remove ${setAside.name || 'this one'}`}
                                                    onClick={() => setSetAsides(setAsides.filter((_, j) => j !== i))}
                                                >
                                                    <Trash2 />
                                                </Button>
                                            </li>
                                        );
                                    })}
                                </ul>
                            )}
                            <div className="flex flex-wrap gap-2">
                                <Button
                                    variant="outline"
                                    onClick={() => setSetAsides([...setAsides, blankSetAside(today)])}
                                >
                                    <Plus /> Another bill
                                </Button>
                                <Button
                                    variant="outline"
                                    onClick={() =>
                                        setSetAsides([...setAsides, { ...blankSetAside(addDays(today, 180), 'goal') }])
                                    }
                                >
                                    <Plus /> A goal to save for
                                </Button>
                            </div>
                        </>
                    )}

                    {step === 2 && (
                        <>
                            <div>
                                <h1 className="text-xl font-semibold">What's in your bills account today?</h1>
                                <p className="mt-1 text-sm text-muted-foreground">
                                    The account your bills come out of. If you're opening a new one for this, that's
                                    fine: Autobudget spreads the catch-up over your next few paychecks.
                                </p>
                            </div>
                            <Field label="Balance today" error={errors.balance}>
                                <Input
                                    inputMode="decimal"
                                    placeholder="0.00"
                                    value={fresh ? '' : balance}
                                    disabled={fresh}
                                    onChange={(e) => setBalance(e.target.value)}
                                    className="max-w-48"
                                />
                            </Field>
                            <label className="flex items-center gap-2 text-sm">
                                <Checkbox checked={fresh} onChange={(e) => setFresh(e.target.checked)} />
                                I'm opening a new account, so it starts at $0
                            </label>
                        </>
                    )}

                    {step === 3 && plan && (
                        <>
                            <div className="flex flex-wrap items-center justify-between gap-2">
                                <h1 className="text-xl font-semibold">Your number</h1>
                                <StatusBadge status={plan.status} plan={plan} />
                            </div>
                            <PlanSummary plan={plan} />
                            <p className="text-sm text-muted-foreground">
                                That covers every bill and goal on time and keeps a {money(plan.cushion, true)} cushion
                                in the account for surprises.
                                {plan.covered_through &&
                                    ` What's there today covers you through ${new Date(`${plan.covered_through}T00:00`).toLocaleDateString('en-US', { month: 'long', day: 'numeric' })}.`}
                            </p>
                            <div className="space-y-4 border-t pt-5">
                                <h2 className="font-medium">Save your budget</h2>
                                <div className="grid items-start gap-4 sm:grid-cols-2">
                                    <Field label="Your name" error={errors.name}>
                                        <Input
                                            value={account.name}
                                            autoComplete="name"
                                            onChange={(e) => setAccount({ ...account, name: e.target.value })}
                                        />
                                    </Field>
                                    <Field label="Email" error={errors.email}>
                                        <Input
                                            type="email"
                                            autoComplete="username"
                                            value={account.email}
                                            onChange={(e) => setAccount({ ...account, email: e.target.value })}
                                        />
                                    </Field>
                                    <Field label="Password" error={errors.password} hint="At least 8 characters.">
                                        <Input
                                            type="password"
                                            autoComplete="new-password"
                                            value={account.password}
                                            onChange={(e) => setAccount({ ...account, password: e.target.value })}
                                        />
                                    </Field>
                                </div>
                            </div>
                        </>
                    )}

                    <div className="flex justify-between gap-2 border-t pt-5">
                        <Button variant="ghost" onClick={() => setStep(step - 1)}>
                            Back
                        </Button>
                        {step < 2 && <Button onClick={() => setStep(step + 1)}>Next</Button>}
                        {step === 2 && (
                            <Button onClick={preview} disabled={busy}>
                                Show my number
                            </Button>
                        )}
                        {step === 3 && (
                            <Button onClick={create} disabled={busy}>
                                Create my budget
                            </Button>
                        )}
                    </div>
                    {errors.form && <p className="text-sm text-destructive">{errors.form}</p>}
                </CardContent>
            </Card>
        </GuestLayout>
    );
}
