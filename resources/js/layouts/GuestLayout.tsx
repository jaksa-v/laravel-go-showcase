import { Head, Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

export default function GuestLayout({
    title,
    footer,
    children,
}: {
    title: string;
    footer: ReactNode;
    children: ReactNode;
}) {
    return (
        <div className="flex min-h-screen flex-col items-center justify-center gap-6 bg-zinc-50 px-4 py-12 text-zinc-900 dark:bg-zinc-950 dark:text-zinc-100">
            <Head title={title} />

            <Link href="/" className="grid size-10 place-items-center rounded-lg bg-[#F53003] text-lg text-white">
                ✓
            </Link>

            <div className="w-full max-w-sm rounded-xl border border-zinc-200 bg-white p-6 shadow-sm dark:border-zinc-800 dark:bg-zinc-900">
                <h1 className="mb-5 text-xl font-semibold">{title}</h1>
                {children}
            </div>

            <p className="text-sm text-zinc-500">{footer}</p>
        </div>
    );
}
