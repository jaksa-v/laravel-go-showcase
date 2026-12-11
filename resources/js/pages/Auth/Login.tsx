import { Form, Link } from '@inertiajs/react';

import { buttonClass, Field, Input } from '../../components/ui';
import GuestLayout from '../../layouts/GuestLayout';

export default function Login() {
    return (
        <GuestLayout
            title="Log in"
            footer={
                <>
                    No account yet?{' '}
                    <Link href="/register" className="font-medium text-zinc-900 underline dark:text-zinc-100">
                        Register
                    </Link>
                </>
            }
        >
            <Form action="/login" method="post" resetOnError={['password']} className="flex flex-col gap-4">
                {({ errors, processing }) => (
                    <>
                        <Field label="Email" error={errors.email} hint="Seeded user: test@example.com / password">
                            <Input type="email" name="email" autoComplete="email" autoFocus required />
                        </Field>

                        <Field label="Password" error={errors.password}>
                            <Input type="password" name="password" autoComplete="current-password" required />
                        </Field>

                        <label className="flex items-center gap-2 text-sm">
                            <input type="checkbox" name="remember" value="true" /> Remember me
                        </label>

                        <button type="submit" className={buttonClass} disabled={processing}>
                            Log in
                        </button>
                    </>
                )}
            </Form>
        </GuestLayout>
    );
}
