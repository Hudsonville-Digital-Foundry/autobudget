import type { Frequency, Member, SetAside, Unit } from '@/types';

import { amountField } from './format';

/** A pay schedule as a form holds it: every field is text until it's sent. */
export interface MemberDraft {
    name: string;
    frequency: Frequency;
    next_payday: string;
    first_day: string;
    second_day: string;
    take_home: string;
    /** Pay that changes from check to check. */
    variable_pay?: boolean;
    /** How the paycheck's deposits read on a bank statement. */
    pay_match?: string;
}

export interface SetAsideDraft {
    name: string;
    kind: 'bill' | 'goal';
    amount: string;
    every: string;
    unit: Unit;
    next_due: string;
    variable: boolean;
    member_id: string;
    card_id: string;
    /** never, after a number of payments, or on a date: for a payment plan or loan that ends. */
    ends: 'never' | 'payments' | 'date';
    payments_left: string;
    ends_on: string;
    final_amount: string;
    notes: string;
}

export function blankMember(today: string, name = ''): MemberDraft {
    return { name, frequency: 'biweekly', next_payday: today, first_day: '1', second_day: '15', take_home: '' };
}

export function memberDraft(member: Member): MemberDraft {
    return {
        name: member.name,
        frequency: member.frequency,
        next_payday: member.next_payday,
        first_day: member.first_day ? String(member.first_day) : '1',
        second_day: member.second_day ? String(member.second_day) : '15',
        take_home: amountField(member.take_home),
        variable_pay: member.variable_pay,
        pay_match: member.pay_match ?? '',
    };
}

const blankToNull = (value: string) => (value.trim() === '' ? null : value.trim());

export function memberPayload(draft: MemberDraft) {
    const semimonthly = draft.frequency === 'semimonthly';

    return {
        name: draft.name,
        frequency: draft.frequency,
        next_payday: draft.next_payday,
        first_day: semimonthly ? Number(draft.first_day) : null,
        second_day: semimonthly ? Number(draft.second_day) : null,
        take_home: blankToNull(draft.take_home),
        variable_pay: draft.variable_pay ?? false,
        pay_match: blankToNull(draft.pay_match ?? ''),
    };
}

export function blankSetAside(today: string, kind: 'bill' | 'goal' = 'bill'): SetAsideDraft {
    return {
        name: '',
        kind,
        amount: '',
        every: '1',
        unit: kind === 'goal' ? 'once' : 'month',
        next_due: today,
        variable: false,
        member_id: '',
        card_id: '',
        ends: 'never',
        payments_left: '',
        ends_on: '',
        final_amount: '',
        notes: '',
    };
}

export function setAsideDraft(setAside: SetAside): SetAsideDraft {
    return {
        name: setAside.name,
        kind: setAside.kind,
        amount: amountField(setAside.amount),
        every: String(setAside.every || 1),
        unit: setAside.unit,
        next_due: setAside.next_due,
        variable: setAside.variable,
        member_id: setAside.member_id ? String(setAside.member_id) : '',
        card_id: setAside.card_id ? String(setAside.card_id) : '',
        ends: setAside.ends_on ? 'date' : 'never',
        payments_left: '',
        ends_on: setAside.ends_on ?? '',
        final_amount: setAside.final_amount ? amountField(setAside.final_amount) : '',
        notes: setAside.notes ?? '',
    };
}

export function setAsidePayload(draft: SetAsideDraft) {
    return {
        name: draft.name,
        kind: draft.kind,
        amount: draft.amount.trim() === '' ? '0' : draft.amount.trim(),
        every: Math.max(1, Number(draft.every) || 1),
        unit: draft.unit,
        next_due: draft.next_due,
        variable: draft.variable,
        member_id: draft.member_id ? Number(draft.member_id) : null,
        card_id: draft.card_id ? Number(draft.card_id) : null,
        ...endsPayload(draft),
        notes: blankToNull(draft.notes),
    };
}

function endsPayload(draft: SetAsideDraft) {
    const ends = draft.unit === 'once' ? 'never' : (draft.ends ?? 'never');

    return {
        ends_on: ends === 'date' ? blankToNull(draft.ends_on) : null,
        payments_left: ends === 'payments' && draft.payments_left.trim() !== '' ? Number(draft.payments_left) : null,
        final_amount: ends === 'never' ? null : blankToNull(draft.final_amount),
    };
}

/** Picks the errors for one item of a list out of a form's errors, such as members.0.name. */
export function errorsAt(errors: Record<string, string>, prefix: string): Record<string, string> {
    const found: Record<string, string> = {};
    for (const [key, message] of Object.entries(errors)) {
        if (key.startsWith(prefix)) found[key.slice(prefix.length)] = message;
    }

    return found;
}
