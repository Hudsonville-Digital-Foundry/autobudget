import { Head } from '@inertiajs/react';
import type { ReactNode } from 'react';

import Logo from '@/components/Logo';

export default function GuestLayout({
    title,
    heading,
    wide = false,
    children,
}: {
    title: string;
    heading?: string;
    wide?: boolean;
    children: ReactNode;
}) {
    return (
        <div className="min-h-screen bg-muted/40 px-4 py-10 text-foreground sm:py-16">
            <Head title={title} />
            <main className={wide ? 'mx-auto max-w-2xl' : 'mx-auto max-w-sm'}>
                <div className="mb-8 flex items-center justify-center gap-2 text-lg font-semibold">
                    <Logo />
                    Autobudget 2
                </div>
                {heading && <h1 className="mb-6 text-center text-2xl font-semibold tracking-tight">{heading}</h1>}
                {children}
            </main>
        </div>
    );
}
