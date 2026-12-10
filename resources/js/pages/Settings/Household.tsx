import { Link, router, useForm } from '@inertiajs/react';
import { Plus } from 'lucide-react';
import { useState } from 'react';

import PayScheduleFields from '@/components/PayScheduleFields';
import { Button, buttonVariants, Cell, Checkbox, Field, Input, PageHeader, Panel, Table } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { blankMember, memberDraft, memberPayload, type MemberDraft } from '@/lib/drafts';
import { amountField, frequencyLabels, money, shortDate } from '@/lib/format';
import type { AuthUser, Member } from '@/types';

interface Props {
    household: { id: number; name: string; cushion: number | null; timezone: string };
    members: Member[];
    steady: Record<string, number>;
    cushion: number;
    default_cushion: number;
    logins: AuthUser[];
    sso: { name: string; linked: boolean } | null;
}

export default function Household({ household, members, steady, cushion, default_cushion, logins, sso }: Props) {
    const [editing, setEditing] = useState<{ id: number; draft: MemberDraft } | null>(null);

    return (
        <AppLayout title="Settings">
            <PageHeader title="Settings" description={household.name} />
            <div className="space-y-6">
                <Panel
                    title="Paychecks"
                    description="Everyone whose pay feeds the bills account."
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
                                    </p>
                                </div>
                                <span className="text-sm tabular-nums">
                                    {money(steady[member.id] ?? 0)} each payday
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
                        <MemberForm editing={editing} canRemove={members.length > 1} onDone={() => setEditing(null)} />
                    )}
                </Panel>

                <CushionForm
                    cushion={cushion}
                    automatic={household.cushion === null}
                    defaultCushion={default_cushion}
                />

                <Panel title="Who can sign in" description="Everyone here sees and changes the same budget.">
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

function MemberForm({
    editing,
    canRemove,
    onDone,
}: {
    editing: { id: number; draft: MemberDraft };
    canRemove: boolean;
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
}: {
    cushion: number;
    automatic: boolean;
    defaultCushion: number;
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
                <Button type="submit" disabled={form.processing}>
                    Save cushion
                </Button>
            </form>
        </Panel>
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
