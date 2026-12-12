import { Deferred, Link } from '@inertiajs/react';

import { buttonClass, Card, count, formatDate, PriorityBadge } from '../components/ui';
import AppLayout from '../layouts/AppLayout';
import type { Project, Task } from '../types';

interface Props {
    stats: {
        open_tasks: number;
        overdue_tasks: number;
        high_priority: number;
        completed_this_week: number;
    };
    projects: Project[];
    overdue?: Task[];
}

export default function Dashboard({ stats, projects, overdue }: Props) {
    const tiles = [
        { label: 'Open tasks', value: stats.open_tasks },
        { label: 'Overdue', value: stats.overdue_tasks, alert: stats.overdue_tasks > 0 },
        { label: 'High priority', value: stats.high_priority },
        { label: 'Done this week', value: stats.completed_this_week },
    ];

    return (
        <AppLayout
            title="Dashboard"
            actions={
                <Link href="/projects/create" className={buttonClass}>
                    New project
                </Link>
            }
        >
            <div className="grid grid-cols-2 gap-4 md:grid-cols-4">
                {tiles.map((tile) => (
                    <Card key={tile.label}>
                        <p className="text-sm text-zinc-500">{tile.label}</p>
                        <p
                            className={`mt-1 text-3xl font-semibold ${tile.alert ? 'text-red-600 dark:text-red-400' : ''}`}
                        >
                            {tile.value}
                        </p>
                    </Card>
                ))}
            </div>

            <section className="flex flex-col gap-3">
                <h2 className="text-lg font-semibold">Overdue</h2>
                <Deferred data="overdue" fallback={<Card className="animate-pulse text-zinc-400">Loading…</Card>}>
                    <OverdueList tasks={overdue ?? []} />
                </Deferred>
            </section>

            <section className="flex flex-col gap-3">
                <div className="flex items-center justify-between">
                    <h2 className="text-lg font-semibold">Recent projects</h2>
                    <Link href="/projects" className="text-sm text-zinc-500 hover:underline">
                        All projects →
                    </Link>
                </div>

                {projects.length === 0 ? (
                    <Card className="text-sm text-zinc-500">No projects yet. Create one to get started.</Card>
                ) : (
                    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                        {projects.map((project) => (
                            <Link key={project.id} href={`/projects/${project.id}`}>
                                <Card className="h-full transition hover:border-zinc-400">
                                    <p className="font-medium">{project.name}</p>
                                    <p className="mt-1 text-sm text-zinc-500">
                                        {project.open_tasks_count} open of {count(project.tasks_count ?? 0, 'task')}
                                    </p>
                                </Card>
                            </Link>
                        ))}
                    </div>
                )}
            </section>
        </AppLayout>
    );
}

function OverdueList({ tasks }: { tasks: Task[] }) {
    if (tasks.length === 0) {
        return <Card className="text-sm text-zinc-500">Nothing is overdue. 🎉</Card>;
    }

    return (
        <Card padding="px-5 py-1.5" className="divide-y divide-zinc-100 dark:divide-zinc-800">
            {tasks.map((task) => (
                <Link
                    key={task.id}
                    href={`/projects/${task.project_id}`}
                    className="flex items-center gap-3 py-2.5 text-sm"
                >
                    <PriorityBadge priority={task.priority} />
                    <span className="flex min-w-0 flex-1 flex-col sm:flex-row sm:gap-2">
                        {task.title}
                        <span className="text-zinc-400">{task.project?.name}</span>
                    </span>
                    {task.due_on && (
                        <span className="whitespace-nowrap text-red-600 dark:text-red-400">
                            {formatDate(task.due_on)}
                        </span>
                    )}
                </Link>
            ))}
        </Card>
    );
}
