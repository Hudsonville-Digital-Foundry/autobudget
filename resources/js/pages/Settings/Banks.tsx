import { Form, router } from '@inertiajs/react';

import { Button, Cell, Checkbox, Field, PageHeader, Panel, Table, inputClass } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { money } from '@/lib/format';
import type { Budget } from '@/types';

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

export default function Banks({ connections, budgets }: { connections: Connection[]; budgets: Budget[] }) {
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
            </div>
        </AppLayout>
    );
}
