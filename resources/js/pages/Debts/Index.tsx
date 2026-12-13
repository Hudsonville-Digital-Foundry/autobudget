import { router, usePage } from '@inertiajs/react';
import { Info, Plus } from 'lucide-react';
import { useState } from 'react';

import CardForm from '@/components/CardForm';
import MoveDialog, { useBudgets, type MoveKind } from '@/components/MoveDialog';
import {
    Badge,
    Button,
    Cell,
    Dialog,
    Field,
    Input,
    PageHeader,
    Panel,
    Select,
    Table,
    TableRow,
    Textarea,
} from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { useSharedWindow, windowId } from '@/lib/follow';
import { amountField, blankNull, money, monthName, percent, rateField, shortDate } from '@/lib/format';
import type {
    BankAccountOption,
    Card,
    DebtKind,
    Debts,
    DebtState,
    Insight,
    Loan,
    Member,
    Payoff,
    SetAside,
    SharedProps,
} from '@/types';

interface Props {
    debts: Debts;
    cards: Card[];
    bills: SetAside[];
    members: Member[];
    bank_accounts: BankAccountOption[];
    bands: { value: string; label: string }[];
    today: string;
}

export const kindLabels: Record<DebtKind, string> = {
    auto_new: 'Car (bought new)',
    auto_used: 'Car (bought used)',
    mortgage: 'Mortgage',
    student: 'Student loan',
    personal: 'Personal loan',
    pay_later: 'Buy now, pay later',
    retirement: '401(k) loan',
    debt_plan: 'Debt management plan',
    other: 'Other loan',
    card: 'Credit card',
};

const strategyLabels: Record<Payoff['strategy'], string> = {
    highest_rate: 'Highest rate first',
    smallest_balance: 'Smallest balance first',
    payments_only: 'Only the regular payments',
};

const monthOf = (day: string) => monthName(day.slice(0, 7));

export default function DebtsPage({ debts, cards, bills, members, bank_accounts, bands, today }: Props) {
    const [editingLoan, setEditingLoan] = useState<Loan | null>(null);
    const [editingCard, setEditingCard] = useState<Card | null>(null);
    const [moving, setMoving] = useState<{ kind: MoveKind; id: number; name: string } | null>(null);
    const current = usePage<SharedProps>().props.current_budget ?? 0;
    const budgets = useBudgets();
    const canMove = budgets.length > 1;
    const budgetName = (id?: number) => budgets.find((budget) => budget.id === id)?.name;
    useSharedWindow(['loan:'], editingLoan ? `loan:${editingLoan.id || 'new'}` : null, (key) => {
        if (!key) return setEditingLoan(null);
        const loan = key === 'loan:new' ? blankLoan() : debts.loans.find((l) => l.id === windowId(key));
        if (loan) setEditingLoan(loan);
    });
    useSharedWindow(['card:'], editingCard ? `card:${editingCard.id || 'new'}` : null, (key) => {
        if (!key) return setEditingCard(null);
        const card = key === 'card:new' ? newCard() : cards.find((c) => c.id === windowId(key));
        if (card) setEditingCard(card);
    });
    const report = debts.report;
    const stateOf = (kind: 'loan' | 'card', id: number) =>
        report.debts.find((d) => d.id === id && (kind === 'card' ? d.kind === 'card' : d.kind !== 'card'));

    const summary =
        report.debts.length === 0
            ? 'Loans and cards that carry a balance, with what stands out about them.'
            : `${money(report.balance, true)} left to pay off, ${money(report.payments, true)} a month in payments` +
              (report.share_of_take_home !== null ? `, ${report.share_of_take_home}% of take-home pay.` : '.');

    return (
        <AppLayout title="Loans and cards">
            <PageHeader
                title="Loans and cards"
                description={summary}
                actions={
                    <Button onClick={() => setEditingLoan(blankLoan())}>
                        <Plus /> Add a loan
                    </Button>
                }
            />
            <div className="space-y-6">
                <p className="flex gap-2 rounded-lg border bg-muted/40 px-4 py-3 text-sm text-muted-foreground">
                    <Info className="mt-0.5 size-4 shrink-0" />
                    <span>{debts.notice}</span>
                </p>

                <InsightsPanel insights={report.insights} />

                <Panel title="Loans" description="What this account pays back each month.">
                    {debts.loans.length === 0 ? (
                        <p className="py-2 text-sm text-muted-foreground">
                            Add a car loan, mortgage, pay-later plan, or 401(k) loan to see how it compares and when
                            it's paid off.
                        </p>
                    ) : (
                        <ul className="divide-y">
                            {debts.loans.map((loan) => (
                                <DebtRow
                                    key={loan.id}
                                    title={loan.name}
                                    subtitle={[
                                        kindLabels[loan.kind],
                                        loan.servicer,
                                        loan.member_id &&
                                            `from ${members.find((m) => m.id === loan.member_id)?.name ?? 'a'}'s paycheck`,
                                        loan.kind === 'debt_plan' && planNote(stateOf('loan', loan.id)),
                                    ]
                                        .filter(Boolean)
                                        .join(', ')}
                                    state={stateOf('loan', loan.id)}
                                    onEdit={() => setEditingLoan(loan)}
                                    onMove={
                                        canMove
                                            ? () => setMoving({ kind: 'loan', id: loan.id, name: loan.name })
                                            : undefined
                                    }
                                />
                            ))}
                        </ul>
                    )}
                </Panel>

                <Panel
                    title="Credit cards"
                    description={`Rates, rewards, and balances carried. The average rate on cards that charge interest is ${percent(debts.card_average.rate)} (${debts.card_average.source}, ${monthOf(debts.card_average.as_of)}).`}
                    actions={
                        !editingCard && (
                            <Button size="sm" variant="outline" onClick={() => setEditingCard(newCard())}>
                                <Plus /> Add a card
                            </Button>
                        )
                    }
                >
                    {cards.length === 0 && !editingCard && (
                        <p className="py-2 text-sm text-muted-foreground">No cards yet.</p>
                    )}
                    <ul className="divide-y">
                        {cards.map((card) => (
                            <DebtRow
                                key={card.id}
                                title={card.name}
                                subtitle={[
                                    card.promo_rate !== null &&
                                    card.promo_rate !== undefined &&
                                    card.promo_ends_on &&
                                    card.promo_ends_on > today
                                        ? `${percent(card.promo_rate)} until ${shortDate(card.promo_ends_on)}, then ${card.rate ? percent(card.rate) : 'the regular rate'}`
                                        : card.rate
                                          ? `${percent(card.rate)} APR`
                                          : 'No rate entered',
                                    card.rewards,
                                    card.annual_fee ? `${money(card.annual_fee, true)} a year` : null,
                                    card.budget_id !== undefined &&
                                        card.budget_id !== current &&
                                        `Shared: ${budgetName(card.budget_id) ?? 'another budget'} pays its autopay`,
                                    card.debt_plan_id
                                        ? `Closed, in ${debts.loans.find((l) => l.id === card.debt_plan_id)?.name ?? 'a debt management plan'}`
                                        : card.carries_balance
                                          ? null
                                          : 'Paid in full',
                                ]
                                    .filter(Boolean)
                                    .join(', ')}
                                state={
                                    card.carries_balance && !card.debt_plan_id ? stateOf('card', card.id) : undefined
                                }
                                onEdit={() => setEditingCard(card)}
                                onMove={
                                    canMove && card.budget_id === current && !card.debt_plan_id
                                        ? () => setMoving({ kind: 'card', id: card.id, name: `the ${card.name} card` })
                                        : undefined
                                }
                            />
                        ))}
                    </ul>
                    {editingCard && (
                        <CardForm
                            key={editingCard.id}
                            card={editingCard}
                            bankAccounts={bank_accounts}
                            plans={debts.loans.filter((l) => l.kind === 'debt_plan')}
                            onDone={() => setEditingCard(null)}
                        />
                    )}
                </Panel>

                <PayoffPanel debts={debts} bands={bands} />
            </div>
            {moving && <MoveDialog {...moving} from={current} onClose={() => setMoving(null)} />}
            {editingLoan && (
                <LoanDialog
                    loan={editingLoan}
                    bills={bills}
                    members={members}
                    bankAccounts={bank_accounts}
                    today={today}
                    onClose={() => setEditingLoan(null)}
                />
            )}
        </AppLayout>
    );
}

function planNote(state: DebtState | undefined): string | null {
    if (!state) return null;
    const cards = state.enrolled_cards.length;
    return [
        cards > 0 ? `${cards} ${cards === 1 ? 'card' : 'cards'}` : null,
        state.fee > 0 ? `plus a ${money(state.fee, true)} monthly fee` : null,
    ]
        .filter(Boolean)
        .join(', ');
}

function DebtRow({
    title,
    subtitle,
    state,
    onEdit,
    onMove,
}: {
    title: string;
    subtitle: string;
    state?: DebtState;
    onEdit: () => void;
    onMove?: () => void;
}) {
    return (
        <li className="flex flex-wrap items-center gap-x-4 gap-y-1 py-3">
            <span className="min-w-0 flex-1 basis-48">
                <span className="font-medium">{title}</span>
                <span className="block text-sm text-muted-foreground">{subtitle}</span>
            </span>
            {state && (
                <span className="text-sm tabular-nums max-sm:order-last max-sm:basis-full sm:text-right">
                    {money(state.balance, true)} at {percent(state.current_rate)}
                    <span className="block text-xs text-muted-foreground">
                        {state.never_paid_off
                            ? 'The payment doesn’t cover the interest'
                            : state.payments_left > 0 && state.paid_off_on
                              ? `${state.payments_left} ${state.payments_left === 1 ? 'payment' : 'payments'} left, paid off ${shortDate(state.paid_off_on)}`
                              : state.paid_off_on
                                ? `${money(state.payment, true)} a month, paid off ${monthOf(state.paid_off_on)}`
                                : `${money(state.payment, true)} a month`}
                    </span>
                </span>
            )}
            <span className="flex gap-1">
                <Button size="sm" variant="ghost" onClick={onEdit}>
                    Edit
                </Button>
                {onMove && (
                    <Button size="sm" variant="ghost" onClick={onMove}>
                        Move
                    </Button>
                )}
            </span>
        </li>
    );
}

function InsightsPanel({ insights }: { insights: Insight[] }) {
    if (insights.length === 0) {
        return (
            <Panel title="What stands out">
                <p className="py-2 text-sm text-muted-foreground">
                    Nothing yet. Add loans and cards with their rates, and pick a credit band below, to see how they
                    compare.
                </p>
            </Panel>
        );
    }

    return (
        <Panel title="What stands out" description="Rough comparisons to check with a lender before acting on.">
            <ul className="divide-y">
                {insights.map((insight, i) => (
                    <li key={i} className="space-y-2 py-3">
                        <div className="flex flex-wrap items-center gap-2">
                            <Badge variant={insight.level === 'warning' ? 'warning' : 'info'}>
                                {insight.level === 'warning' ? 'Worth a look' : 'Good to know'}
                            </Badge>
                            <span className="font-medium">{insight.title}</span>
                            {insight.savings > 0 && (
                                <span className="ml-auto text-sm text-muted-foreground tabular-nums">
                                    Could save about {money(insight.savings, true)}
                                </span>
                            )}
                        </div>
                        <p className="text-sm text-muted-foreground">{insight.detail}</p>
                        {insight.ask_at && insight.ask_at.length > 0 && (
                            <div className="text-sm">
                                <span className="font-medium">Places to ask:</span>
                                <ul className="mt-1 list-disc pl-5 text-muted-foreground">
                                    {insight.ask_at.map((place) => (
                                        <li key={place}>{place}</li>
                                    ))}
                                </ul>
                            </div>
                        )}
                        {insight.goal && (
                            <Button
                                size="sm"
                                variant="outline"
                                onClick={() =>
                                    router.post(
                                        '/set-asides',
                                        {
                                            name: insight.goal!.name,
                                            kind: 'goal',
                                            amount: amountField(insight.goal!.amount),
                                            every: 1,
                                            unit: 'once',
                                            next_due: insight.goal!.due,
                                        },
                                        { preserveScroll: true },
                                    )
                                }
                            >
                                <Plus /> Add a goal for {money(insight.goal.amount, true)} by{' '}
                                {shortDate(insight.goal.due)}
                            </Button>
                        )}
                    </li>
                ))}
            </ul>
        </Panel>
    );
}

function PayoffPanel({ debts, bands }: { debts: Debts; bands: Props['bands'] }) {
    const [band, setBand] = useState(debts.credit_band);
    const [extra, setExtra] = useState(debts.extra ? amountField(debts.extra) : '');
    const [errors, setErrors] = useState<Record<string, string>>({});
    const payoffs = debts.report.payoffs;
    const best = payoffs.find((p) => p.strategy === 'highest_rate');

    return (
        <Panel
            title="Paying it all off"
            description="When a debt is paid off, its payment goes to the next one, along with any extra."
        >
            <form
                className="mb-4 grid items-start gap-4 sm:grid-cols-3"
                onSubmit={(event) => {
                    event.preventDefault();
                    router.put(
                        '/debt-settings',
                        { credit_band: band, extra: blankNull(extra) },
                        { preserveScroll: true, onError: setErrors },
                    );
                }}
            >
                <Field
                    label="Credit score band"
                    error={errors.credit_band}
                    hint="Picks the rates to compare with. No score is stored."
                >
                    <Select value={band} onChange={(e) => setBand(e.target.value)}>
                        <option value="">Not given</option>
                        {bands.map((b) => (
                            <option key={b.value} value={b.value}>
                                {b.label}
                            </option>
                        ))}
                    </Select>
                </Field>
                <Field label="Extra toward debts each month" error={errors.extra}>
                    <Input
                        inputMode="decimal"
                        value={extra}
                        placeholder="0.00"
                        onChange={(e) => setExtra(e.target.value)}
                    />
                </Field>
                <Button type="submit" variant="outline" className="field-offset">
                    Save
                </Button>
            </form>
            {payoffs.length === 0 ? (
                <p className="text-sm text-muted-foreground">
                    Add debts with a monthly payment to compare ways to pay them off.
                </p>
            ) : (
                <>
                    <Table headers={['Order', 'Paid off', 'Interest']}>
                        {payoffs.map((p) => (
                            <TableRow key={p.strategy}>
                                <Cell>{strategyLabels[p.strategy]}</Cell>
                                <Cell>{p.stuck || !p.done_on ? 'Never' : monthOf(p.done_on)}</Cell>
                                <Cell className="tabular-nums">
                                    {p.stuck ? 'Keeps growing' : money(p.interest, true)}
                                </Cell>
                            </TableRow>
                        ))}
                    </Table>
                    {best && best.order.length > 1 && (
                        <ol className="mt-4 list-decimal space-y-1 pl-5 text-sm">
                            {best.order.map((step) => (
                                <li key={`${step.id}-${step.name}`}>
                                    {step.name}, paid off {monthOf(step.paid_off_on)}
                                </li>
                            ))}
                        </ol>
                    )}
                </>
            )}
        </Panel>
    );
}

function newCard(): Card {
    return { id: 0, name: '', close_day: 20, due_day: 15, carries_balance: true };
}

function blankLoan(): Loan {
    return {
        id: 0,
        name: '',
        kind: 'auto_used',
        servicer: null,
        rate: 0,
        balance: 0,
        payment: 0,
        escrow: null,
        due_day: null,
        term_months: null,
        started_on: null,
        matures_on: null,
        set_aside_id: null,
        member_id: null,
        bank_account_id: null,
        notes: null,
    };
}

function LoanDialog({
    loan,
    bills,
    members,
    bankAccounts,
    today,
    onClose,
}: {
    loan: Loan;
    bills: SetAside[];
    members: Member[];
    bankAccounts: BankAccountOption[];
    today: string;
    onClose: () => void;
}) {
    const [draft, setDraft] = useState({
        name: loan.name,
        kind: loan.kind,
        servicer: loan.servicer ?? '',
        rate: loan.id ? rateField(loan.rate) : '',
        balance: loan.id ? amountField(loan.balance) : '',
        payment: loan.id ? amountField(loan.payment) : '',
        escrow: loan.escrow ? amountField(loan.escrow) : '',
        due_day: loan.due_day ? String(loan.due_day) : '',
        term_months: loan.term_months ? String(loan.term_months) : '',
        started_on: loan.started_on ?? '',
        matures_on: loan.matures_on ?? '',
        bill: loan.set_aside_id ? String(loan.set_aside_id) : loan.id ? '' : 'new',
        member_id: loan.member_id ? String(loan.member_id) : '',
        bank_account_id: loan.bank_account_id ? String(loan.bank_account_id) : '',
        notes: loan.notes ?? '',
    });
    const [errors, setErrors] = useState<Record<string, string>>({});
    const [busy, setBusy] = useState(false);
    const [confirming, setConfirming] = useState(false);
    const set = (field: keyof typeof draft) => (value: string) => setDraft({ ...draft, [field]: value });
    const linkedElsewhere = loan.bank_account_id && !bankAccounts.some((a) => a.id === loan.bank_account_id);
    const fromPaycheck = draft.member_id !== '';
    const scheduled =
        draft.kind === 'pay_later' && bills.some((bill) => String(bill.id) === draft.bill && bill.ends_on !== null);

    const options = {
        preserveScroll: true,
        onError: (found: Record<string, string>) => setErrors(found),
        onSuccess: onClose,
        onFinish: () => setBusy(false),
    };
    const save = () => {
        setBusy(true);
        const payload = {
            name: draft.name,
            kind: draft.kind,
            servicer: blankNull(draft.servicer),
            rate: draft.rate.trim() || '0',
            balance: draft.balance.trim() || '0',
            payment: draft.payment.trim() || '0',
            escrow: !fromPaycheck && draft.bill ? blankNull(draft.escrow) : null,
            due_day: draft.due_day ? Number(draft.due_day) : null,
            term_months: draft.term_months ? Number(draft.term_months) : null,
            started_on: blankNull(draft.started_on),
            matures_on: blankNull(draft.matures_on),
            set_aside_id: !fromPaycheck && draft.bill && draft.bill !== 'new' ? Number(draft.bill) : null,
            add_bill: !fromPaycheck && draft.bill === 'new',
            member_id: fromPaycheck ? Number(draft.member_id) : null,
            bank_account_id: linkedElsewhere
                ? loan.bank_account_id
                : draft.bank_account_id
                  ? Number(draft.bank_account_id)
                  : null,
            notes: blankNull(draft.notes),
        };
        if (loan.id) router.put(`/loans/${loan.id}`, payload, options);
        else router.post('/loans', payload, options);
    };

    return (
        <Dialog
            open
            onClose={onClose}
            title={loan.id ? `Edit ${loan.name}` : 'Add a loan'}
            className="max-w-2xl"
            footer={
                <div className="flex w-full flex-wrap items-center justify-between gap-2">
                    {loan.id ? (
                        <Button
                            variant={confirming ? 'destructive' : 'ghost'}
                            disabled={busy}
                            onClick={() =>
                                confirming ? router.delete(`/loans/${loan.id}`, options) : setConfirming(true)
                            }
                        >
                            {confirming ? 'Remove it' : 'Paid off or refinanced'}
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
            <div className="space-y-4">
                <div className="grid items-start gap-4 sm:grid-cols-3">
                    <Field label="Name" error={errors.name}>
                        <Input
                            value={draft.name}
                            placeholder="Car loan"
                            onChange={(e) => set('name')(e.target.value)}
                        />
                    </Field>
                    <Field label="Kind" error={errors.kind}>
                        <Select value={draft.kind} onChange={(e) => set('kind')(e.target.value)}>
                            {Object.entries(kindLabels)
                                .filter(([kind]) => kind !== 'card')
                                .map(([kind, label]) => (
                                    <option key={kind} value={kind}>
                                        {label}
                                    </option>
                                ))}
                        </Select>
                    </Field>
                    <Field label="Lender or servicer" error={errors.servicer} hint="Optional.">
                        <Input value={draft.servicer} onChange={(e) => set('servicer')(e.target.value)} />
                    </Field>
                </div>
                <div className="grid items-start gap-4 sm:grid-cols-3">
                    <Field label="Interest rate (APR %)" error={errors.rate}>
                        <Input
                            inputMode="decimal"
                            value={draft.rate}
                            placeholder="6.49"
                            onChange={(e) => set('rate')(e.target.value)}
                        />
                    </Field>
                    <Field
                        label="Balance owed"
                        error={errors.balance}
                        hint={
                            draft.bank_account_id
                                ? 'The bank keeps it current.'
                                : scheduled
                                  ? "Worked out from the bill's payments left."
                                  : undefined
                        }
                    >
                        <Input
                            inputMode="decimal"
                            value={draft.balance}
                            disabled={!!draft.bank_account_id}
                            onChange={(e) => set('balance')(e.target.value)}
                        />
                    </Field>
                    <Field
                        label={fromPaycheck ? 'Taken out of each paycheck' : 'Monthly payment'}
                        error={errors.payment}
                    >
                        <Input
                            inputMode="decimal"
                            value={draft.payment}
                            onChange={(e) => set('payment')(e.target.value)}
                        />
                    </Field>
                </div>
                <div className="grid items-start gap-4 sm:grid-cols-4">
                    <Field label="Due on day" error={errors.due_day}>
                        <Input
                            type="number"
                            min={1}
                            max={31}
                            value={draft.due_day}
                            onChange={(e) => set('due_day')(e.target.value)}
                        />
                    </Field>
                    <Field label="Term (months)" error={errors.term_months}>
                        <Input
                            type="number"
                            min={1}
                            value={draft.term_months}
                            placeholder="60"
                            onChange={(e) => set('term_months')(e.target.value)}
                        />
                    </Field>
                    <Field label="Started" error={errors.started_on}>
                        <Input
                            type="date"
                            value={draft.started_on}
                            max={today}
                            onChange={(e) => set('started_on')(e.target.value)}
                        />
                    </Field>
                    <Field label="Last payment" error={errors.matures_on}>
                        <Input
                            type="date"
                            value={draft.matures_on}
                            onChange={(e) => set('matures_on')(e.target.value)}
                        />
                    </Field>
                </div>
                <div className="grid items-start gap-4 sm:grid-cols-2">
                    {members.length > 0 && (
                        <Field
                            label="Paid from"
                            error={errors.member_id}
                            hint={
                                fromPaycheck
                                    ? 'It comes out before the paycheck lands, so no bill sets money aside for it.'
                                    : undefined
                            }
                        >
                            <Select value={draft.member_id} onChange={(e) => set('member_id')(e.target.value)}>
                                <option value="">This account</option>
                                {members.map((member) => (
                                    <option key={member.id} value={member.id}>
                                        {member.name}'s paycheck, before it's deposited
                                    </option>
                                ))}
                            </Select>
                        </Field>
                    )}
                    {!fromPaycheck && (
                        <Field
                            label="Bill that pays it"
                            error={errors.set_aside_id}
                            hint="A monthly bill sets money aside for the payment and any escrow, and stops after the last payment. Changing either here changes the bill."
                        >
                            <Select value={draft.bill} onChange={(e) => set('bill')(e.target.value)}>
                                <option value="">None</option>
                                {!loan.id && <option value="new">Add a monthly bill for it</option>}
                                {bills.map((bill) => (
                                    <option key={bill.id} value={bill.id}>
                                        {bill.name} ({money(bill.amount)})
                                    </option>
                                ))}
                            </Select>
                        </Field>
                    )}
                    {!fromPaycheck && draft.bill && (
                        <Field
                            label={draft.kind === 'debt_plan' ? 'Agency fee each month' : 'Escrow and extras'}
                            error={errors.escrow}
                            hint={
                                draft.kind === 'debt_plan'
                                    ? 'What the agency keeps each month. It pays down nothing, so it stays out of the balance. The payment above is what reaches the creditors.'
                                    : 'What the bill adds on top of the payment each month, such as taxes, insurance, or mortgage insurance. Left empty, linking a bigger bill fills in the difference.'
                            }
                        >
                            <Input
                                inputMode="decimal"
                                value={draft.escrow}
                                placeholder="0.00"
                                onChange={(e) => set('escrow')(e.target.value)}
                            />
                        </Field>
                    )}
                    {bankAccounts.length > 0 && !linkedElsewhere && (
                        <Field label="Balance from the bank" error={errors.bank_account_id}>
                            <Select
                                value={draft.bank_account_id}
                                onChange={(e) => set('bank_account_id')(e.target.value)}
                            >
                                <option value="">Typed in here</option>
                                {bankAccounts.map((a) => (
                                    <option key={a.id} value={a.id}>
                                        {a.name} ({money(Math.abs(a.balance), true)})
                                    </option>
                                ))}
                            </Select>
                        </Field>
                    )}
                </div>
                <Field label="Notes" error={errors.notes}>
                    <Textarea value={draft.notes} onChange={(e) => set('notes')(e.target.value)} />
                </Field>
            </div>
        </Dialog>
    );
}
