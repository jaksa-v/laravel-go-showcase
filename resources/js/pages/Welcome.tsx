import { Head, Link, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { buttonClass, Card, count, PriorityBadge, secondaryButtonClass } from '../components/ui';
import type { Priority } from '../types';

const repository = 'https://github.com/jaksa-v/laravel-go-showcase';

const sampleTasks: { title: string; priority: Priority; due: string; tag: string; done: boolean }[] = [
    { title: 'Measure the raised beds', priority: 'medium', due: 'Due Monday', tag: 'planning', done: true },
    { title: 'Order soil and compost', priority: 'high', due: 'Due tomorrow', tag: 'shopping', done: false },
    { title: 'Fix the leaking tap', priority: 'medium', due: 'Due Saturday', tag: 'repairs', done: false },
    { title: 'Choose seeds for spring', priority: 'low', due: 'Due next week', tag: 'planning', done: false },
];

const topics = [
    {
        title: 'Requests',
        text: 'Resource routes, typed forms, validation and policies.',
        path: 'handlers/projects/projects.go',
    },
    {
        title: 'Data',
        text: 'Models, relationships, scopes, factories and migrations.',
        path: 'models/project.go',
    },
    {
        title: 'Background work',
        text: 'Queued jobs, events, emails and scheduled commands.',
        path: 'jobs/project_report.go',
    },
    {
        title: 'Tests',
        text: 'Feature tests with fakes for mail, queues and events.',
        path: 'tests/feature/projects_test.go',
    },
];

export default function Welcome({ laravelVersion }: { laravelVersion: string }) {
    const { auth, name } = usePage().props;

    return (
        <div className="flex min-h-screen flex-col bg-zinc-50 text-zinc-900 dark:bg-zinc-950 dark:text-zinc-100">
            <Head title={name} />

            <header className="mx-auto flex w-full max-w-5xl items-center justify-between gap-4 px-4 py-4">
                <Link href="/" className="flex items-center gap-2 font-semibold">
                    <span className="grid size-7 place-items-center rounded-md bg-[#F53003] text-sm text-white">✓</span>
                    {name}
                </Link>

                {!auth && (
                    <Link href="/login" className="py-1.5 text-sm font-medium hover:underline">
                        Log in
                    </Link>
                )}
            </header>

            <main className="mx-auto flex w-full max-w-5xl flex-1 flex-col gap-16 px-4 pt-10 pb-16 md:gap-24 md:pt-20">
                <section className="grid items-center gap-10 md:grid-cols-2 md:gap-14">
                    <div className="flex flex-col gap-5">
                        <h1 className="text-4xl font-semibold tracking-tight text-balance md:text-5xl">
                            Keep every project moving
                        </h1>
                        <p className="max-w-md text-lg text-zinc-600 dark:text-zinc-400">
                            Plan projects, tick off tasks and see what&apos;s overdue. {name} is also a working example
                            of Laravel for Go, made to be read and changed.
                        </p>

                        <div className="flex flex-wrap gap-2">
                            {auth ? (
                                <Link href="/dashboard" className={buttonClass}>
                                    Go to your dashboard
                                </Link>
                            ) : (
                                <Link href="/register" className={buttonClass}>
                                    Create an account
                                </Link>
                            )}
                            <a href={`${repository}/blob/main/LEARNING.md`} className={secondaryButtonClass}>
                                Read the learning guide
                            </a>
                        </div>
                    </div>

                    <SampleProject />
                </section>

                <section className="flex flex-col gap-6">
                    <h2 className="text-2xl font-semibold tracking-tight">See how it&apos;s built</h2>
                    <ul className="grid gap-x-8 gap-y-6 border-t border-zinc-200 pt-6 sm:grid-cols-2 lg:grid-cols-4 dark:border-zinc-800">
                        {topics.map((topic) => (
                            <li key={topic.path} className="flex flex-col gap-1.5 text-sm">
                                <h3 className="text-base font-medium">{topic.title}</h3>
                                <p className="text-zinc-600 dark:text-zinc-400">{topic.text}</p>
                                <a
                                    href={`${repository}/blob/main/${topic.path}`}
                                    className="mt-auto pt-1 font-mono text-xs break-words text-zinc-600 underline underline-offset-4 hover:text-zinc-900 dark:text-zinc-400 dark:hover:text-zinc-100"
                                >
                                    {topic.path}
                                </a>
                            </li>
                        ))}
                    </ul>
                </section>
            </main>

            <footer className="border-t border-zinc-200 dark:border-zinc-800">
                <div className="mx-auto flex max-w-5xl flex-wrap justify-between gap-x-6 gap-y-2 px-4 py-5 text-sm text-zinc-600 dark:text-zinc-400">
                    <p>Built with Laravel for Go v{laravelVersion}</p>
                    <div className="flex gap-5">
                        <a href={repository} className="hover:underline">
                            Source code
                        </a>
                        <a href="https://laravel.com/go/docs" className="hover:underline">
                            Laravel for Go docs
                        </a>
                    </div>
                </div>
            </footer>
        </div>
    );
}

function SampleProject() {
    const [tasks, setTasks] = useState(sampleTasks);
    const open = tasks.filter((task) => !task.done).length;

    function toggle(title: string) {
        setTasks(tasks.map((task) => (task.title === title ? { ...task, done: !task.done } : task)));
    }

    return (
        <Card>
            <div className="flex items-baseline justify-between gap-4">
                <h2 className="text-lg font-semibold">Garden makeover</h2>
                <p className="text-sm text-zinc-500 dark:text-zinc-400" aria-live="polite">
                    {open === 0 ? 'All done' : `${open} open of ${count(tasks.length, 'task')}`}
                </p>
            </div>

            <div className="my-4 h-1.5 overflow-hidden rounded-full bg-zinc-100 dark:bg-zinc-800">
                <div
                    className="h-full rounded-full bg-emerald-600 transition-[width] motion-reduce:transition-none"
                    style={{ width: `${((tasks.length - open) / tasks.length) * 100}%` }}
                />
            </div>

            <ul className="divide-y divide-zinc-100 dark:divide-zinc-800">
                {tasks.map((task) => (
                    <li key={task.title}>
                        <label className="flex cursor-pointer items-start gap-3 py-3">
                            <input
                                type="checkbox"
                                checked={task.done}
                                onChange={() => toggle(task.title)}
                                className="mt-0.5 size-5 shrink-0 accent-emerald-600"
                            />
                            <span className="flex min-w-0 flex-col gap-1">
                                <span
                                    className={`text-sm ${task.done ? 'text-zinc-500 line-through dark:text-zinc-400' : ''}`}
                                >
                                    {task.title}
                                </span>
                                <span className="flex flex-wrap items-center gap-2 text-xs text-zinc-500 dark:text-zinc-400">
                                    <PriorityBadge priority={task.priority} />
                                    {task.due}
                                    <span className="rounded bg-zinc-100 px-1.5 py-0.5 dark:bg-zinc-800">
                                        #{task.tag}
                                    </span>
                                </span>
                            </span>
                        </label>
                    </li>
                ))}
            </ul>

            <p className="border-t border-zinc-100 pt-4 text-xs text-zinc-500 dark:border-zinc-800 dark:text-zinc-400">
                A sample project. Tick a task to try it.
            </p>
        </Card>
    );
}
