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
    notes: string | null;
}

export interface Card {
    id: number;
    name: string;
    close_day: number;
    due_day: number;
}

export interface CardState {
    id: number;
    name: string;
    closes_on: string;
    /** Cents expected on the open statement. */
    statement: number;
    payment_on: string;
    payment: number;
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
}

export interface SetAsideState {
    id: number;
    monthly: number;
    per_paycheck: Record<string, number>;
    next_due: string | null;
    should_have: number;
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
