import { Head, Link } from '@inertiajs/react';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

export default function Error({ error }: Props) {
    return (
        <div className="flex min-h-screen items-center justify-center bg-background px-6 text-foreground">
            <Head title={String(error.status)} />
            <main className="text-center">
                <p className="text-xl font-semibold">{headline(error.status)}</p>
                <p className="mx-auto mt-2 max-w-sm text-sm text-muted-foreground">{explain(error.status)}</p>
                <p className="mt-4 text-xs text-muted-foreground/70">
                    {error.status} {error.message}
                </p>
                <Link href="/" className="mt-6 inline-block text-sm text-primary hover:underline">
                    Back to your budget
                </Link>
            </main>
        </div>
    );
}

function headline(status: number): string {
    if (status === 404) return "This page isn't here";
    if (status === 403) return "This one isn't yours to open";
    if (status === 419) return 'This page sat open a while';
    if (status === 429) return 'Let’s take a breath';

    return 'Something didn’t work on our side';
}

function explain(status: number): string {
    if (status === 404) return 'It may have moved or been put away. Your budget is right where you left it.';
    if (status === 403) return 'It belongs to someone else in the household, or to another household.';
    if (status === 419) return 'Go back, reload the page, and try once more.';
    if (status === 429) return 'That was a lot of tries in a short time. Wait a minute, then try again.';

    return 'Try again in a moment. If it keeps happening, the server log says what went wrong.';
}
