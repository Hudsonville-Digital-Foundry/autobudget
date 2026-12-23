export interface AuthUser {
    id: number;
    name: string;
    email: string;
    household_id: number;
}

export interface Budget {
    id: number;
    name: string;
    owner_user_id: number | null;
    cushion: number | null;
}

export interface SharedProps {
    [key: string]: unknown;
    name: string;
    auth: { user: AuthUser | null };
    status: string | null;
    /** The budgets this person can see, oldest first. */
    budgets?: Budget[];
    current_budget?: number;
}

export type Frequency = 'weekly' | 'biweekly' | 'semimonthly' | 'monthly';
export type Unit = 'week' | 'month' | 'year' | 'once';
export type Status = 'on_track' | 'ahead' | 'short';

export interface Member {
    id: number;
    name: string;
    frequency: Frequency;
    next_payday: string;
    first_day: number | null;
    second_day: number | null;
    /** Cents per paycheck. */
    take_home: number | null;
    /** Pay that changes from check to check, such as hourly pay. */
    variable_pay: boolean;
    /** Text in the bank description of this paycheck's deposits. */
    pay_match: string | null;
    pay_match_user_id: number | null;
}

/** How a paycheck that varies has run over the last six months, in cents. */
export interface PayRange {
    count: number;
    low: number;
    typical: number;
    high: number;
    /** A take-home to plan on, or 0 until there are three checks. */
    safe: number;
    records: { id: number; paid_on: string; amount: number; source: 'bank' | 'person' }[];
}

export interface SetAside {
    id: number;
    name: string;
    kind: 'bill' | 'goal';
    amount: number;
    every: number;
    unit: Unit;
    next_due: string;
    variable: boolean;
    member_id: number | null;
    card_id: number | null;
    /** The last payment date of a plan or loan that ends, and its last payment when that differs. */
    ends_on: string | null;
    final_amount: number | null;
    notes: string | null;
}

/** Amounts are cents and rates thousandths of a percent (6875 is 6.875%). */
export interface Card {
    id: number;
    name: string;
    close_day: number;
    due_day: number;
    rewards?: string | null;
    annual_fee?: number | null;
    credit_limit?: number | null;
    rate?: number | null;
    promo_rate?: number | null;
    promo_ends_on?: string | null;
    carries_balance?: boolean;
    balance?: number | null;
    payment?: number | null;
    bank_account_id?: number | null;
    /** The debt management plan (a loan) the card is enrolled in; the card is closed. */
    debt_plan_id?: number | null;
    /** The budget whose account pays its autopay. */
    budget_id?: number;
    /** Other budgets whose bills can go on it. */
    shared_with?: number[];
}

/** Something to do at the bank after moving a bill or card to another budget. */
export interface Todo {
    id: number;
    budget_id: number | null;
    text: string;
    done_at: string | null;
}

export type DebtKind =
    | 'auto_new'
    | 'auto_used'
    | 'mortgage'
    | 'student'
    | 'personal'
    | 'pay_later'
    | 'retirement'
    | 'debt_plan'
    | 'other'
    | 'card';

export interface Loan {
    id: number;
    name: string;
    kind: DebtKind;
    servicer: string | null;
    rate: number;
    balance: number;
    payment: number;
    /** What the linked bill adds on top of the payment, such as a mortgage's escrow. */
    escrow: number | null;
    due_day: number | null;
    term_months: number | null;
    started_on: string | null;
    matures_on: string | null;
    set_aside_id: number | null;
    /** The member whose paychecks it comes out of, such as a 401(k) loan. */
    member_id: number | null;
    bank_account_id: number | null;
    notes: string | null;
}

export interface Benchmark {
    rate: number;
    label: string;
    source: string;
    as_of: string;
}

export interface DebtState {
    id: number;
    kind: DebtKind;
    name: string;
    balance: number;
    rate: number;
    current_rate: number;
    payment: number;
    monthly_interest: number;
    paid_off_on: string | null;
    months_left: number;
    interest_left: number;
    never_paid_off: boolean;
    benchmark: Benchmark | null;
    payments_left: number;
    from_paycheck: boolean;
    /** A debt management plan's monthly agency fee, and the cards in it. */
    fee: number;
    enrolled_cards: string[];
}

export interface Payoff {
    strategy: 'highest_rate' | 'smallest_balance' | 'payments_only';
    months: number;
    done_on: string | null;
    interest: number;
    order: { id: number; name: string; paid_off_on: string }[];
    stuck: boolean;
}

export interface Insight {
    kind: string;
    debt_id: number;
    debt_kind: DebtKind | '';
    level: 'warning' | 'info';
    title: string;
    detail: string;
    savings: number;
    ask_at: string[] | null;
    goal: { name: string; amount: number; due: string } | null;
}

export interface Debts {
    loans: Loan[];
    report: {
        debts: DebtState[];
        balance: number;
        payments: number;
        share_of_take_home: number | null;
        extra: number;
        payoffs: Payoff[];
        insights: Insight[];
    };
    credit_band: string;
    extra: number;
    card_average: Benchmark;
    notice: string;
    bank_balances: Record<string, number>;
}

export interface BankAccountOption {
    id: number;
    name: string;
    bank: string;
    balance: number;
}

export interface CardState {
    id: number;
    name: string;
    closes_on: string;
    /** Cents expected on the open statement. */
    statement: number;
    /** The autopay that pays the open statement. */
    statement_paid_on: string;
    payment_on: string;
    payment: number;
    /** When the statement the next autopay pays closed (or closes). */
    payment_closed_on: string;
}

export interface Transfer {
    member_id: number;
    name: string;
    payday: string;
    amount: number;
    steady: number;
    /** The direct-deposit split, or 0 when the transfer is made by hand. */
    deposit: number;
    catch_up_paydays: number;
}

export interface SplitChange {
    member_id: number;
    name: string;
    split: number;
    steady: number;
}

export interface Paycheck {
    member_id: number;
    date: string;
    steady: number;
    deposit: number;
    catch_up: number;
    amount: number;
}

export interface TimelineEvent {
    date: string;
    kind: 'payday' | 'due';
    label: string;
    amount: number;
    balance: number;
    id: number;
    /** A card's autopay rather than one bill. */
    card: boolean;
    /** Cents already spent toward a due date, so amount is only the rest. */
    paid: number;
}

export interface SetAsideState {
    id: number;
    monthly: number;
    per_paycheck: Record<string, number>;
    next_due: string | null;
    should_have: number;
    last_due: string | null;
    payments_left: number;
    left: number;
    ended: boolean;
}

/** A drop in the steady transfer the day after payment plans make their last payment. */
export interface SteadyChange {
    on: string;
    ending: string[];
    from: number;
    to: number;
    by_member: Record<string, number>;
}

export interface MonthTotal {
    month: string;
    lowest: number;
    end: number;
}

export interface Plan {
    status: Status;
    short_by: number;
    ahead_by: number;
    now_needed: number;
    estimated_balance: number;
    balance_on: string;
    cushion: number;
    covered_through: string | null;
    transfers: Transfer[];
    steady_total: number;
    deposit_total: number;
    split_changes: SplitChange[];
    steady_changes: SteadyChange[];
    /** A cushion to suggest because someone's pay varies, or 0. */
    cushion_hint: number;
    paychecks: Paycheck[];
    timeline: TimelineEvent[];
    set_asides: SetAsideState[];
    months: MonthTotal[];
    cards: CardState[];
}

export interface CheckIn {
    id: number;
    balance: number;
    on: string;
    note: string | null;
    status: Status;
    transfer: number;
    short_by: number;
    ahead_by: number;
}

/** Spent against planned for one bill or goal, for the due date today counts toward. Cents. */
export interface SetAsideSpending {
    id: number;
    name: string;
    kind: 'bill' | 'goal';
    variable: boolean;
    due_on: string;
    /** The first day that counts, or null for a one-time goal, where everything counts. */
    from: string | null;
    planned: number;
    spent: number;
    /** Negative once spending goes past the plan. */
    left: number;
    matches: number;
    level: '' | 'close' | 'over';
}

/** A bill or goal a transaction paid for; amount is cents spent, negative for a refund. */
export interface MatchView {
    set_aside_id: number;
    name: string;
    amount: number;
    due_on: string;
    /** A rule matched it, not a person. */
    rule: boolean;
}

export interface BankTransaction {
    id: number;
    bank_account_id: number;
    posted_on: string | null;
    /** Cents, negative for money out. */
    amount: number;
    description: string;
    pending: boolean;
    account: string;
    matches: MatchView[];
}

/** A bill or goal a transaction can be matched to. */
export interface SetAsideOption {
    id: number;
    name: string;
    kind: 'bill' | 'goal';
    budget_id: number;
    budget: string;
}

export interface MatchRule {
    id: number;
    pattern: string;
    set_aside_id: number;
    set_aside: string;
    budget: string;
}

/** The household's own Claude API key, as Settings shows it. Amounts are cents. */
export interface ClaudeKey {
    model: string;
    key_hint: string;
    monthly_limit: number;
    spent: number;
    saved_by: string;
    checked_at: string | null;
    last_error: string | null;
}

/** Claude's suggested bill or goal for an unmatched purchase. */
export interface MatchSuggestion {
    transaction_id: number;
    description: string;
    amount: number;
    posted_on: string | null;
    account: string;
    set_aside_id: number;
    set_aside: string;
    budget: string;
    reason: string | null;
    rule: string | null;
}

/** A rule Claude proposes for a purchase people keep matching by hand. */
export interface RuleSuggestion {
    id: number;
    pattern: string;
    set_aside_id: number;
    set_aside: string;
    budget: string;
    reason: string | null;
    seen: number;
}
