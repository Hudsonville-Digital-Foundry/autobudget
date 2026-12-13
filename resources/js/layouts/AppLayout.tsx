import { Head, Link, router, usePage } from '@inertiajs/react';
import {
    ChartLine,
    CreditCard,
    History,
    House,
    Lock,
    LogOut,
    ReceiptText,
    Settings,
    Wallet,
    type LucideIcon,
} from 'lucide-react';
import { useEffect, useState, type ReactNode } from 'react';

import AppearanceToggle from '@/components/AppearanceToggle';
import Logo from '@/components/Logo';
import { ChangeNotes, FollowAlong, HighFives, Together } from '@/components/Together';
import { Select } from '@/components/ui';
import { useShareSpot } from '@/lib/follow';
import { useHousehold } from '@/lib/live';
import { cn } from '@/lib/utils';
import type { SharedProps } from '@/types';

/**
 * The main pages. Phones show them in a tab bar at the bottom, by their short names, except the
 * ones marked header, which sit in the header there to leave the tabs room.
 */
const navigation: { href: string; label: string; short: string; icon: LucideIcon; header?: boolean }[] = [
    { href: '/', label: 'Home', short: 'Home', icon: House },
    { href: '/set-asides', label: 'Bills and goals', short: 'Bills', icon: ReceiptText },
    { href: '/spending', label: 'Spending', short: 'Spending', icon: Wallet },
    { href: '/forecast', label: 'Forecast', short: 'Forecast', icon: ChartLine },
    { href: '/debts', label: 'Loans and cards', short: 'Loans', icon: CreditCard },
    { href: '/check-ins', label: 'History', short: 'History', icon: History },
    { href: '/settings', label: 'Settings', short: 'Settings', icon: Settings, header: true },
];

export default function AppLayout({ title, children }: { title: string; children: ReactNode }) {
    const page = usePage<SharedProps>();
    const path = page.url.split('?')[0];
    const status = page.props.status;
    const [shown, setShown] = useState(status);
    const user = page.props.auth.user;
    useHousehold(user?.household_id, user?.id);
    useShareSpot();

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
                        <Link
                            href="/settings"
                            aria-label="Settings"
                            className={cn(
                                'inline-flex items-center rounded-md px-2 py-1.5 text-muted-foreground hover:bg-accent hover:text-foreground sm:hidden',
                                isActive('/settings') && 'text-primary',
                            )}
                        >
                            <Settings className="size-4" />
                        </Link>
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
                <nav className="mx-auto flex max-w-4xl gap-1 overflow-x-auto px-4 max-sm:hidden" aria-label="Main">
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
            <main key={path} className="mx-auto max-w-4xl animate-page-in px-4 pt-6 pb-28 sm:py-10">
                {children}
            </main>
            <TabBar isActive={isActive} />
            <ChangeNotes />
            <HighFives />
            {shown && (
                <div
                    role="status"
                    className="fixed inset-x-4 bottom-[calc(5rem+env(safe-area-inset-bottom))] z-40 mx-auto max-w-md animate-slide-up rounded-xl border bg-card px-4 py-3 text-sm shadow-lg sm:bottom-4"
                >
                    {shown}
                </div>
            )}
        </div>
    );
}

/** The main pages within thumb's reach on a phone, the way most phone apps put them. */
function TabBar({ isActive }: { isActive: (href: string) => boolean }) {
    return (
        <nav
            aria-label="Main"
            className="fixed inset-x-0 bottom-0 z-30 border-t bg-card/95 pb-[env(safe-area-inset-bottom)] backdrop-blur sm:hidden"
        >
            <ul className="grid grid-cols-6">
                {navigation
                    .filter((item) => !item.header)
                    .map((item) => {
                        const active = isActive(item.href);
                        const Icon = item.icon;

                        return (
                            <li key={item.href}>
                                <Link
                                    href={item.href}
                                    aria-current={active ? 'page' : undefined}
                                    className={cn(
                                        'flex flex-col items-center gap-1 pt-2.5 pb-2 text-[11px] transition-colors',
                                        active ? 'font-medium text-primary' : 'text-muted-foreground',
                                    )}
                                >
                                    <span
                                        className={cn(
                                            'flex h-7 w-12 items-center justify-center rounded-full transition-colors',
                                            active && 'bg-primary/10',
                                        )}
                                    >
                                        <Icon className="size-5" strokeWidth={active ? 2.25 : 1.75} />
                                    </span>
                                    {item.short}
                                </Link>
                            </li>
                        );
                    })}
            </ul>
        </nav>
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
