import { Badge } from '@/components/ui';
import { money, shortDate, weekday } from '@/lib/format';
import type { Plan, Status, SteadyChange, Transfer } from '@/types';

export function StatusBadge({ status, plan }: { status: Status; plan: Pick<Plan, 'short_by' | 'ahead_by'> }) {
    if (status === 'short') return <Badge variant="calm">Catching up, {money(plan.short_by, true)} to go</Badge>;
    if (status === 'ahead') return <Badge variant="success">Ahead by {money(plan.ahead_by, true)}</Badge>;

    return <Badge variant="success">On track</Badge>;
}

/** The number: what each person transfers on their next payday, and what it settles to. */
export default function PlanSummary({ plan }: { plan: Plan }) {
    const catchingUp = plan.transfers.some((transfer) => transfer.amount !== base(transfer));

    return (
        <div className="space-y-4">
            <ul className="space-y-3">
                {plan.transfers.map((transfer) => (
                    <li
                        key={transfer.member_id}
                        className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1"
                    >
                        <span className="text-sm text-muted-foreground max-sm:w-full">
                            {transfer.deposit > 0
                                ? `${plan.transfers.length > 1 ? `${transfer.name}'s paycheck puts in` : 'Goes in'}`
                                : `${plan.transfers.length > 1 ? `${transfer.name} transfers` : 'Transfer'}`}{' '}
                            on {weekday(transfer.payday)}, {shortDate(transfer.payday)}
                        </span>
                        <span className="text-3xl font-semibold tracking-tight tabular-nums">
                            {money(transfer.amount)}
                        </span>
                        {transfer.deposit > 0 && (
                            <span className="w-full text-sm text-muted-foreground">{depositNote(transfer)}</span>
                        )}
                    </li>
                ))}
            </ul>
            {catchingUp && (
                <ul className="space-y-1 text-sm text-muted-foreground">
                    {plan.transfers
                        .filter((transfer) => transfer.amount !== base(transfer))
                        .map((transfer) => (
                            <li key={transfer.member_id}>{catchUpNote(plan, transfer, plan.transfers.length > 1)}</li>
                        ))}
                </ul>
            )}
            {plan.steady_changes?.[0] && (
                <p className="text-sm text-muted-foreground">{steadyChangeNote(plan.steady_changes[0])}</p>
            )}
            {plan.now_needed > 0 && (
                <p className="rounded-md bg-warning/10 px-3 py-2 text-sm text-warning">
                    One bill comes due before the next payday. Transfer {money(plan.now_needed)} now if you can, and the
                    plan takes care of the rest.
                </p>
            )}
        </div>
    );
}

/** The next payment plan to finish, and what the steady transfer drops to after it. */
export function steadyChangeNote(change: SteadyChange): string {
    const names = listNames(change.ending);
    const verb = change.ending.length > 1 ? 'are' : 'is';

    return `${names} ${verb} paid off on ${shortDate(dayBefore(change.on))}. The steady transfer drops to ${money(change.to)} after that.`;
}

function listNames(names: string[]): string {
    if (names.length <= 2) return names.join(' and ');

    return `${names.slice(0, -1).join(', ')}, and ${names.at(-1)}`;
}

function dayBefore(day: string): string {
    const d = new Date(`${day}T00:00:00Z`);
    d.setUTCDate(d.getUTCDate() - 1);

    return d.toISOString().slice(0, 10);
}

/** What lands each payday before catch-up: the direct-deposit split, or the steady transfer. */
function base(transfer: Transfer): number {
    return transfer.deposit > 0 ? transfer.deposit : transfer.steady;
}

function depositNote(transfer: Transfer): string {
    const extra = transfer.amount - transfer.deposit;
    if (extra <= 0) return `${money(transfer.deposit)} arrives by direct deposit. Nothing to transfer by hand.`;

    return `${money(transfer.deposit)} arrives by direct deposit. Transfer ${money(extra)} more by hand.`;
}

/**
 * Catch-up is largest at first, when a due date is close, then tapers. Say when the transfer first
 * drops and when it settles, instead of counting paydays that may only carry a few dollars.
 */
function catchUpNote(plan: Plan, transfer: Transfer, named: boolean): string {
    const paychecks = plan.paychecks.filter((paycheck) => paycheck.member_id === transfer.member_id);
    const drop = paychecks.find((paycheck) => paycheck.amount < transfer.amount - 100);
    const last = paychecks.filter((paycheck) => paycheck.catch_up > 0).at(-1);
    const settles = last ? paychecks[paychecks.indexOf(last) + 1] : undefined;
    const who = named ? `${transfer.name}'s transfer` : 'This';
    const parts = [`${who} is a little higher for now while the account catches up.`];
    if (drop && drop !== settles) parts.push(`It drops to ${money(drop.amount)} on ${shortDate(drop.date)}`);
    if (settles) {
        parts.push(
            `${drop && drop !== settles ? 'and settles' : 'It settles'} at ${money(base(transfer))} from ${shortDate(settles.date)}.`,
        );
    } else if (drop) {
        parts[parts.length - 1] += '.';
    }

    return parts.join(' ');
}
