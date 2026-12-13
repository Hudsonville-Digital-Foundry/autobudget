import type { LiveChannel, LiveEventHandler, LiveTransport } from '@inertiajs/core';
import { useEffect, useSyncExternalStore } from 'react';

/** A change someone in the household made, as the stream sends it. */
export type Change = { channel: string; event: string; by: number | null; by_name: string; note: string };

/**
 * Someone else in the household with the app open: the page they're on, and where on it, so
 * following along shows the same budget, the same open window and the same part of the page.
 */
export type Person = {
    user_id: number;
    name: string;
    page: string;
    budget_id: number;
    /** What they have open over the page, such as set-aside:12, or empty. */
    window: string;
    /** The section at the top of their screen, and how far down it they are (0 to 1). */
    anchor: string;
    offset: number;
    /** Who they follow, or 0. */
    following: number;
};

/** A moment someone sends the others, such as a high five. */
export type Signal = { kind: 'high_five'; from: Person };

type Listener<T> = (value: T) => void;

/**
 * Autobudget's live updates: one server-sent event stream per tab (GET /live) carries every change
 * the page follows, who else in the household has the app open, and high fives, so no WebSocket
 * server is needed. Props that follow a change with LiveOn on the server subscribe here, as an
 * Inertia live transport.
 *
 * The server ends each stream after a few minutes and the page opens a fresh one from the last
 * change it saw, so nothing is missed. A hidden tab closes its stream, so the others see who is
 * really looking, and Inertia reloads every live prop once the tab is shown again.
 */
function createLive() {
    const subscribers = new Map<string, Set<{ event: string; handler: LiveEventHandler }>>();
    const statusListeners = new Set<(connected: boolean) => void>();
    const changeListeners = new Set<Listener<Change>>();
    const signalListeners = new Set<Listener<Signal>>();
    const presenceListeners = new Set<() => void>();
    const openListeners = new Set<() => void>();
    let people: Person[] = [];
    let stream: EventSource | null = null;
    let streaming = '';
    let lastId = '';
    let pending: ReturnType<typeof setTimeout> | undefined;

    const tab = tabId();
    const report = (connected: boolean) => statusListeners.forEach((listener) => listener(connected));
    const setPeople = (next: Person[]) => {
        people = next;
        presenceListeners.forEach((listener) => listener());
    };

    const close = () => {
        stream?.close();
        stream = null;
        streaming = '';
    };

    const open = () => {
        const channels = [...subscribers.keys()].sort();
        const page = typeof location === 'undefined' ? '/' : location.pathname;
        const wanted = `${channels.join(' ')}|${page}`;
        if (wanted === streaming && stream) return;
        close();
        if (channels.length === 0 || document.hidden || typeof EventSource === 'undefined') {
            setPeople([]);
            return;
        }

        const query = new URLSearchParams();
        channels.forEach((channel) => query.append('channel', channel));
        if (lastId) query.set('after', lastId);
        query.set('tab', tab);
        query.set('page', page);

        const source = new EventSource(`/live?${query}`);
        stream = source;
        streaming = wanted;
        source.addEventListener('open', () => {
            report(true);
            openListeners.forEach((listener) => listener());
        });
        source.addEventListener('error', () => {
            report(false);
            // The browser retries a dropped stream by itself, but gives up on a refused one.
            if (source.readyState === EventSource.CLOSED && stream === source) {
                close();
                setPeople([]);
                pending = setTimeout(open, 30000);
            }
        });
        source.addEventListener('live', (message) => {
            const event = message as MessageEvent<string>;
            lastId = event.lastEventId || lastId;
            const change = JSON.parse(event.data) as Change;
            subscribers.get(change.channel)?.forEach((subscriber) => {
                if (subscriber.event === change.event) subscriber.handler({});
            });
            changeListeners.forEach((listener) => listener(change));
        });
        source.addEventListener('presence', (message) => {
            setPeople(JSON.parse((message as MessageEvent<string>).data) as Person[]);
        });
        source.addEventListener('signal', (message) => {
            const signal = JSON.parse((message as MessageEvent<string>).data) as Signal;
            signalListeners.forEach((listener) => listener(signal));
        });
        source.addEventListener('update', (message) => {
            if ((message as MessageEvent<string>).data !== '</stream>') return;
            close();
            pending = setTimeout(open, 250);
        });
    };

    // Subscriptions change together when a page swaps, so they reopen the stream once.
    const reopen = () => {
        clearTimeout(pending);
        pending = setTimeout(open, 50);
    };

    if (typeof document !== 'undefined') {
        document.addEventListener('visibilitychange', () => {
            if (document.hidden) {
                clearTimeout(pending);
                close();
                setPeople([]);
                report(false);
            } else {
                open();
            }
        });
        // The others see which page this tab is on, so a visit opens a stream for the new page.
        document.addEventListener('inertia:navigate', reopen);
    }

    const transport: LiveTransport = {
        subscribe(channel: LiveChannel, event: string, handler: LiveEventHandler) {
            const name = channel.type === 'public' ? channel.name : `${channel.type}-${channel.name}`;
            const subscriber = { event, handler };
            const set = subscribers.get(name) ?? new Set();
            set.add(subscriber);
            subscribers.set(name, set);
            reopen();

            return () => {
                set.delete(subscriber);
                if (set.size === 0) subscribers.delete(name);
                reopen();
            };
        },
        onStatusChange(callback) {
            statusListeners.add(callback);

            return () => {
                statusListeners.delete(callback);
            };
        },
    };

    return {
        transport,
        tab,
        /** Runs each time the stream opens, such as on a new page, when the server has forgotten this tab's spot. */
        onOpen(listener: () => void) {
            openListeners.add(listener);
            return () => {
                openListeners.delete(listener);
            };
        },
        presence: {
            subscribe: (listener: () => void) => {
                presenceListeners.add(listener);
                return () => {
                    presenceListeners.delete(listener);
                };
            },
            get: () => people,
        },
        onChange(listener: Listener<Change>) {
            changeListeners.add(listener);
            return () => {
                changeListeners.delete(listener);
            };
        },
        onSignal(listener: Listener<Signal>) {
            signalListeners.add(listener);
            return () => {
                signalListeners.delete(listener);
            };
        },
    };
}

/** Each tab keeps its own ID across reloads, so reloading doesn't look like leaving. */
function tabId(): string {
    if (typeof sessionStorage === 'undefined') return '';
    let id = sessionStorage.getItem('autobudget.tab');
    if (!id) {
        id = Array.from(crypto.getRandomValues(new Uint8Array(12)), (byte) => byte.toString(16).padStart(2, '0')).join(
            '',
        );
        sessionStorage.setItem('autobudget.tab', id);
    }

    return id;
}

export const live = createLive();

/** The others in the household with the app open right now. */
export function usePresence(): Person[] {
    return useSyncExternalStore(live.presence.subscribe, live.presence.get, () => []);
}

/** Keeps the tab's stream open, so presence and high fives work on any signed-in page. */
export function useHousehold(householdId: number | undefined, userId: number | undefined) {
    useEffect(() => {
        if (!householdId || !userId) return;
        const unsubscribe = [
            live.transport.subscribe(
                { type: 'private', name: `households.${householdId}` },
                'HouseholdChanged',
                () => {},
            ),
            live.transport.subscribe({ type: 'private', name: `users.${userId}` }, 'HouseholdChanged', () => {}),
        ];

        return () => unsubscribe.forEach((stop) => stop());
    }, [householdId, userId]);
}
