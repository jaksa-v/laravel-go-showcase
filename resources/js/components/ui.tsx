import type { ComponentProps, ReactNode } from 'react';

export const buttonClass =
    'inline-flex items-center justify-center gap-2 rounded-md bg-zinc-900 px-3.5 py-2 text-sm font-medium text-white shadow-sm transition hover:bg-zinc-700 disabled:opacity-50 dark:bg-zinc-100 dark:text-zinc-900 dark:hover:bg-white';

export const secondaryButtonClass =
    'inline-flex items-center justify-center gap-2 rounded-md border border-zinc-300 bg-white px-3.5 py-2 text-sm font-medium text-zinc-700 shadow-sm transition hover:bg-zinc-50 disabled:opacity-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-200 dark:hover:bg-zinc-800';

export const dangerButtonClass =
    'inline-flex items-center justify-center gap-2 rounded-md bg-red-600 px-3.5 py-2 text-sm font-medium text-white shadow-sm transition hover:bg-red-500 disabled:opacity-50';

const inputClass =
    'block w-full rounded-md border border-zinc-300 bg-white px-3 py-2 text-sm shadow-sm outline-none focus:border-zinc-500 focus:ring-2 focus:ring-zinc-200 dark:border-zinc-700 dark:bg-zinc-900 dark:focus:ring-zinc-700';

export function Field({
    label,
    error,
    hint,
    children,
}: {
    label: string;
    error?: string;
    hint?: string;
    children: ReactNode;
}) {
    return (
        <label className="flex flex-col gap-1.5 text-sm">
            <span className="font-medium text-zinc-800 dark:text-zinc-200">{label}</span>
            {children}
            {hint && !error && <span className="text-xs text-zinc-500">{hint}</span>}
            {error && <span className="text-xs text-red-600 dark:text-red-400">{error}</span>}
        </label>
    );
}

export function Input(props: ComponentProps<'input'>) {
    return <input {...props} className={inputClass} />;
}

export function Textarea(props: ComponentProps<'textarea'>) {
    return <textarea rows={4} {...props} className={inputClass} />;
}

export function Select(props: ComponentProps<'select'>) {
    return <select {...props} className={inputClass} />;
}

export function Card({
    children,
    className = '',
    padding = 'p-5',
}: {
    children: ReactNode;
    className?: string;
    padding?: string;
}) {
    return (
        <div
            className={`rounded-xl border border-zinc-200 bg-white shadow-sm dark:border-zinc-800 dark:bg-zinc-900 ${padding} ${className}`}
        >
            {children}
        </div>
    );
}

const priorityClasses = {
    high: 'bg-red-50 text-red-700 ring-red-200 dark:bg-red-950 dark:text-red-300 dark:ring-red-900',
    medium: 'bg-amber-50 text-amber-700 ring-amber-200 dark:bg-amber-950 dark:text-amber-300 dark:ring-amber-900',
    low: 'bg-zinc-50 text-zinc-600 ring-zinc-200 dark:bg-zinc-800 dark:text-zinc-300 dark:ring-zinc-700',
};

export function PriorityBadge({ priority }: { priority: keyof typeof priorityClasses }) {
    return (
        <span className={`rounded-full px-2 py-0.5 text-xs font-medium ring-1 ring-inset ${priorityClasses[priority]}`}>
            {priority}
        </span>
    );
}

export function count(n: number, noun: string): string {
    return `${n} ${noun}${n === 1 ? '' : 's'}`;
}

export function today(): string {
    const now = new Date();
    const pad = (n: number) => String(n).padStart(2, '0');

    return `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`;
}

export function formatDate(value: string): string {
    return new Date(`${value.slice(0, 10)}T00:00:00`).toLocaleDateString(undefined, {
        month: 'short',
        day: 'numeric',
        year: 'numeric',
    });
}
