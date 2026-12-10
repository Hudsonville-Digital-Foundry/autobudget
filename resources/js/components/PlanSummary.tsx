import { Badge } from '@/components/ui';
import { money, shortDate, weekday } from '@/lib/format';
import type { Plan, Status, Transfer } from '@/types';

export function StatusBadge({ status, plan }: { status: Status; plan: Pick<Plan, 'short_by' | 'ahead_by'> }) {
    if (status === 'short') return <Badge variant="warning">Catching up {money(plan.short_by, true)}</Badge>;
    if (status === 'ahead') return <Badge variant="info">Ahead by {money(plan.ahead_by, true)}</Badge>;

    return <Badge variant="success">On track</Badge>;
}

/** The number: what each person moves on their next payday, and what it settles to. */
export default function PlanSummary({ plan }: { plan: Plan }) {
    const catchingUp = plan.transfers.some((transfer) => transfer.amount !== transfer.steady);

    return (
        <div className="space-y-4">
            <ul className="space-y-3">
                {plan.transfers.map((transfer) => (
                    <li
                        key={transfer.member_id}
                        className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1"
                    >
                        <span className="text-sm text-muted-foreground">
                            {plan.transfers.length > 1 ? `${transfer.name} moves` : 'Move'} on{' '}
                            {weekday(transfer.payday)}, {shortDate(transfer.payday)}
                        </span>
                        <span className="text-3xl font-semibold tracking-tight tabular-nums">
                            {money(transfer.amount)}
                        </span>
                    </li>
                ))}
            </ul>
            {catchingUp && (
                <ul className="space-y-1 text-sm text-muted-foreground">
                    {plan.transfers
                        .filter((transfer) => transfer.amount !== transfer.steady)
                        .map((transfer) => (
                            <li key={transfer.member_id}>{catchUpNote(plan, transfer, plan.transfers.length > 1)}</li>
                        ))}
                </ul>
            )}
            {plan.now_needed > 0 && (
                <p className="rounded-md bg-warning/10 px-3 py-2 text-sm text-warning">
                    A bill comes due before the next payday. Move {money(plan.now_needed)} now if you can.
                </p>
            )}
        </div>
    );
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
    const parts = [`${who} is higher for now while the account catches up.`];
    if (drop && drop !== settles) parts.push(`It drops to ${money(drop.amount)} on ${shortDate(drop.date)}`);
    if (settles) {
        parts.push(
            `${drop && drop !== settles ? 'and settles' : 'It settles'} at ${money(transfer.steady)} from ${shortDate(settles.date)}.`,
        );
    } else if (drop) {
        parts[parts.length - 1] += '.';
    }

    return parts.join(' ');
}
