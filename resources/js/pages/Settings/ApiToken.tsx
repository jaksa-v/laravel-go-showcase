import { Link, usePage } from '@inertiajs/react';

import { buttonClass, Card, dangerButtonClass } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';

export default function ApiToken({ hasToken }: { hasToken: boolean }) {
    const token = usePage().flash.token;
    const origin = typeof window === 'undefined' ? 'http://localhost:8000' : window.location.origin;

    return (
        <AppLayout title="API token">
            <Card className="flex max-w-2xl flex-col gap-4 text-sm">
                <p className="text-zinc-600 dark:text-zinc-400">
                    A personal token lets scripts call the JSON API in <code>routes/api.go</code>. Only a SHA-256 hash
                    is stored, so the token is shown once, right after you create it.
                </p>

                {typeof token === 'string' && (
                    <div className="flex flex-col gap-2 rounded-lg bg-emerald-50 p-4 dark:bg-emerald-950">
                        <p className="font-medium text-emerald-900 dark:text-emerald-200">
                            Your new token. Copy it now:
                        </p>
                        <code className="rounded bg-white px-2 py-1 break-all dark:bg-zinc-900">{token}</code>
                        <pre className="overflow-x-auto rounded bg-zinc-900 p-3 text-xs text-zinc-100">
                            {`curl -H "Authorization: Bearer ${token}" \\\n     -H "Accept: application/json" \\\n     ${origin}/api/projects`}
                        </pre>
                    </div>
                )}

                <p>
                    Status: <span className="font-medium">{hasToken ? 'a token is active' : 'no token issued'}</span>
                </p>

                <div className="flex gap-2">
                    <Link href="/settings/api-token" method="post" as="button" className={buttonClass}>
                        {hasToken ? 'Regenerate token' : 'Create token'}
                    </Link>
                    {hasToken && (
                        <Link href="/settings/api-token" method="delete" as="button" className={dangerButtonClass}>
                            Revoke
                        </Link>
                    )}
                </div>
            </Card>
        </AppLayout>
    );
}
