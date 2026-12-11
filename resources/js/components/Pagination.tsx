import { Link } from '@inertiajs/react';

import type { PaginationLink } from '../types';

function label(link: PaginationLink): string {
    if (link.label.includes('Previous')) return '← Previous';
    if (link.label.includes('Next')) return 'Next →';

    return link.label;
}

export default function Pagination({ links }: { links: PaginationLink[] }) {
    if (links.length <= 3) return null;

    return (
        <nav className="flex flex-wrap items-center justify-center gap-1">
            {links.map((link, i) =>
                link.url ? (
                    <Link
                        key={i}
                        href={link.url}
                        preserveScroll
                        className={`rounded-md px-3 py-1.5 text-sm ${
                            link.active
                                ? 'bg-zinc-900 text-white dark:bg-zinc-100 dark:text-zinc-900'
                                : 'text-zinc-600 hover:bg-zinc-100 dark:text-zinc-300 dark:hover:bg-zinc-800'
                        }`}
                    >
                        {label(link)}
                    </Link>
                ) : (
                    <span key={i} className="px-3 py-1.5 text-sm text-zinc-400">
                        {label(link)}
                    </span>
                ),
            )}
        </nav>
    );
}
