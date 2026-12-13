import { router, usePage } from '@inertiajs/react';
import { Eye, Hand, X } from 'lucide-react';
import { useEffect, useRef, useState, useSyncExternalStore } from 'react';

import { Button } from '@/components/ui';
import { postJSON } from '@/lib/http';
import { live, usePresence, type Change, type Person, type Signal } from '@/lib/live';
import { cn } from '@/lib/utils';
import type { SharedProps } from '@/types';

/** What each page is called, so "Hannah is on Bills and goals" reads naturally. */
const pageNames: [string, string][] = [
    ['/set-asides', 'Bills and goals'],
    ['/forecast', 'Forecast'],
    ['/debts', 'Loans and cards'],
    ['/check-ins', 'History'],
    ['/settings', 'Settings'],
];

export function pageName(path: string): string {
    return pageNames.find(([prefix]) => path.startsWith(prefix))?.[1] ?? 'Home';
}

/* Following someone keeps this tab on whatever page they open. It lasts until they leave or
 * the person following goes somewhere on their own. */
let following: number | null = null;
const followListeners = new Set<() => void>();

function setFollowing(userId: number | null) {
    following = userId;
    followListeners.forEach((listener) => listener());
}

function useFollowing(): number | null {
    return useSyncExternalStore(
        (listener) => {
            followListeners.add(listener);
            return () => {
                followListeners.delete(listener);
            };
        },
        () => following,
        () => null,
    );
}

/**
 * Who else in the household has the app open, in the header. Tapping someone offers to follow
 * along with them or send a high five.
 */
export function Together() {
    const people = usePresence();
    const [open, setOpen] = useState(false);
    const box = useRef<HTMLDivElement>(null);

    useEffect(() => {
        if (!open) return;
        const close = (event: MouseEvent) => {
            if (!box.current?.contains(event.target as Node)) setOpen(false);
        };
        document.addEventListener('mousedown', close);

        return () => document.removeEventListener('mousedown', close);
    }, [open]);

    if (people.length === 0) return null;
    const names = people.map((person) => person.name);
    const summary =
        names.length === 1 ? `${names[0]} is here` : `${names.slice(0, -1).join(', ')} and ${names.at(-1)} are here`;

    return (
        <div ref={box} className="relative">
            <button
                type="button"
                onClick={() => setOpen(!open)}
                aria-expanded={open}
                className="flex animate-fade-in items-center gap-2 rounded-full border border-primary/25 bg-primary/5 py-1 pr-3 pl-1 text-sm text-foreground hover:bg-primary/10"
            >
                <span className="flex -space-x-1.5">
                    {people.map((person) => (
                        <Avatar key={person.user_id} person={person} />
                    ))}
                </span>
                <span className="max-sm:sr-only">{summary}</span>
            </button>
            {open && (
                <div className="absolute right-0 z-50 mt-2 w-72 animate-pop-in rounded-xl border bg-popover p-2 text-popover-foreground shadow-lg">
                    {people.map((person) => (
                        <PersonRow key={person.user_id} person={person} onDone={() => setOpen(false)} />
                    ))}
                </div>
            )}
        </div>
    );
}

function PersonRow({ person, onDone }: { person: Person; onDone: () => void }) {
    const [sent, setSent] = useState(false);
    const path = usePage().url.split('?')[0];
    const together = path === person.page;

    const highFive = async () => {
        await postJSON('/high-fives', { to: person.user_id });
        setSent(true);
        setTimeout(onDone, 900);
    };

    return (
        <div className="rounded-lg p-2">
            <div className="flex items-center gap-2.5">
                <Avatar person={person} large />
                <div className="min-w-0">
                    <p className="text-sm font-medium">{person.name}</p>
                    <p className="text-xs text-muted-foreground">
                        {together ? 'Here on this page with you' : `Looking at ${pageName(person.page)}`}
                    </p>
                </div>
            </div>
            <div className="mt-3 flex gap-2">
                <Button
                    size="sm"
                    variant="outline"
                    className="flex-1"
                    onClick={() => {
                        setFollowing(person.user_id);
                        if (!together) followTo(person.page);
                        onDone();
                    }}
                >
                    <Eye /> Follow along
                </Button>
                <Button size="sm" variant="outline" className="flex-1" onClick={highFive} disabled={sent}>
                    <Hand /> {sent ? 'Sent' : 'High five'}
                </Button>
            </div>
        </div>
    );
}

function Avatar({ person, large = false }: { person: Person; large?: boolean }) {
    return (
        <span
            className={cn(
                'relative inline-flex items-center justify-center rounded-full bg-primary font-medium text-primary-foreground ring-2 ring-card',
                large ? 'size-9 text-sm' : 'size-6 text-xs',
            )}
            title={person.name}
        >
            {person.name.slice(0, 1).toUpperCase()}
            <span className="absolute -right-0.5 -bottom-0.5 size-2.5 rounded-full bg-success ring-2 ring-card" />
        </span>
    );
}

let followVisit = false;

function followTo(page: string) {
    followVisit = true;
    router.visit(page, { preserveScroll: false, onFinish: () => (followVisit = false) });
}

/**
 * While following someone, goes wherever they go, with a quiet bar saying so. Going somewhere on
 * your own, or them leaving, ends it.
 */
export function FollowAlong() {
    const people = usePresence();
    const followingId = useFollowing();
    const path = usePage().url.split('?')[0];
    const person = people.find((someone) => someone.user_id === followingId);

    useEffect(() => {
        if (followingId === null) return;
        if (!person) {
            setFollowing(null);
            return;
        }
        if (person.page !== path) followTo(person.page);
    }, [followingId, person?.page]);

    useEffect(() => {
        return router.on('navigate', () => {
            if (!followVisit && following !== null && person && person.page !== location.pathname) setFollowing(null);
        });
    }, [person?.page]);

    if (!person) return null;

    return (
        <div className="sticky top-0 z-30 animate-fade-in border-b border-primary/20 bg-primary/10 text-sm">
            <div className="mx-auto flex max-w-4xl items-center gap-2 px-4 py-2">
                <Eye className="size-4 text-primary" />
                <span>
                    Following {person.name} on {pageName(person.page)}
                </span>
                <button
                    type="button"
                    onClick={() => setFollowing(null)}
                    className="ml-auto inline-flex items-center gap-1 rounded-md px-2 py-0.5 text-muted-foreground hover:bg-primary/10 hover:text-foreground"
                >
                    <X className="size-3.5" /> Stop
                </button>
            </div>
        </div>
    );
}

type Note = { id: number; text: string };

/**
 * A gentle note when someone else changes something, such as "Hannah added Netflix", so a page
 * that updates on its own never changes out of nowhere.
 */
export function ChangeNotes() {
    const me = usePage<SharedProps>().props.auth.user?.id;
    const [notes, setNotes] = useState<Note[]>([]);

    useEffect(
        () =>
            live.onChange((change: Change) => {
                if (!change.note || !change.by || change.by === me) return;
                const note = { id: Date.now() + Math.random(), text: `${change.by_name} ${change.note}` };
                setNotes((shown) => [...shown.slice(-2), note]);
                setTimeout(() => setNotes((shown) => shown.filter((other) => other.id !== note.id)), 6000);
            }),
        [me],
    );

    return (
        <div
            className="pointer-events-none fixed bottom-[calc(5rem+env(safe-area-inset-bottom))] left-4 z-40 flex max-w-xs flex-col gap-2 sm:bottom-4"
            aria-live="polite"
        >
            {notes.map((note) => (
                <div key={note.id} className="animate-slide-up rounded-xl border bg-card px-4 py-3 text-sm shadow-lg">
                    {note.text}
                </div>
            ))}
        </div>
    );
}

/** A high five from someone else fills the screen for a moment, with the chance to send one back. */
export function HighFives() {
    const [signal, setSignal] = useState<Signal | null>(null);
    const [returned, setReturned] = useState(false);

    useEffect(
        () =>
            live.onSignal((received) => {
                if (received.kind !== 'high_five') return;
                setSignal(received);
                setReturned(false);
            }),
        [],
    );

    useEffect(() => {
        if (!signal) return;
        const timer = setTimeout(() => setSignal(null), 5000);

        return () => clearTimeout(timer);
    }, [signal]);

    if (!signal) return null;

    return (
        <div
            className="fixed inset-0 z-50 flex items-center justify-center bg-background/40 p-4 backdrop-blur-[2px] animate-fade-in"
            onClick={() => setSignal(null)}
        >
            <div
                className="animate-high-five rounded-2xl border bg-card px-8 py-7 text-center shadow-xl"
                onClick={(event) => event.stopPropagation()}
            >
                <div className="mx-auto flex size-16 items-center justify-center rounded-full bg-primary/10 text-primary">
                    <Hand className="size-8 animate-wave" />
                </div>
                <p className="mt-4 text-lg font-semibold">{signal.from.name} sent you a high five</p>
                <p className="mt-1 text-sm text-muted-foreground">A little cheer, just for you.</p>
                <Button
                    className="mt-5"
                    disabled={returned}
                    onClick={async () => {
                        await postJSON('/high-fives', { to: signal.from.user_id });
                        setReturned(true);
                        setTimeout(() => setSignal(null), 900);
                    }}
                >
                    <Hand /> {returned ? 'Sent back' : 'High five back'}
                </Button>
            </div>
        </div>
    );
}
