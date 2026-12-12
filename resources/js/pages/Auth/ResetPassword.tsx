import { Form, Link } from '@inertiajs/react';

import { Button, Card, CardContent, Field, inputClass } from '@/components/ui';
import GuestLayout from '@/layouts/GuestLayout';

export default function ResetPassword({ token, email, valid }: { token: string; email: string; valid: boolean }) {
    return (
        <GuestLayout title="Set a new password" heading="Set a new password">
            <Card>
                <CardContent>
                    {valid ? (
                        <Form action="/reset-password" method="post" className="space-y-4">
                            {({ errors, processing }) => (
                                <>
                                    <input type="hidden" name="token" value={token} />
                                    <Field label="Email" error={errors.email}>
                                        <input
                                            type="email"
                                            name="email"
                                            value={email}
                                            readOnly
                                            autoComplete="username"
                                            className={inputClass}
                                        />
                                    </Field>
                                    <Field label="New password" error={errors.password}>
                                        <input
                                            type="password"
                                            name="password"
                                            autoComplete="new-password"
                                            autoFocus
                                            className={inputClass}
                                        />
                                    </Field>
                                    <Field label="Confirm new password" error={errors.password_confirmation}>
                                        <input
                                            type="password"
                                            name="password_confirmation"
                                            autoComplete="new-password"
                                            className={inputClass}
                                        />
                                    </Field>
                                    <Button type="submit" disabled={processing} className="w-full">
                                        Set password
                                    </Button>
                                </>
                            )}
                        </Form>
                    ) : (
                        <p className="text-sm text-muted-foreground">
                            This link has expired or was already used.{' '}
                            <Link href="/forgot-password" className="text-primary hover:underline">
                                Get a new one
                            </Link>
                            .
                        </p>
                    )}
                </CardContent>
            </Card>
        </GuestLayout>
    );
}
