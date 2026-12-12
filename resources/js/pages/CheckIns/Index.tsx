import CheckInForm from '@/components/CheckInForm';
import { StatusBadge } from '@/components/PlanSummary';
import { Cell, PageHeader, Panel, Table } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { money, shortDate } from '@/lib/format';
import type { CheckIn, Member } from '@/types';

export default function CheckIns({
    check_ins,
    today,
    members,
}: {
    check_ins: CheckIn[];
    today: string;
    members: Member[];
}) {
    return (
        <AppLayout title="History">
            <PageHeader
                title="History"
                description="Every balance entered or synced from the bank, and how the plan stood then."
            />
            <Panel title="Enter a balance" className="mb-6">
                <CheckInForm today={today} members={members} />
            </Panel>
            <Panel>
                <Table
                    headers={['Date', 'Balance', 'Status', 'Next transfer', 'Note']}
                    hideOnPhones={[4, 5]}
                    empty="No balances yet."
                >
                    {check_ins.map((checkIn) => (
                        <tr key={checkIn.id}>
                            <Cell>{shortDate(checkIn.on)}</Cell>
                            <Cell className="tabular-nums">{money(checkIn.balance)}</Cell>
                            <Cell>
                                <StatusBadge status={checkIn.status} plan={checkIn} />
                            </Cell>
                            <Cell className="tabular-nums">{money(checkIn.transfer)}</Cell>
                            <Cell className="text-muted-foreground">{checkIn.note}</Cell>
                        </tr>
                    ))}
                </Table>
            </Panel>
        </AppLayout>
    );
}
