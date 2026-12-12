import { Form, Link } from '@inertiajs/react';

import Pagination from '../../components/Pagination';
import { buttonClass, Card, count, Input, secondaryButtonClass } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { Paginator, Project } from '../../types';

interface Props {
    projects: Paginator<Project>;
    filters: { search: string; archived: boolean };
}

export default function Index({ projects, filters }: Props) {
    return (
        <AppLayout
            title={filters.archived ? 'Archived projects' : 'Projects'}
            actions={
                <>
                    <Link
                        href={filters.archived ? '/projects' : '/projects?archived=true'}
                        className={secondaryButtonClass}
                    >
                        {filters.archived ? 'Active projects' : 'Archived'}
                    </Link>
                    <Link href="/projects/create" className={buttonClass}>
                        New project
                    </Link>
                </>
            }
        >
            <Form action="/projects" method="get" options={{ preserveState: true }} className="flex gap-2">
                {filters.archived && <input type="hidden" name="archived" value="true" />}
                <Input type="search" name="search" defaultValue={filters.search} placeholder="Search projects…" />
                <button type="submit" className={secondaryButtonClass}>
                    Search
                </button>
            </Form>

            {projects.data.length === 0 ? (
                <Card className="text-sm text-zinc-500">No projects match.</Card>
            ) : (
                <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                    {projects.data.map((project) => (
                        <Link key={project.id} href={`/projects/${project.id}`}>
                            <Card className="flex h-full flex-col gap-2 transition hover:border-zinc-400">
                                <p className="font-medium">{project.name}</p>
                                {project.description && (
                                    <p className="line-clamp-2 text-sm text-zinc-500">{project.description}</p>
                                )}
                                <p className="mt-auto text-xs text-zinc-400">
                                    {project.open_tasks_count} open · {project.tasks_count} total
                                </p>
                            </Card>
                        </Link>
                    ))}
                </div>
            )}

            <p className="text-center text-sm text-zinc-500">
                {count(projects.total, 'project')}
                {projects.from && ` · showing ${projects.from}–${projects.to}`}
            </p>
            <Pagination links={projects.links} />
        </AppLayout>
    );
}
