import { Form, Link } from '@inertiajs/react';

import { Button, Card, CardContent, Field, inputClass } from '@/components/ui';
import GuestLayout from '@/layouts/GuestLayout';

export default function Login({ can_sign_up }: { can_sign_up: boolean }) {
    return (
        <GuestLayout title="Sign in" heading="Sign in">
            <Card>
                <CardContent>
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
                                <label className="flex items-center gap-2 text-sm text-muted-foreground">
                                    <input type="checkbox" name="remember" value="true" /> Keep me signed in
                                </label>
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
