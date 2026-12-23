import { router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { Button, Checkbox, Field, Input, Select } from '@/components/ui';
import { amountField, blankNull, money, rateField } from '@/lib/format';
import type { BankAccountOption, Card, SharedProps } from '@/types';

/**
 * Adds or changes a credit card: when its statement closes and autopays, and what it costs. A card
 * that carries a balance needs its rate and monthly payment so the Debts page can cover it.
 */
export default function CardForm({
    card,
    bankAccounts = [],
    plans = [],
    onDone,
}: {
    card: Card;
    bankAccounts?: BankAccountOption[];
    /** Debt management plans the card can be enrolled in. */
    plans?: { id: number; name: string }[];
    onDone: () => void;
}) {
    const [name, setName] = useState(card.name);
    const [closeDay, setCloseDay] = useState(String(card.close_day));
    const [dueDay, setDueDay] = useState(String(card.due_day));
    const [rewards, setRewards] = useState(card.rewards ?? '');
    const [annualFee, setAnnualFee] = useState(amountField(card.annual_fee));
    const [creditLimit, setCreditLimit] = useState(amountField(card.credit_limit));
    const [rate, setRate] = useState(rateField(card.rate));
    const [carries, setCarries] = useState(card.carries_balance ?? false);
    const [balance, setBalance] = useState(amountField(card.balance));
    const [payment, setPayment] = useState(amountField(card.payment));
    const [promoRate, setPromoRate] = useState(rateField(card.promo_rate));
    const [promoEnds, setPromoEnds] = useState(card.promo_ends_on ?? '');
    const [bankAccount, setBankAccount] = useState(card.bank_account_id ? String(card.bank_account_id) : '');
    const [plan, setPlan] = useState(card.debt_plan_id ? String(card.debt_plan_id) : '');
    const { budgets = [], current_budget } = usePage<SharedProps>().props;
    const home = card.budget_id ?? current_budget;
    const others = budgets.filter((budget) => budget.id !== home);
    const [sharedWith, setSharedWith] = useState<number[]>(card.shared_with ?? []);
    const [errors, setErrors] = useState<Record<string, string>>({});
    const options = { preserveScroll: true, onError: setErrors, onSuccess: onDone };
    const payload = {
        name,
        close_day: Number(closeDay),
        due_day: Number(dueDay),
        rewards: blankNull(rewards),
        annual_fee: blankNull(annualFee),
        credit_limit: blankNull(creditLimit),
        rate: blankNull(rate),
        carries_balance: carries,
        balance: carries ? blankNull(balance) : null,
        payment: carries ? blankNull(payment) : null,
        promo_rate: blankNull(promoRate),
        promo_ends_on: blankNull(promoEnds),
        bank_account_id: bankAccount ? Number(bankAccount) : null,
        debt_plan_id: plan ? Number(plan) : null,
        // Sharing with someone's private budget isn't in this list, and stays as it is.
        ...(others.length > 0 ? { shared_with: sharedWith.filter((id) => others.some((b) => b.id === id)) } : {}),
    };
    // Someone else's linked account isn't in this person's list, so keep it as it is.
    const linkedElsewhere = card.bank_account_id && !bankAccounts.some((a) => a.id === card.bank_account_id);

    return (
        <form
            className="mt-4 space-y-4 rounded-lg border p-4"
            onSubmit={(event) => {
                event.preventDefault();
                const body = linkedElsewhere ? { ...payload, bank_account_id: card.bank_account_id } : payload;
                if (card.id) router.put(`/cards/${card.id}`, body, options);
                else router.post('/cards', body, options);
            }}
        >
            <h3 className="text-sm font-semibold">{card.id ? `Edit ${card.name}` : 'Add a card'}</h3>
            <div className="grid items-start gap-4 sm:grid-cols-3">
                <Field label="Name" error={errors.name}>
                    <Input value={name} placeholder="Visa" onChange={(e) => setName(e.target.value)} />
                </Field>
                <Field label="Statement closes on day" error={errors.close_day} hint="31 for the last day.">
                    <Input
                        type="number"
                        min={1}
                        max={31}
                        value={closeDay}
                        onChange={(e) => setCloseDay(e.target.value)}
                    />
                </Field>
                <Field label="Autopay on day" error={errors.due_day}>
                    <Input type="number" min={1} max={31} value={dueDay} onChange={(e) => setDueDay(e.target.value)} />
                </Field>
            </div>
            <div className="grid items-start gap-4 sm:grid-cols-4">
                <Field label="Rewards" error={errors.rewards} hint="Optional.">
                    <Input value={rewards} placeholder="2% cash back" onChange={(e) => setRewards(e.target.value)} />
                </Field>
                <Field label="APR (%)" error={errors.rate} hint="Optional unless it carries a balance.">
                    <Input
                        inputMode="decimal"
                        value={rate}
                        placeholder="24.99"
                        onChange={(e) => setRate(e.target.value)}
                    />
                </Field>
                <Field label="Annual fee" error={errors.annual_fee}>
                    <Input inputMode="decimal" value={annualFee} onChange={(e) => setAnnualFee(e.target.value)} />
                </Field>
                <Field label="Credit limit" error={errors.credit_limit}>
                    <Input inputMode="decimal" value={creditLimit} onChange={(e) => setCreditLimit(e.target.value)} />
                </Field>
            </div>
            {bankAccounts.length > 0 && !linkedElsewhere && (
                <div className="grid items-start gap-4 sm:grid-cols-3">
                    <Field
                        label="Balance from the bank"
                        error={errors.bank_account_id}
                        hint="Plans each autopay from what the card owes."
                    >
                        <Select value={bankAccount} onChange={(e) => setBankAccount(e.target.value)}>
                            <option value="">Not linked</option>
                            {bankAccounts.map((a) => (
                                <option key={a.id} value={a.id}>
                                    {a.name} ({money(Math.abs(a.balance), true)})
                                </option>
                            ))}
                        </Select>
                    </Field>
                </div>
            )}
            <label className="flex items-center gap-2 text-sm">
                <Checkbox checked={carries} onChange={(e) => setCarries(e.target.checked)} />
                It carries a balance from month to month
            </label>
            {carries && (
                <div className="grid items-start gap-4 sm:grid-cols-3">
                    <Field
                        label="Balance carried"
                        error={errors.balance}
                        hint={bankAccount ? 'The bank keeps it current.' : undefined}
                    >
                        <Input
                            inputMode="decimal"
                            value={balance}
                            disabled={!!bankAccount}
                            onChange={(e) => setBalance(e.target.value)}
                        />
                    </Field>
                    <Field label="Paid toward it each month" error={errors.payment}>
                        <Input inputMode="decimal" value={payment} onChange={(e) => setPayment(e.target.value)} />
                    </Field>
                </div>
            )}
            <div className="grid items-start gap-4 sm:grid-cols-3">
                <Field label="Promo APR (%)" error={errors.promo_rate} hint="An introductory rate, if any.">
                    <Input inputMode="decimal" value={promoRate} onChange={(e) => setPromoRate(e.target.value)} />
                </Field>
                <Field label="Promo ends on" error={errors.promo_ends_on}>
                    <Input type="date" value={promoEnds} onChange={(e) => setPromoEnds(e.target.value)} />
                </Field>
            </div>
            {others.length > 0 && (
                <fieldset className="space-y-1">
                    <legend className="text-sm font-medium">Bills from other budgets can go on it too</legend>
                    <p className="text-sm text-muted-foreground">
                        Each budget sets aside for its own bills on the card. This budget’s account pays the autopay.
                    </p>
                    {others.map((budget) => (
                        <label key={budget.id} className="flex items-center gap-2 text-sm">
                            <Checkbox
                                checked={sharedWith.includes(budget.id)}
                                onChange={(e) =>
                                    setSharedWith(
                                        e.target.checked
                                            ? [...sharedWith, budget.id]
                                            : sharedWith.filter((id) => id !== budget.id),
                                    )
                                }
                            />
                            {budget.name}
                        </label>
                    ))}
                    {errors.shared_with && <p className="text-sm text-destructive">{errors.shared_with}</p>}
                </fieldset>
            )}
            {plans.length > 0 && (
                <Field
                    label="Debt management plan"
                    error={errors.debt_plan_id}
                    hint="A card in a plan is closed, and its balance counts as part of the plan's."
                >
                    <Select value={plan} onChange={(e) => setPlan(e.target.value)}>
                        <option value="">Not in a plan</option>
                        {plans.map((p) => (
                            <option key={p.id} value={p.id}>
                                {p.name}
                            </option>
                        ))}
                    </Select>
                </Field>
            )}
            <div className="flex flex-wrap justify-between gap-2">
                {card.id ? (
                    <Button
                        type="button"
                        variant="ghost"
                        onClick={() => router.delete(`/cards/${card.id}`, { preserveScroll: true, onSuccess: onDone })}
                    >
                        Remove
                    </Button>
                ) : (
                    <span />
                )}
                <div className="flex gap-2">
                    <Button type="button" variant="outline" onClick={onDone}>
                        Cancel
                    </Button>
                    <Button type="submit">Save</Button>
                </div>
            </div>
        </form>
    );
}
