import { Form, Link, usePage } from '@inertiajs/react';

import { Button, buttonVariants, Card, CardContent, Field, inputClass } from '@/components/ui';
import GuestLayout from '@/layouts/GuestLayout';
import type { SharedProps } from '@/types';

export default function Login({
    can_sign_up,
    can_reset,
    sso,
}: {
    can_sign_up: boolean;
    can_reset: boolean;
    sso: string | null;
}) {
    const { status } = usePage<SharedProps>().props;

    return (
        <GuestLayout title="Sign in" heading="Sign in">
            {status && (
                <p role="status" className="mb-4 rounded-md bg-warning/10 px-3 py-2 text-sm text-warning">
                    {status}
                </p>
            )}
            <Card>
                <CardContent>
                    {sso && (
                        <>
                            {/* A full page visit, since it leaves for the provider. */}
                            <a href="/login/sso" className={buttonVariants({ className: 'w-full' })}>
                                Sign in with {sso}
                            </a>
                            <p className="my-4 text-center text-xs text-muted-foreground">or use your password</p>
                        </>
                    )}
                    <Form action="/login" method="post" className="space-y-4">
                        {({ errors, processing }) => (
                            <>
                                <Field label="Email" error={errors.email}>
                                    <input
                                        type="email"
                                        name="email"
                                        autoComplete="username"
                                        autoFocus
                                        className={inputClass}
                                    />
                                </Field>
                                <Field label="Password" error={errors.password}>
                                    <input
                                        type="password"
                                        name="password"
                                        autoComplete="current-password"
                                        className={inputClass}
                                    />
                                </Field>
                                <div className="flex flex-wrap items-center justify-between gap-2 text-sm">
                                    <label className="flex items-center gap-2 text-muted-foreground">
                                        <input type="checkbox" name="remember" value="true" /> Keep me signed in
                                    </label>
                                    {can_reset && (
                                        <Link href="/forgot-password" className="text-primary hover:underline">
                                            Forgot your password?
                                        </Link>
                                    )}
                                </div>
                                <Button type="submit" disabled={processing} className="w-full">
                                    Sign in
                                </Button>
                            </>
                        )}
                    </Form>
                </CardContent>
            </Card>
            {can_sign_up && (
                <p className="mt-6 text-center text-sm text-muted-foreground">
                    New here?{' '}
                    <Link href="/start" className="text-primary hover:underline">
                        Set up a budget
                    </Link>
                </p>
            )}
        </GuestLayout>
    );
}
