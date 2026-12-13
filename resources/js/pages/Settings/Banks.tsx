import { Form, router } from '@inertiajs/react';

import { Button, Cell, Checkbox, Field, Input, PageHeader, Panel, Select, Table, inputClass } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { money } from '@/lib/format';
import type { Budget, ClaudeKey } from '@/types';

interface BankAccount {
    id: number;
    name: string;
    bank: string;
    currency: string;
    balance: number;
    available: number | null;
    balance_at: string;
    budget_ids: number[];
    shared: boolean;
}

interface Connection {
    id: number;
    synced_at: string | null;
    last_error: string | null;
    created_at: string;
    mine: boolean;
    connected_by: string;
    accounts: BankAccount[];
}

const modelNames: Record<string, string> = {
    'claude-opus-5-5': 'Claude Opus 5.5, most careful',
    'claude-sonnet-5-5': 'Claude Sonnet 5.5, balanced',
    'claude-haiku-5-5': 'Claude Haiku 5.5, lowest cost',
};

export default function Banks({
    connections,
    budgets,
    claude,
    claude_models,
    claude_default_limit,
}: {
    connections: Connection[];
    budgets: Budget[];
    claude: ClaudeKey | null;
    claude_models: string[];
    claude_default_limit: number;
}) {
    return (
        <AppLayout title="Bank sync">
            <PageHeader
                title="Bank sync"
                description="Link each budget to its bank accounts and it checks itself in every few hours, so its balance stays current without anyone typing it. When one account holds money for several budgets, they share its balance by what each needs."
            />
            <div className="space-y-6">
                {connections.map((connection) => (
                    <Panel
                        key={connection.id}
                        title={connection.mine ? 'SimpleFIN' : `SimpleFIN, shared by ${connection.connected_by}`}
                        description={[
                            connection.synced_at
                                ? `Last synced ${new Date(connection.synced_at).toLocaleString()}.`
                                : 'Not synced yet.',
                            connection.mine
                                ? 'Only you see these accounts unless you share one with the household.'
                                : `${connection.connected_by} shared these accounts with the household.`,
                        ].join(' ')}
                        actions={
                            <div className="flex gap-2">
                                <Button
                                    size="sm"
                                    variant="outline"
                                    onClick={() =>
                                        router.post(
                                            '/bank-syncs',
                                            { connection_id: connection.id },
                                            { preserveScroll: true },
                                        )
                                    }
                                >
                                    Sync now
                                </Button>
                                {connection.mine && (
                                    <Button
                                        size="sm"
                                        variant="outline"
                                        onClick={() => router.delete(`/settings/banks/${connection.id}`)}
                                    >
                                        Disconnect
                                    </Button>
                                )}
                            </div>
                        }
                    >
                        {connection.last_error && (
                            <p className="mb-3 rounded bg-warning/10 px-3 py-2 text-sm">{connection.last_error}</p>
                        )}
                        <Table
                            headers={
                                connection.mine
                                    ? ['Account', 'Balance', 'Keeps up to date', 'Household']
                                    : ['Account', 'Balance', 'Keeps up to date']
                            }
                            empty="SimpleFIN didn't share any accounts."
                        >
                            {connection.accounts.map((account) => (
                                <tr key={account.id}>
                                    <Cell>
                                        <div className="font-medium">{account.name}</div>
                                        <div className="text-xs text-muted-foreground">{account.bank}</div>
                                    </Cell>
                                    <Cell>
                                        {account.currency === 'USD'
                                            ? money(account.balance)
                                            : `${(account.balance / 100).toFixed(2)} ${account.currency}`}
                                    </Cell>
                                    <Cell>
                                        {budgets.length === 0 ? (
                                            <span className="text-sm text-muted-foreground">No budgets</span>
                                        ) : (
                                            <fieldset
                                                aria-label={`Budgets ${account.name} keeps up to date`}
                                                className="space-y-1"
                                            >
                                                {budgets.map((budget) => {
                                                    const linked = account.budget_ids.includes(budget.id);
                                                    return (
                                                        <label
                                                            key={budget.id}
                                                            className="flex items-center gap-2 text-sm"
                                                        >
                                                            <Checkbox
                                                                checked={linked}
                                                                onChange={() =>
                                                                    router.put(
                                                                        `/bank-accounts/${account.id}`,
                                                                        {
                                                                            budget_ids: linked
                                                                                ? account.budget_ids.filter(
                                                                                      (id) => id !== budget.id,
                                                                                  )
                                                                                : [...account.budget_ids, budget.id],
                                                                        },
                                                                        { preserveScroll: true },
                                                                    )
                                                                }
                                                            />
                                                            {budget.name}
                                                        </label>
                                                    );
                                                })}
                                            </fieldset>
                                        )}
                                    </Cell>
                                    {connection.mine && (
                                        <Cell>
                                            <label className="flex items-center gap-2 text-sm">
                                                <Checkbox
                                                    checked={account.shared}
                                                    onChange={(e) =>
                                                        router.put(
                                                            `/bank-accounts/${account.id}/sharing`,
                                                            { shared: e.target.checked },
                                                            { preserveScroll: true },
                                                        )
                                                    }
                                                />
                                                Shared
                                            </label>
                                        </Cell>
                                    )}
                                </tr>
                            ))}
                        </Table>
                    </Panel>
                ))}

                <Panel
                    title={connections.length ? 'Connect another bank' : 'Connect a bank'}
                    description="Autobudget reads balances and transactions through SimpleFIN Bridge, which costs about $15 a year. It can only read; it can't transfer money."
                >
                    <ol className="mb-4 list-decimal space-y-1 pl-5 text-sm text-muted-foreground">
                        <li>
                            At{' '}
                            <a href="https://bridge.simplefin.org" className="text-primary hover:underline">
                                bridge.simplefin.org
                            </a>
                            , connect your bank and make a new app connection.
                        </li>
                        <li>Copy the setup token it shows and paste it here. A token works once.</li>
                    </ol>
                    <Form action="/settings/banks" method="post" className="flex items-start gap-3" resetOnSuccess>
                        {({ errors, processing }) => (
                            <>
                                <div className="flex-1">
                                    <Field label="Setup token" error={errors.token}>
                                        <input name="token" autoComplete="off" className={inputClass} />
                                    </Field>
                                </div>
                                <Button type="submit" disabled={processing} className="field-offset">
                                    Connect
                                </Button>
                            </>
                        )}
                    </Form>
                </Panel>

                <Panel
                    title="Claude suggestions"
                    description="Add your own Claude API key and Claude looks at purchases your rules didn't match after each sync. It suggests the bill or goal each one paid for, and rules for purchases you keep matching by hand. Nothing is matched until someone taps Accept on the Spending page."
                    actions={
                        claude && (
                            <Button
                                size="sm"
                                variant="outline"
                                onClick={() => router.delete('/settings/claude', { preserveScroll: true })}
                            >
                                Remove key
                            </Button>
                        )
                    }
                >
                    {claude?.last_error && (
                        <p className="mb-3 rounded bg-warning/10 px-3 py-2 text-sm">{claude.last_error}</p>
                    )}
                    {claude ? (
                        <p className="mb-4 text-sm text-muted-foreground">
                            Key ending {claude.key_hint}, added by {claude.saved_by}. Spent {money(claude.spent)} of{' '}
                            {money(claude.monthly_limit)} this month.
                            {claude.checked_at && ` Last looked ${new Date(claude.checked_at).toLocaleString()}.`}{' '}
                            Claude only sees the bank accounts {claude.saved_by} can see, and the names and notes of
                            your bills and goals.
                        </p>
                    ) : (
                        <ol className="mb-4 list-decimal space-y-1 pl-5 text-sm text-muted-foreground">
                            <li>
                                In the{' '}
                                <a href="https://platform.claude.com" className="text-primary hover:underline">
                                    Claude Console
                                </a>
                                , create an API key for Autobudget. It bills your Console account for what Claude uses.
                            </li>
                            <li>
                                Paste it here. Claude will see the bank accounts you can see, and the names and notes of
                                your bills and goals.
                            </li>
                        </ol>
                    )}
                    <Form
                        action="/settings/claude"
                        method="put"
                        className="grid items-start gap-4 sm:grid-cols-4"
                        resetOnSuccess={['key']}
                    >
                        {({ errors, processing }) => (
                            <>
                                <div className="sm:col-span-3">
                                    <Field label={claude ? 'New API key (optional)' : 'API key'} error={errors.key}>
                                        <input
                                            name="key"
                                            type="password"
                                            autoComplete="off"
                                            placeholder="sk-ant-…"
                                            className={inputClass}
                                        />
                                    </Field>
                                </div>
                                <div className="sm:col-span-2">
                                    <Field label="Model" error={errors.model}>
                                        <Select name="model" defaultValue={claude?.model ?? claude_models[0]}>
                                            {claude_models.map((m) => (
                                                <option key={m} value={m}>
                                                    {modelNames[m] ?? m}
                                                </option>
                                            ))}
                                        </Select>
                                    </Field>
                                </div>
                                <Field label="Monthly limit ($)" error={errors.monthly_limit}>
                                    <Input
                                        name="monthly_limit"
                                        inputMode="decimal"
                                        defaultValue={((claude?.monthly_limit ?? claude_default_limit) / 100).toFixed(
                                            2,
                                        )}
                                    />
                                </Field>
                                <div className="sm:col-span-3">
                                    <Button type="submit" disabled={processing}>
                                        {claude ? 'Save' : 'Add key'}
                                    </Button>
                                </div>
                            </>
                        )}
                    </Form>
                </Panel>
            </div>
        </AppLayout>
    );
}
