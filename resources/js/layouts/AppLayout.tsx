import { Head, Link, router, usePage } from '@inertiajs/react';
import { Lock, LogOut } from 'lucide-react';
import { useEffect, useState, type ReactNode } from 'react';

import AppearanceToggle from '@/components/AppearanceToggle';
import Logo from '@/components/Logo';
import { ChangeNotes, FollowAlong, HighFives, Together } from '@/components/Together';
import { Select } from '@/components/ui';
import { useHousehold } from '@/lib/live';
import { cn } from '@/lib/utils';
import type { SharedProps } from '@/types';

const navigation = [
    { href: '/', label: 'Home' },
    { href: '/set-asides', label: 'Bills and goals' },
    { href: '/forecast', label: 'Forecast' },
    { href: '/debts', label: 'Loans and cards' },
    { href: '/check-ins', label: 'History' },
    { href: '/settings', label: 'Settings' },
];

export default function AppLayout({ title, children }: { title: string; children: ReactNode }) {
    const page = usePage<SharedProps>();
    const path = page.url.split('?')[0];
    const status = page.props.status;
    const [shown, setShown] = useState(status);
    const user = page.props.auth.user;
    useHousehold(user?.household_id, user?.id);

    useEffect(() => {
        setShown(status);
        if (!status) return;
        const timer = setTimeout(() => setShown(null), 5000);

        return () => clearTimeout(timer);
    }, [status, page.url]);

    const isActive = (href: string) => (href === '/' ? path === '/' : path.startsWith(href));

    return (
        <div className="min-h-screen bg-background text-foreground">
            <Head title={title} />
            <header className="border-b bg-card">
                <div className="mx-auto flex max-w-4xl items-center gap-4 px-4 py-3">
                    <Link href="/" className="flex items-center gap-2 font-semibold">
                        <Logo />
                        <span className="max-sm:sr-only">Autobudget 2</span>
                    </Link>
                    <BudgetSwitcher />
                    <div className="ml-auto flex items-center gap-1">
                        <Together />
                        <AppearanceToggle />
                        <button
                            type="button"
                            onClick={() => router.post('/logout')}
                            className="inline-flex items-center gap-1.5 rounded-md px-2 py-1.5 text-sm text-muted-foreground hover:bg-accent hover:text-foreground"
                        >
                            <LogOut className="size-4" />
                            <span className="max-sm:sr-only">Sign out</span>
                        </button>
                    </div>
                </div>
                <nav className="mx-auto flex max-w-4xl gap-1 overflow-x-auto px-4" aria-label="Main">
                    {navigation.map((item) => (
                        <Link
                            key={item.href}
                            href={item.href}
                            className={cn(
                                '-mb-px border-b-2 px-3 py-2 text-sm whitespace-nowrap',
                                isActive(item.href)
                                    ? 'border-primary font-medium text-foreground'
                                    : 'border-transparent text-muted-foreground hover:text-foreground',
                            )}
                        >
                            {item.label}
                        </Link>
                    ))}
                </nav>
            </header>
            <FollowAlong />
            <main key={path} className="mx-auto max-w-4xl animate-page-in px-4 py-6 sm:py-10">
                {children}
            </main>
            <ChangeNotes />
            <HighFives />
            {shown && (
                <div
                    role="status"
                    className="fixed inset-x-4 bottom-4 z-40 mx-auto max-w-md rounded-lg border bg-card px-4 py-3 text-sm shadow-lg"
                >
                    {shown}
                </div>
            )}
        </div>
    );
}

/** Picks which budget the pages show, once the household has more than one. */
function BudgetSwitcher() {
    const { budgets = [], current_budget } = usePage<SharedProps>().props;
    if (budgets.length < 2) return null;
    const current = budgets.find((budget) => budget.id === current_budget);

    return (
        <label className="flex min-w-0 items-center gap-1.5">
            <span className="sr-only">Budget</span>
            {current?.owner_user_id && (
                <Lock className="size-3.5 shrink-0 text-muted-foreground" aria-label="Private" />
            )}
            <Select
                value={current_budget}
                onChange={(event) =>
                    router.put('/current-budget', { budget_id: Number(event.target.value) }, { preserveScroll: true })
                }
                className="h-8 max-w-48 py-0 text-sm"
            >
                {budgets.map((budget) => (
                    <option key={budget.id} value={budget.id}>
                        {budget.name}
                    </option>
                ))}
            </Select>
        </label>
    );
}
