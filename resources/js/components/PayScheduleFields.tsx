import { Field, Input, Select } from '@/components/ui';
import type { MemberDraft } from '@/lib/drafts';
import { frequencyLabels } from '@/lib/format';
import type { Frequency } from '@/types';

const days = Array.from({ length: 31 }, (_, i) => i + 1);

function dayLabel(day: number): string {
    if (day === 31) return 'Last day';
    const suffix =
        day % 10 === 1 && day !== 11
            ? 'st'
            : day % 10 === 2 && day !== 12
              ? 'nd'
              : day % 10 === 3 && day !== 13
                ? 'rd'
                : 'th';

    return `${day}${suffix}`;
}

/** Name, how often, next payday and take-home pay for one person's paychecks. */
export default function PayScheduleFields({
    draft,
    onChange,
    errors,
    askName = true,
}: {
    draft: MemberDraft;
    onChange: (draft: MemberDraft) => void;
    errors: Record<string, string>;
    askName?: boolean;
}) {
    const set = (changes: Partial<MemberDraft>) => onChange({ ...draft, ...changes });

    return (
        <div className="grid items-start gap-4 sm:grid-cols-2">
            {askName && (
                <Field label="Whose paycheck" error={errors.name}>
                    <Input value={draft.name} onChange={(e) => set({ name: e.target.value })} placeholder="Sam" />
                </Field>
            )}
            <Field label="How often they're paid" error={errors.frequency}>
                <Select value={draft.frequency} onChange={(e) => set({ frequency: e.target.value as Frequency })}>
                    {Object.entries(frequencyLabels).map(([value, label]) => (
                        <option key={value} value={value}>
                            {label}
                        </option>
                    ))}
                </Select>
            </Field>
            <Field label="Next payday" error={errors.next_payday}>
                <Input type="date" value={draft.next_payday} onChange={(e) => set({ next_payday: e.target.value })} />
            </Field>
            {draft.frequency === 'semimonthly' && (
                <Field
                    label="Paid on"
                    error={errors.first_day ?? errors.second_day}
                    hint="A weekend payday moves to the Friday before."
                >
                    <div className="flex items-center gap-2">
                        <Select
                            value={draft.first_day}
                            onChange={(e) => set({ first_day: e.target.value })}
                            aria-label="First payday of the month"
                        >
                            {days.map((day) => (
                                <option key={day} value={day}>
                                    {dayLabel(day)}
                                </option>
                            ))}
                        </Select>
                        <span className="text-sm text-muted-foreground">and</span>
                        <Select
                            value={draft.second_day}
                            onChange={(e) => set({ second_day: e.target.value })}
                            aria-label="Second payday of the month"
                        >
                            {days.map((day) => (
                                <option key={day} value={day}>
                                    {dayLabel(day)}
                                </option>
                            ))}
                        </Select>
                    </div>
                </Field>
            )}
            <Field
                label="Take-home pay (optional)"
                error={errors.take_home}
                hint="One paycheck after taxes. When everyone's is known, shared bills split by income."
            >
                <Input
                    inputMode="decimal"
                    value={draft.take_home}
                    onChange={(e) => set({ take_home: e.target.value })}
                    placeholder="0.00"
                />
            </Field>
        </div>
    );
}
