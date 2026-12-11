import type { Frequency, Unit } from '@/types';

const dollars = new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD' });
const wholeDollars = new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD', maximumFractionDigits: 0 });

/** Cents as dollars, such as $1,234.56. Whole shows no cents. */
export function money(cents: number, whole = false): string {
    return (whole ? wholeDollars : dollars).format(cents / 100);
}

/** Cents as the plain number a form field takes, such as 612.00. */
export function amountField(cents: number | null | undefined): string {
    return cents === null || cents === undefined ? '' : (cents / 100).toFixed(2);
}

function parse(day: string): Date {
    const [year, month, date] = day.split('-').map(Number);

    return new Date(year, month - 1, date);
}

/** A YYYY-MM-DD date as Mar 3, with the year when it isn't this one. */
export function shortDate(day: string): string {
    const date = parse(day);
    const sameYear = date.getFullYear() === new Date().getFullYear();

    return date.toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: sameYear ? undefined : 'numeric' });
}

/** A date as Mar 3, never with the year, for lists that only span a few weeks. */
export function dayMonth(day: string): string {
    return parse(day).toLocaleDateString('en-US', { month: 'short', day: 'numeric' });
}

export function weekday(day: string): string {
    return parse(day).toLocaleDateString('en-US', { weekday: 'short' });
}

export function monthName(month: string): string {
    return parse(`${month}-01`).toLocaleDateString('en-US', { month: 'long', year: 'numeric' });
}

export function addDays(day: string, days: number): string {
    const date = parse(day);
    date.setDate(date.getDate() + days);

    return isoDate(date);
}

export function isoDate(date: Date): string {
    const pad = (n: number) => String(n).padStart(2, '0');

    return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
}

export const frequencyLabels: Record<Frequency, string> = {
    weekly: 'Every week',
    biweekly: 'Every two weeks',
    semimonthly: 'Twice a month',
    monthly: 'Once a month',
};

/** How often a set-aside comes due, in words: every month, every 6 months, once. */
export function repeatLabel(every: number, unit: Unit): string {
    if (unit === 'once') return 'once';
    if (every <= 1) return `every ${unit}`;
    if (unit === 'week' && every === 2) return 'every two weeks';

    return `every ${every} ${unit}s`;
}

/** A rate in thousandths of a percent as a percent, such as 6.875%. */
export function percent(rate: number): string {
    const fixed = (rate / 1000).toFixed(3).replace(/0$/, '');

    return `${fixed}%`;
}

/** A rate as the plain number a form field takes, such as 6.875. */
export function rateField(rate: number | null | undefined): string {
    return rate === null || rate === undefined ? '' : String(rate / 1000);
}

/** A field left blank as null, otherwise its trimmed text. */
export function blankNull(value: string): string | null {
    return value.trim() === '' ? null : value.trim();
}
