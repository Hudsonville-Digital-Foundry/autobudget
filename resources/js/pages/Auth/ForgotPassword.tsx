import { Form, Link } from '@inertiajs/react';

import { Button, Card, CardContent, Field, inputClass } from '@/components/ui';
import GuestLayout from '@/layouts/GuestLayout';

export default function ForgotPassword({ can_email }: { can_email: boolean }) {
    return (
        <GuestLayout title="Forgot your password?" heading="Forgot your password?">
            <Card>
                <CardContent>
                    {can_email ? (
                        <Form action="/forgot-password" method="post" className="space-y-4">
                            {({ errors, processing }) => (
                                <>
                                    <p className="text-sm text-muted-foreground">
                                        Enter the email you sign in with and we'll send you a link to set a new
                                        password.
                                    </p>
                                    <Field label="Email" error={errors.email}>
                                        <input
                                            type="email"
                                            name="email"
                                            autoComplete="username"
                                            autoFocus
                                            className={inputClass}
                                        />
                                    </Field>
                                    <Button type="submit" disabled={processing} className="w-full">
                                        Email me a link
                                    </Button>
                                </>
                            )}
                        </Form>
                    ) : (
                        <p className="text-sm text-muted-foreground">
                            This Autobudget can't send email yet. Ask someone in your household to set a new password
                            for you in Settings, or whoever runs this Autobudget to set up email.
                        </p>
                    )}
                </CardContent>
            </Card>
            <p className="mt-6 text-center text-sm text-muted-foreground">
                <Link href="/login" className="text-primary hover:underline">
                    Back to sign in
                </Link>
            </p>
        </GuestLayout>
    );
}
