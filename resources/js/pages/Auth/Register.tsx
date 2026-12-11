import { Form, Link } from '@inertiajs/react';

import { buttonClass, Field, Input } from '../../components/ui';
import GuestLayout from '../../layouts/GuestLayout';

export default function Register() {
    return (
        <GuestLayout
            title="Create an account"
            footer={
                <>
                    Already registered?{' '}
                    <Link href="/login" className="font-medium text-zinc-900 underline dark:text-zinc-100">
                        Log in
                    </Link>
                </>
            }
        >
            <Form
                action="/register"
                method="post"
                resetOnError={['password', 'password_confirmation']}
                className="flex flex-col gap-4"
            >
                {({ errors, processing }) => (
                    <>
                        <Field label="Name" error={errors.name}>
                            <Input name="name" autoComplete="name" autoFocus required />
                        </Field>

                        <Field label="Email" error={errors.email}>
                            <Input type="email" name="email" autoComplete="email" required />
                        </Field>

                        <Field label="Password" error={errors.password} hint="At least 8 characters.">
                            <Input type="password" name="password" autoComplete="new-password" required />
                        </Field>

                        <Field label="Confirm password" error={errors.password_confirmation}>
                            <Input type="password" name="password_confirmation" autoComplete="new-password" required />
                        </Field>

                        <button type="submit" className={buttonClass} disabled={processing}>
                            Register
                        </button>
                    </>
                )}
            </Form>
        </GuestLayout>
    );
}
