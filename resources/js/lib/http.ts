type Answer<T> = { ok: true; data: T } | { ok: false; errors: Record<string, string> };

/** Posts JSON to the app and returns the JSON answer, with the CSRF token from the XSRF-TOKEN cookie. */
export function postJSON<T>(url: string, body: unknown): Promise<Answer<T>> {
    return sendJSON<T>('POST', url, body);
}

/** Sends JSON to the app with any method and returns the JSON answer. */
export async function sendJSON<T>(method: 'POST' | 'PUT', url: string, body: unknown): Promise<Answer<T>> {
    const token = document.cookie
        .split('; ')
        .find((cookie) => cookie.startsWith('XSRF-TOKEN='))
        ?.slice('XSRF-TOKEN='.length);

    const response = await fetch(url, {
        method,
        headers: {
            'Content-Type': 'application/json',
            Accept: 'application/json',
            ...(token ? { 'X-XSRF-TOKEN': decodeURIComponent(token) } : {}),
        },
        body: JSON.stringify(body),
    });

    if (response.ok) {
        return { ok: true, data: (await response.json()) as T };
    }
    if (response.status === 422) {
        const answer = (await response.json()) as { errors?: Record<string, string | string[]> };
        const errors: Record<string, string> = {};
        for (const [field, messages] of Object.entries(answer.errors ?? {})) {
            errors[field] = Array.isArray(messages) ? messages[0] : messages;
        }

        return { ok: false, errors };
    }

    return { ok: false, errors: { form: 'Something went wrong. Please try again.' } };
}
