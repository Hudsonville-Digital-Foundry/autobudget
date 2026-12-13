import { router, usePage } from '@inertiajs/react';
import { useEffect, useRef, useSyncExternalStore } from 'react';

import { sendJSON } from '@/lib/http';
import { live, usePresence, type Person } from '@/lib/live';
import type { SharedProps } from '@/types';

/*
 * Following along: one person's screen shows what another's does. Every tab tells the server where
 * it is (its budget, the window it has open, and the part of the page in view) whenever someone
 * else in the household is here, and a tab that follows someone goes to the same place.
 */

/** How far below the top of the screen counts as "what I'm looking at". */
const line = 72;

type Store<T> = { get: () => T; set: (value: T) => void; subscribe: (listener: () => void) => () => void };

function store<T>(initial: T): Store<T> {
    let value = initial;
    const listeners = new Set<() => void>();

    return {
        get: () => value,
        set: (next) => {
            value = next;
            listeners.forEach((listener) => listener());
        },
        subscribe: (listener) => {
            listeners.add(listener);
            return () => {
                listeners.delete(listener);
            };
        },
    };
}

/* Who this tab follows. It lasts until they leave or this person goes somewhere on their own. */
const following = store<number | null>(null);
/* The windows this tab has open, by the component that opened them. */
const windows = new Map<symbol, string>();
const myWindow = store('');

export const setFollowing = following.set;

export function useFollowing(): number | null {
    return useSyncExternalStore(following.subscribe, following.get, () => null);
}

/** The person this tab follows, while they're here. */
export function useFollowed(): Person | undefined {
    const people = usePresence();
    const id = useFollowing();

    return people.find((person) => person.user_id === id);
}

/**
 * Shares a window (a dialog or an inline form) with followers, and opens the same one when the
 * person this tab follows opens it. Keys start with one of the prefixes, such as set-aside:12 or
 * set-aside:new-bill; open gets the key to show, or null to close.
 */
export function useSharedWindow(prefixes: string[], current: string | null, open: (key: string | null) => void) {
    const id = useRef(Symbol('window')).current;
    const person = useFollowed();
    const path = usePage().url.split('?')[0];
    const opener = useRef(open);
    opener.current = open;

    useEffect(() => {
        if (current) windows.set(id, current);
        else windows.delete(id);
        myWindow.set([...windows.values()][0] ?? '');

        return () => {
            windows.delete(id);
            myWindow.set([...windows.values()][0] ?? '');
        };
    }, [current]);

    const theirs = person && person.page === path ? person.window : null;
    useEffect(() => {
        if (theirs === null) return;
        const mine = theirs !== '' && prefixes.some((prefix) => theirs.startsWith(prefix));
        if (mine && theirs !== current) opener.current(theirs);
        else if (!mine && current) opener.current(null);
    }, [theirs]);
}

/** The id at the end of a window key, such as 12 in set-aside:12, or 0 for a new one. */
export function windowId(key: string): number {
    return Number(key.split(':')[1]) || 0;
}

/** The section at the top of the screen and how far down it is, for followers to scroll to. */
function anchorInView(): { anchor: string; offset: number } {
    let found: HTMLElement | null = null;
    document.querySelectorAll<HTMLElement>('[data-follow]').forEach((element) => {
        if (element.getBoundingClientRect().top <= line) found = element;
    });
    if (!found || window.scrollY < 8) return { anchor: '', offset: 0 };
    const box = (found as HTMLElement).getBoundingClientRect();
    const offset = box.height > 0 ? Math.min(1, Math.max(0, (line - box.top) / box.height)) : 0;

    return { anchor: (found as HTMLElement).dataset.follow!.slice(0, 80), offset: Math.round(offset * 1000) / 1000 };
}

function scrollToAnchor(anchor: string, offset: number) {
    if (!anchor) {
        window.scrollTo({ top: 0, behavior: 'smooth' });
        return;
    }
    const element = document.querySelector<HTMLElement>(`[data-follow="${CSS.escape(anchor)}"]`);
    if (!element) return;
    const box = element.getBoundingClientRect();
    window.scrollTo({ top: window.scrollY + box.top + offset * box.height - line, behavior: 'smooth' });
}

/** Tells the server where this tab is, while anyone else in the household is here to follow it. */
export function useShareSpot() {
    const people = usePresence();
    const anyone = people.length > 0;
    const { url, props } = usePage<SharedProps>();
    const budget = props.current_budget ?? 0;
    const windowKey = useSyncExternalStore(myWindow.subscribe, myWindow.get, () => '');
    const followingId = useFollowing();
    const last = useRef('');

    useEffect(() => {
        if (!anyone) {
            last.current = '';
            return;
        }
        let timer: ReturnType<typeof setTimeout> | undefined;
        const send = (force = false) => {
            const spot = {
                tab: live.tab,
                budget_id: budget,
                window: myWindow.get(),
                ...anchorInView(),
                following: following.get() ?? 0,
            };
            const body = JSON.stringify(spot);
            if (!force && body === last.current) return;
            last.current = body;
            void sendJSON('PUT', '/presence', spot);
        };
        const soon = () => {
            clearTimeout(timer);
            timer = setTimeout(send, 200);
        };

        send();
        window.addEventListener('scroll', soon, { passive: true });
        window.addEventListener('resize', soon);
        const stopOpen = live.onOpen(() => send(true));

        return () => {
            clearTimeout(timer);
            window.removeEventListener('scroll', soon);
            window.removeEventListener('resize', soon);
            stopOpen();
        };
    }, [anyone, url, budget, windowKey, followingId]);
}

let followVisit = false;

/** True while a visit that following started is underway, so it doesn't count as going off on your own. */
export const visitingForFollow = () => followVisit;

function followVisitTo(visit: (done: () => void) => void) {
    followVisit = true;
    visit(() => (followVisit = false));
}

/** Goes to the page someone else is on. */
export function followTo(page: string) {
    followVisitTo((done) => router.visit(page, { preserveScroll: false, onFinish: done }));
}

/**
 * Keeps this tab where the followed person is: their page, their budget (when this person can see
 * it), and the part of the page they're looking at. Windows follow through useSharedWindow.
 */
export function useFollowAlong(person: Person | undefined) {
    const { url, props } = usePage<SharedProps>();
    const path = url.split('?')[0];
    const { budgets = [], current_budget } = props;
    const me = props.auth.user?.id;
    const followingId = useFollowing();

    useEffect(() => {
        if (followingId === null) return;
        if (!person || person.following === me) {
            setFollowing(null);
            return;
        }
        if (person.page !== path) followTo(person.page);
    }, [followingId, person?.page]);

    const canSee = budgets.some((budget) => budget.id === person?.budget_id);
    useEffect(() => {
        if (!person || !canSee || person.budget_id === current_budget || followVisit) return;
        followVisitTo((done) =>
            router.put(
                '/current-budget',
                { budget_id: person.budget_id },
                { preserveScroll: true, preserveState: true, onFinish: done },
            ),
        );
    }, [person?.budget_id, current_budget, canSee]);

    useEffect(() => {
        if (!person || person.page !== path) return;
        // Let the page draw first when it just arrived.
        const timer = setTimeout(() => scrollToAnchor(person.anchor, person.offset), 60);

        return () => clearTimeout(timer);
    }, [person?.anchor, person?.offset, person?.page === path, person?.window]);

    useEffect(
        () =>
            router.on('navigate', () => {
                if (!followVisit && following.get() !== null && person && person.page !== location.pathname) {
                    setFollowing(null);
                }
            }),
        [person?.page],
    );

    return { privateBudget: !!person && person.budget_id !== 0 && !canSee };
}
