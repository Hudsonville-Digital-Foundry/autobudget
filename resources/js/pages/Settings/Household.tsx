import { Link, router, useForm } from '@inertiajs/react';
import { Lock, Plus } from 'lucide-react';
import { useState } from 'react';

import PayScheduleFields from '@/components/PayScheduleFields';
import { Button, buttonVariants, Cell, Checkbox, Field, Input, PageHeader, Panel, Table } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { useSharedWindow, windowId } from '@/lib/follow';
import { blankMember, memberDraft, memberPayload, type MemberDraft } from '@/lib/drafts';
import { amountField, frequencyLabels, money, shortDate } from '@/lib/format';
import type { AuthUser, Budget, Member, PayRange } from '@/types';

interface Deposit {
    member_id: number;
    /** The direct-deposit split in cents, or null when the transfer is made by hand. */
    amount: number | null;
    /** A set amount toward the shared bills in cents, or null to split by take-home. */
    fixed: number | null;
}

interface Props {
    household: { id: number; name: string; timezone: string };
    budget: { id: number; name: string; private: boolean; cushion: number | null; deposits: Deposit[] };
    budgets: Budget[];
    members: Member[];
    steady: Record<string, number>;
    cushion: number;
    default_cushion: number;
    /** A cushion to suggest because someone's pay varies, or 0. */
    cushion_hint: number;
    /** How each paycheck that varies has run, by member ID. */
    pay_ranges: Record<string, PayRange>;
    user_id: number;
    logins: AuthUser[];
    sso: { name: string; linked: boolean } | null;
    payday_emails: boolean;
    /** Whether this session signed in or confirmed through single sign-on in the last few minutes. */
    sso_confirmed: boolean;
}

export default function Household({
    household,
    budget,
    budgets,
    members,
    steady,
    cushion,
    default_cushion,
    cushion_hint,
    pay_ranges,
    user_id,
    logins,
    sso,
    payday_emails,
    sso_confirmed,
}: Props) {
    const [editing, setEditing] = useState<{ id: number; draft: MemberDraft } | null>(null);
    const [adding, setAdding] = useState(false);
    useSharedWindow(['member:'], editing ? `member:${editing.id || 'new'}` : null, (key) => {
        if (!key) return setEditing(null);
        if (key === 'member:new')
            return setEditing({ id: 0, draft: blankMember(new Date().toISOString().slice(0, 10)) });
        const member = members.find((m) => m.id === windowId(key));
        if (member) setEditing({ id: member.id, draft: memberDraft(member) });
    });
    const funding = new Set(budget.deposits.map((deposit) => deposit.member_id));

    return (
        <AppLayout title="Settings">
            <PageHeader title="Settings" description={household.name} />
            <div className="space-y-6">
                <Panel
                    title="Budgets"
                    description="Each budget is one account with its own bills, goals, cushion, and check-ins."
                    actions={
                        !adding && (
                            <Button size="sm" variant="outline" onClick={() => setAdding(true)}>
                                <Plus /> Add a budget
                            </Button>
                        )
                    }
                >
                    <ul className="divide-y">
                        {budgets.map((item) => (
                            <li key={item.id} className="flex flex-wrap items-center gap-3 py-2.5 text-sm">
                                <span className="flex min-w-0 flex-1 items-center gap-1.5 font-medium">
                                    {item.name}
                                    {item.owner_user_id && (
                                        <Lock className="size-3.5 text-muted-foreground" aria-label="Private" />
                                    )}
                                </span>
                                {item.id === budget.id ? (
                                    <span className="text-muted-foreground">Showing now</span>
                                ) : (
                                    <Button
                                        size="sm"
                                        variant="ghost"
                                        onClick={() =>
                                            router.put(
                                                '/current-budget',
                                                { budget_id: item.id },
                                                { preserveScroll: true },
                                            )
                                        }
                                    >
                                        Open
                                    </Button>
                                )}
                            </li>
                        ))}
                    </ul>
                    {adding && (
                        <BudgetForm
                            initial={{ name: '', private: false, deposits: [] }}
                            members={members}
                            onDone={() => setAdding(false)}
                        />
                    )}
                </Panel>

                <Panel
                    title={budgets.length > 1 ? `About ${budget.name}` : 'About this budget'}
                    description="The paychecks that pay into this account. Give a paycheck's direct-deposit split if part of it lands here on its own."
                >
                    <BudgetForm
                        key={budget.id}
                        id={budget.id}
                        initial={budget}
                        members={members}
                        canArchive={budgets.length > 1}
                    />
                </Panel>

                <CushionForm
                    key={`cushion-${budget.id}`}
                    cushion={cushion}
                    automatic={budget.cushion === null}
                    defaultCushion={default_cushion}
                    hint={cushion_hint}
                />

                <Panel
                    title="Paychecks"
                    description={`Everyone in the household who gets paid. A paycheck added here pays into ${budget.name}.`}
                    actions={
                        <Button
                            size="sm"
                            variant="outline"
                            onClick={() =>
                                setEditing({ id: 0, draft: blankMember(new Date().toISOString().slice(0, 10)) })
                            }
                        >
                            <Plus /> Add a paycheck
                        </Button>
                    }
                >
                    <ul className="divide-y">
                        {members.map((member) => (
                            <li key={member.id} className="flex flex-wrap items-center gap-3 py-3">
                                <div className="min-w-0 flex-1">
                                    <p className="font-medium">{member.name}</p>
                                    <p className="text-sm text-muted-foreground">
                                        {member.frequency === 'semimonthly'
                                            ? `Paid on day ${member.first_day} and ${member.second_day === 31 ? 'the last day' : `day ${member.second_day}`}`
                                            : `${frequencyLabels[member.frequency]}, next ${shortDate(member.next_payday)}`}
                                        {member.take_home ? `, takes home ${money(member.take_home)}` : ''}
                                        {member.variable_pay ? ', varies' : ''}
                                    </p>
                                    {member.variable_pay && (
                                        <PayRangeNote member={member} range={pay_ranges[member.id]} />
                                    )}
                                </div>
                                <span className="text-sm tabular-nums">
                                    {funding.has(member.id)
                                        ? `${money(steady[member.id] ?? 0)} each payday`
                                        : `Not in ${budget.name}`}
                                </span>
                                <Button
                                    size="sm"
                                    variant="ghost"
                                    onClick={() => setEditing({ id: member.id, draft: memberDraft(member) })}
                                >
                                    Edit
                                </Button>
                            </li>
                        ))}
                    </ul>
                    {editing && (
                        <MemberForm
                            editing={editing}
                            canRemove={members.length > 1}
                            matchedByOther={
                                Boolean(editing.draft.pay_match) &&
                                members.find((m) => m.id === editing.id)?.pay_match_user_id !== user_id
                            }
                            onDone={() => setEditing(null)}
                        />
                    )}
                </Panel>

                <Panel
                    title="Who can sign in"
                    description="Everyone here sees and changes the shared budgets. A private budget is only its owner's."
                >
                    <Table headers={['Name', 'Email', '']} hideOnPhones={[2]}>
                        {logins.map((login) => (
                            <tr key={login.id}>
                                <Cell>{login.name}</Cell>
                                <Cell>{login.email}</Cell>
                                <Cell className="text-right">
                                    <Button
                                        size="sm"
                                        variant="ghost"
                                        onClick={() =>
                                            router.delete(`/settings/logins/${login.id}`, { preserveScroll: true })
                                        }
                                    >
                                        Remove
                                    </Button>
                                </Cell>
                            </tr>
                        ))}
                    </Table>
                    <LoginForm />
                </Panel>

                <Panel
                    title="Payday email"
                    description="Your direct-deposit splits do the work, so this is off unless you want it. When it's on, you get an email on the morning of a payday only if something needs a hand: money to transfer yourself, a split to change, or a bill that needs a little extra before payday."
                >
                    <label className="flex items-center gap-2 text-sm">
                        <Checkbox
                            checked={payday_emails}
                            onChange={(e) =>
                                router.put(
                                    '/settings/emails',
                                    { payday_emails: e.target.checked },
                                    { preserveScroll: true },
                                )
                            }
                        />
                        Email me when a payday needs something from me
                    </label>
                </Panel>

                <PasswordPanel sso={sso} confirmed={sso_confirmed} />

                {sso && (
                    <Panel title={sso.name} description={`Sign in to Autobudget with your ${sso.name} account.`}>
                        {sso.linked ? (
                            <div className="flex flex-wrap items-center justify-between gap-3 text-sm">
                                <span>Your login is linked.</span>
                                <Button
                                    size="sm"
                                    variant="outline"
                                    onClick={() => router.delete('/settings/sso', { preserveScroll: true })}
                                >
                                    Unlink
                                </Button>
                            </div>
                        ) : (
                            <a href="/settings/sso" className={buttonVariants({ size: 'sm' })}>
                                Link {sso.name}
                            </a>
                        )}
                    </Panel>
                )}

                <Panel
                    title="Bank sync"
                    description="Link a budget to its bank account through SimpleFIN and it checks itself in every few hours."
                >
                    <Link href="/settings/banks" className="text-sm text-primary hover:underline">
                        Manage bank sync
                    </Link>
                </Panel>

                <Panel
                    title="AI connections"
                    description="Use Claude or another MCP client to check on your budget and make changes."
                >
                    <Link href="/settings/connections" className="text-sm text-primary hover:underline">
                        Manage AI connections
                    </Link>
                </Panel>
            </div>
        </AppLayout>
    );
}

function BudgetForm({
    id,
    initial,
    members,
    canArchive = false,
    onDone,
}: {
    id?: number;
    initial: { name: string; private: boolean; deposits: Deposit[] };
    members: Member[];
    canArchive?: boolean;
    onDone?: () => void;
}) {
    const [name, setName] = useState(initial.name);
    const [hidden, setHidden] = useState(initial.private);
    const [rows, setRows] = useState(() =>
        Object.fromEntries(
            members.map((member) => {
                const deposit = initial.deposits.find((d) => d.member_id === member.id);
                return [
                    member.id,
                    { on: Boolean(deposit), amount: amountField(deposit?.amount), fixed: amountField(deposit?.fixed) },
                ];
            }),
        ),
    );
    const [errors, setErrors] = useState<Record<string, string>>({});
    const [saving, setSaving] = useState(false);
    const options = {
        preserveScroll: true,
        onStart: () => setSaving(true),
        onFinish: () => setSaving(false),
        onError: (found: Record<string, string>) => setErrors(found),
        onSuccess: () => {
            setErrors({});
            onDone?.();
        },
    };
    const payload = {
        name,
        private: hidden,
        deposits: members
            .filter((member) => rows[member.id]?.on)
            .map((member) => ({
                member_id: member.id,
                amount: rows[member.id].amount.trim() || null,
                fixed: rows[member.id].fixed.trim() || null,
            })),
    };

    return (
        <form
            className={id ? 'space-y-4' : 'mt-4 space-y-4 rounded-lg border p-4'}
            onSubmit={(event) => {
                event.preventDefault();
                if (id) router.put(`/budgets/${id}`, payload, options);
                else router.post('/budgets', payload, options);
            }}
        >
            {!id && <h3 className="text-sm font-semibold">Add a budget</h3>}
            <div className="max-w-sm">
                <Field label="Name" error={errors.name}>
                    <Input value={name} placeholder="Escrow" onChange={(e) => setName(e.target.value)} />
                </Field>
            </div>
            <label className="flex items-center gap-2 text-sm">
                <Checkbox checked={hidden} onChange={(e) => setHidden(e.target.checked)} />
                Only I can see it
            </label>
            {errors.private && <p className="text-sm text-destructive">{errors.private}</p>}
            <fieldset className="space-y-2">
                <legend className="mb-2 text-sm font-medium">Paychecks that pay into it</legend>
                {members.map((member) => {
                    const row = rows[member.id];
                    return (
                        <div key={member.id} className="flex flex-wrap items-center gap-x-4 gap-y-2">
                            <label className="flex w-40 items-center gap-2 text-sm">
                                <Checkbox
                                    checked={row.on}
                                    onChange={(e) =>
                                        setRows({ ...rows, [member.id]: { ...row, on: e.target.checked } })
                                    }
                                />
                                {member.name}
                            </label>
                            {row.on && (
                                <label className="flex items-center gap-2 text-sm text-muted-foreground">
                                    Direct-deposit split
                                    <Input
                                        inputMode="decimal"
                                        className="w-28"
                                        placeholder="By hand"
                                        aria-label={`${member.name}'s direct-deposit split`}
                                        value={row.amount}
                                        onChange={(e) =>
                                            setRows({ ...rows, [member.id]: { ...row, amount: e.target.value } })
                                        }
                                    />
                                </label>
                            )}
                            {row.on && members.length > 1 && (
                                <label className="flex items-center gap-2 text-sm text-muted-foreground">
                                    Fixed bills amount
                                    <Input
                                        inputMode="decimal"
                                        className="w-28"
                                        placeholder="By pay"
                                        aria-label={`${member.name}'s fixed bills amount`}
                                        value={row.fixed}
                                        onChange={(e) =>
                                            setRows({ ...rows, [member.id]: { ...row, fixed: e.target.value } })
                                        }
                                    />
                                </label>
                            )}
                        </div>
                    );
                })}
                {errors.deposits && <p className="text-sm text-destructive">{errors.deposits}</p>}
                {members.length > 1 && (
                    <p className="text-xs text-muted-foreground">
                        A fixed bills amount is what that paycheck puts toward the shared bills every payday, whatever
                        it comes to. The other paychecks cover the rest. Handy when someone's pay varies.
                    </p>
                )}
            </fieldset>
            <div className="flex flex-wrap justify-between gap-2">
                {id && canArchive ? (
                    <Button type="button" variant="ghost" onClick={() => router.delete(`/budgets/${id}`, options)}>
                        Archive {initial.name}
                    </Button>
                ) : (
                    <span />
                )}
                <div className="flex gap-2">
                    {onDone && (
                        <Button type="button" variant="outline" onClick={onDone}>
                            Cancel
                        </Button>
                    )}
                    <Button type="submit" disabled={saving}>
                        {id ? 'Save' : 'Add budget'}
                    </Button>
                </div>
            </div>
            {errors.budget && <p className="text-sm text-destructive">{errors.budget}</p>}
        </form>
    );
}

function MemberForm({
    editing,
    canRemove,
    matchedByOther,
    onDone,
}: {
    editing: { id: number; draft: MemberDraft };
    canRemove: boolean;
    matchedByOther: boolean;
    onDone: () => void;
}) {
    const [draft, setDraft] = useState(editing.draft);
    const [errors, setErrors] = useState<Record<string, string>>({});
    const options = {
        preserveScroll: true,
        onError: (found: Record<string, string>) => setErrors(found),
        onSuccess: onDone,
    };

    return (
        <div className="mt-4 space-y-4 rounded-lg border p-4">
            <h3 className="text-sm font-semibold">
                {editing.id ? `Edit ${editing.draft.name}'s paycheck` : 'Add a paycheck'}
            </h3>
            <PayScheduleFields draft={draft} onChange={setDraft} errors={errors} />
            <label className="flex items-center gap-2 text-sm">
                <Checkbox
                    checked={draft.variable_pay ?? false}
                    onChange={(e) => setDraft({ ...draft, variable_pay: e.target.checked })}
                />
                Pay varies from check to check, such as hourly pay
            </label>
            {draft.variable_pay && (
                <div className="max-w-md">
                    <Field
                        label="Shows on the bank statement as (optional)"
                        error={errors.pay_match}
                        hint={
                            matchedByOther
                                ? 'Matched in another login’s bank sync. Change it to look in yours.'
                                : 'Such as the employer’s name. Autobudget finds these deposits in your bank sync and learns what each check comes to. Everyone in the household sees the amounts.'
                        }
                    >
                        <Input
                            value={draft.pay_match ?? ''}
                            placeholder="ACME PAYROLL"
                            onChange={(e) => setDraft({ ...draft, pay_match: e.target.value })}
                        />
                    </Field>
                </div>
            )}
            {errors.member && <p className="text-sm text-destructive">{errors.member}</p>}
            <div className="flex flex-wrap justify-between gap-2">
                {editing.id && canRemove ? (
                    <Button variant="ghost" onClick={() => router.delete(`/members/${editing.id}`, options)}>
                        Remove
                    </Button>
                ) : (
                    <span />
                )}
                <div className="flex gap-2">
                    <Button variant="outline" onClick={onDone}>
                        Cancel
                    </Button>
                    <Button
                        onClick={() =>
                            editing.id
                                ? router.put(`/members/${editing.id}`, memberPayload(draft), options)
                                : router.post('/members', memberPayload(draft), options)
                        }
                    >
                        Save
                    </Button>
                </div>
            </div>
        </div>
    );
}

function CushionForm({
    cushion,
    automatic,
    defaultCushion,
    hint,
}: {
    cushion: number;
    automatic: boolean;
    defaultCushion: number;
    hint: number;
}) {
    const form = useForm({ automatic, amount: amountField(cushion) });

    return (
        <Panel
            title="Cushion"
            description="Extra kept in the account for a bill that comes in high or a transfer that's late. It builds over six paychecks."
        >
            <form
                className="space-y-4"
                onSubmit={(event) => {
                    event.preventDefault();
                    form.transform((data) => ({
                        automatic: data.automatic,
                        amount: data.automatic ? null : data.amount,
                    }));
                    form.put('/cushion', { preserveScroll: true });
                }}
            >
                <label className="flex items-center gap-2 text-sm">
                    <Checkbox
                        checked={form.data.automatic}
                        onChange={(e) => form.setData('automatic', e.target.checked)}
                    />
                    One month of bills ({money(defaultCushion, true)} now, and it follows your bills)
                </label>
                {!form.data.automatic && (
                    <div className="w-48">
                        <Field label="Cushion amount" error={form.errors.amount}>
                            <Input
                                inputMode="decimal"
                                value={form.data.amount}
                                onChange={(e) => form.setData('amount', e.target.value)}
                            />
                        </Field>
                    </div>
                )}
                {hint > 0 && (
                    <p className="text-sm text-muted-foreground">
                        Someone's pay here varies. A cushion of at least {money(hint, true)} covers a short week without
                        touching a bill.
                    </p>
                )}
                <Button type="submit" disabled={form.processing}>
                    Save cushion
                </Button>
            </form>
        </Panel>
    );
}

function PayRangeNote({ member, range }: { member: Member; range?: PayRange }) {
    if (!range || range.count === 0) {
        return (
            <p className="mt-1 text-sm text-muted-foreground">
                {member.pay_match
                    ? 'No checks found in bank sync yet. You can also enter a check at a payday check-in.'
                    : 'Enter a check at a payday check-in, or match it to bank sync, to learn its range.'}
            </p>
        );
    }

    const safe = range.safe;
    const planOn = () =>
        router.put(
            `/members/${member.id}`,
            { ...memberPayload(memberDraft(member)), take_home: (safe / 100).toFixed(2) },
            { preserveScroll: true },
        );

    return (
        <div className="mt-1 space-y-1 text-sm text-muted-foreground">
            <p>
                {range.count === 1
                    ? `One check so far: ${money(range.low)}.`
                    : `${range.count} checks in six months, from ${money(range.low)} to ${money(range.high)}, typically ${money(range.typical)}.`}
            </p>
            {safe > 0 && safe !== member.take_home && (
                <p className="flex flex-wrap items-center gap-2">
                    Most checks beat {money(safe)}, so it's a safe take-home to plan on.
                    <Button size="sm" variant="outline" onClick={planOn}>
                        Plan on {money(safe)}
                    </Button>
                </p>
            )}
        </div>
    );
}

function LoginForm() {
    const form = useForm({ name: '', email: '', password: '' });

    return (
        <form
            className="mt-4 grid items-start gap-3 border-t pt-4 sm:grid-cols-[1fr_1fr_1fr_auto]"
            onSubmit={(event) => {
                event.preventDefault();
                form.post('/settings/logins', { preserveScroll: true, onSuccess: () => form.reset() });
            }}
        >
            <Field label="Name" error={form.errors.name}>
                <Input value={form.data.name} onChange={(e) => form.setData('name', e.target.value)} />
            </Field>
            <Field label="Email" error={form.errors.email}>
                <Input type="email" value={form.data.email} onChange={(e) => form.setData('email', e.target.value)} />
            </Field>
            <Field label="Password" error={form.errors.password}>
                <Input
                    type="password"
                    autoComplete="new-password"
                    value={form.data.password}
                    onChange={(e) => form.setData('password', e.target.value)}
                />
            </Field>
            <Button type="submit" disabled={form.processing} className="sm:field-offset">
                Add
            </Button>
        </form>
    );
}

function PasswordPanel({ sso, confirmed }: { sso: Props['sso']; confirmed: boolean }) {
    const form = useForm({ current_password: '', password: '', password_confirmation: '' });
    const askCurrent = !confirmed;

    return (
        <Panel title="Password" description="Changing it signs you out on your other devices.">
            <form
                className="grid items-start gap-3 sm:grid-cols-[1fr_1fr_1fr_auto]"
                onSubmit={(event) => {
                    event.preventDefault();
                    form.put('/settings/password', { preserveScroll: true, onSuccess: () => form.reset() });
                }}
            >
                {askCurrent && (
                    <Field label="Current password" error={form.errors.current_password}>
                        <Input
                            type="password"
                            autoComplete="current-password"
                            value={form.data.current_password}
                            onChange={(e) => form.setData('current_password', e.target.value)}
                        />
                    </Field>
                )}
                <Field label="New password" error={form.errors.password}>
                    <Input
                        type="password"
                        autoComplete="new-password"
                        value={form.data.password}
                        onChange={(e) => form.setData('password', e.target.value)}
                    />
                </Field>
                <Field label="Confirm new password" error={form.errors.password_confirmation}>
                    <Input
                        type="password"
                        autoComplete="new-password"
                        value={form.data.password_confirmation}
                        onChange={(e) => form.setData('password_confirmation', e.target.value)}
                    />
                </Field>
                <Button type="submit" disabled={form.processing} className="sm:field-offset">
                    Change
                </Button>
            </form>
            {askCurrent && sso?.linked && (
                <p className="mt-3 text-sm text-muted-foreground">
                    Only sign in with {sso.name}? {/* A full page visit, since it leaves for the provider. */}
                    <a href="/settings/sso/confirm" className="text-primary hover:underline">
                        Confirm with {sso.name}
                    </a>{' '}
                    and you can set a password without the old one.
                </p>
            )}
            {confirmed && sso && (
                <p className="mt-3 text-sm text-muted-foreground">
                    You signed in with {sso.name} a few minutes ago, so you don't need your current password.
                </p>
            )}
        </Panel>
    );
}
