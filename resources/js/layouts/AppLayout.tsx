import { Head, Link, usePage } from '@inertiajs/react';
import { useEffect, useState, type ReactNode } from 'react';

const nav = [
    { href: '/dashboard', label: 'Dashboard' },
    { href: '/projects', label: 'Projects' },
    { href: '/settings/api-token', label: 'API token' },
];

export default function AppLayout({
    title,
    actions,
    children,
}: {
    title: string;
    actions?: ReactNode;
    children: ReactNode;
}) {
    const page = usePage();
    const { auth, name } = page.props;
    const toast = page.flash.toast;

    return (
        <div className="min-h-screen bg-zinc-50 text-zinc-900 dark:bg-zinc-950 dark:text-zinc-100">
            <Head title={title} />

            <header className="border-b border-zinc-200 bg-white dark:border-zinc-800 dark:bg-zinc-900">
                <div className="mx-auto flex max-w-5xl flex-wrap items-center gap-x-6 gap-y-2 px-4 py-3">
                    <Link href="/dashboard" className="flex items-center gap-2 font-semibold">
                        <span className="grid size-7 place-items-center rounded-md bg-[#F53003] text-sm text-white">
                            ✓
                        </span>
                        {name}
                    </Link>

                    <nav className="flex gap-1 text-sm">
                        {nav.map((item) => (
                            <Link
                                key={item.href}
                                href={item.href}
                                prefetch
                                className={`rounded-md px-3 py-1.5 ${
                                    page.url.startsWith(item.href)
                                        ? 'bg-zinc-100 font-medium dark:bg-zinc-800'
                                        : 'text-zinc-600 hover:text-zinc-900 dark:text-zinc-400 dark:hover:text-zinc-100'
                                }`}
                            >
                                {item.label}
                            </Link>
                        ))}
                    </nav>

                    <div className="ml-auto flex items-center gap-3 text-sm">
                        <span className="text-zinc-500">{auth?.user.name}</span>
                        <Link
                            href="/logout"
                            method="post"
                            as="button"
                            className="rounded-md px-3 py-1.5 text-zinc-600 hover:bg-zinc-100 dark:text-zinc-400 dark:hover:bg-zinc-800"
                        >
                            Log out
                        </Link>
                    </div>
                </div>
            </header>

            <main className="mx-auto flex max-w-5xl flex-col gap-6 px-4 py-8">
                <div className="flex flex-wrap items-center justify-between gap-3">
                    <h1 className="text-2xl font-semibold tracking-tight">{title}</h1>
                    {actions && <div className="flex flex-wrap gap-2">{actions}</div>}
                </div>

                {children}
            </main>

            {typeof toast === 'string' && <Toast key={page.url + toast} message={toast} />}
        </div>
    );
}

function Toast({ message }: { message: string }) {
    const [visible, setVisible] = useState(true);

    useEffect(() => {
        const timer = setTimeout(() => setVisible(false), 3500);

        return () => clearTimeout(timer);
    }, []);

    if (!visible) return null;

    return (
        <div
            role="status"
            className="fixed right-4 bottom-4 rounded-lg bg-zinc-900 px-4 py-3 text-sm text-white shadow-lg dark:bg-zinc-100 dark:text-zinc-900"
        >
            {message}
        </div>
    );
}
