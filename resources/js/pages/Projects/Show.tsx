import { Form, Link } from '@inertiajs/react';

import {
    buttonClass,
    Card,
    dangerButtonClass,
    Field,
    formatDate,
    Input,
    PriorityBadge,
    secondaryButtonClass,
    Select,
    today,
} from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { Priority, Project, Task } from '../../types';

interface Props {
    project: Project;
    openTasks: Task[];
    completedTasks: Task[];
    priorities: Priority[];
    can: { delete: boolean };
}

export default function Show({ project, openTasks, completedTasks, priorities, can }: Props) {
    const archived = project.archived_at !== null;

    return (
        <AppLayout
            title={project.name}
            actions={
                <>
                    <Link href={`/projects/${project.id}/edit`} className={secondaryButtonClass}>
                        Edit
                    </Link>
                    <Link
                        href={`/projects/${project.id}/report`}
                        method="post"
                        as="button"
                        className={secondaryButtonClass}
                    >
                        Email me a report
                    </Link>
                    <Link
                        href={`/projects/${project.id}/archive`}
                        method={archived ? 'delete' : 'post'}
                        as="button"
                        className={secondaryButtonClass}
                    >
                        {archived ? 'Restore' : 'Archive'}
                    </Link>
                    {can.delete && (
                        <Link
                            href={`/projects/${project.id}`}
                            method="delete"
                            as="button"
                            className={dangerButtonClass}
                            onBefore={() => confirm('Delete this project and all of its tasks?')}
                        >
                            Delete
                        </Link>
                    )}
                </>
            }
        >
            {project.description && <p className="text-zinc-600 dark:text-zinc-400">{project.description}</p>}
            {archived && (
                <p className="rounded-md bg-amber-50 px-3 py-2 text-sm text-amber-800 dark:bg-amber-950 dark:text-amber-200">
                    This project is archived. Restore it to keep working, or delete it for good.
                </p>
            )}

            {!archived && (
                <Card>
                    <Form
                        action={`/projects/${project.id}/tasks`}
                        method="post"
                        resetOnSuccess
                        options={{ preserveScroll: true }}
                        className="grid gap-3 md:grid-cols-[1fr_8rem_10rem]"
                    >
                        {({ errors, processing }) => (
                            <>
                                <Field label="New task" error={errors.title}>
                                    <Input name="title" placeholder="What needs doing?" required />
                                </Field>
                                <Field label="Priority" error={errors.priority}>
                                    <Select name="priority" defaultValue="medium">
                                        {priorities.map((priority) => (
                                            <option key={priority} value={priority}>
                                                {priority}
                                            </option>
                                        ))}
                                    </Select>
                                </Field>
                                <Field label="Due" error={errors.due_on}>
                                    <Input type="date" name="due_on" />
                                </Field>
                                <div className="md:col-span-2">
                                    <Field label="Tags" error={errors.tags} hint="Comma separated, up to 5.">
                                        <Input name="tags" placeholder="design, launch" />
                                    </Field>
                                </div>
                                <button
                                    type="submit"
                                    className={`${buttonClass} self-start md:mt-6.5 md:h-9.5`}
                                    disabled={processing}
                                >
                                    Add task
                                </button>
                            </>
                        )}
                    </Form>
                </Card>
            )}

            <TaskList title={`Open (${openTasks.length})`} tasks={openTasks} empty="No open tasks." />
            <TaskList title="Recently completed" tasks={completedTasks} empty="Nothing completed yet." />
        </AppLayout>
    );
}

function TaskList({ title, tasks, empty }: { title: string; tasks: Task[]; empty: string }) {
    return (
        <section className="flex flex-col gap-3">
            <h2 className="text-lg font-semibold">{title}</h2>
            {tasks.length === 0 ? (
                <Card className="text-sm text-zinc-500">{empty}</Card>
            ) : (
                <Card padding="px-5 py-1.5" className="divide-y divide-zinc-100 dark:divide-zinc-800">
                    {tasks.map((task) => (
                        <TaskRow key={task.id} task={task} />
                    ))}
                </Card>
            )}
        </section>
    );
}

function TaskRow({ task }: { task: Task }) {
    const done = task.completed_at !== null;
    const overdue = !done && task.due_on !== null && task.due_on < today();

    return (
        <div className="flex items-start gap-3 py-3">
            <Link
                href={`/tasks/${task.id}/completion`}
                method={done ? 'delete' : 'post'}
                as="button"
                preserveScroll
                aria-label={done ? 'Reopen task' : 'Complete task'}
                className={`mt-0.5 grid size-5 shrink-0 place-items-center rounded border text-xs ${
                    done ? 'border-emerald-600 bg-emerald-600 text-white' : 'border-zinc-300 hover:border-zinc-500'
                }`}
            >
                {done && '✓'}
            </Link>

            <div className="flex min-w-0 flex-1 flex-col gap-1">
                <p className={`text-sm ${done ? 'text-zinc-400 line-through' : ''}`}>{task.title}</p>
                {task.notes && <p className="text-xs whitespace-pre-line text-zinc-500">{task.notes}</p>}
                <div className="flex flex-wrap items-center gap-2 text-xs text-zinc-500">
                    <PriorityBadge priority={task.priority} />
                    {task.due_on && (
                        <span className={overdue ? 'font-medium text-red-600 dark:text-red-400' : ''}>
                            {overdue ? 'Overdue · ' : 'Due '}
                            {formatDate(task.due_on)}
                        </span>
                    )}
                    {task.tags?.map((tag) => (
                        <span key={tag.id} className="rounded bg-zinc-100 px-1.5 py-0.5 dark:bg-zinc-800">
                            #{tag.name}
                        </span>
                    ))}
                </div>
            </div>

            <div className="flex gap-3 text-xs">
                <Link href={`/tasks/${task.id}/edit`} className="text-zinc-500 hover:underline">
                    Edit
                </Link>
                <Link
                    href={`/tasks/${task.id}`}
                    method="delete"
                    as="button"
                    preserveScroll
                    className="text-red-600 hover:underline dark:text-red-400"
                >
                    Delete
                </Link>
            </div>
        </div>
    );
}
