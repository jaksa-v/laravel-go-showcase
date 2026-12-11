import { Form, Link } from '@inertiajs/react';

import { buttonClass, Card, Field, Input, secondaryButtonClass, Select, Textarea } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { Priority, Task } from '../../types';

interface Props {
    task: Task;
    tags: string;
    priorities: Priority[];
}

export default function Edit({ task, tags, priorities }: Props) {
    return (
        <AppLayout title="Edit task">
            <Card className="max-w-xl">
                <Form action={`/tasks/${task.id}`} method="put" className="flex flex-col gap-4">
                    {({ errors, processing }) => (
                        <>
                            <Field label="Title" error={errors.title}>
                                <Input name="title" defaultValue={task.title} required />
                            </Field>

                            <Field label="Notes" error={errors.notes}>
                                <Textarea name="notes" defaultValue={task.notes ?? ''} />
                            </Field>

                            <div className="grid grid-cols-2 gap-4">
                                <Field label="Priority" error={errors.priority}>
                                    <Select name="priority" defaultValue={task.priority}>
                                        {priorities.map((priority) => (
                                            <option key={priority} value={priority}>
                                                {priority}
                                            </option>
                                        ))}
                                    </Select>
                                </Field>

                                <Field label="Due" error={errors.due_on}>
                                    <Input type="date" name="due_on" defaultValue={task.due_on ?? ''} />
                                </Field>
                            </div>

                            <Field label="Tags" error={errors.tags} hint="Comma separated, up to 5.">
                                <Input name="tags" defaultValue={tags} />
                            </Field>

                            <div className="flex gap-2">
                                <button type="submit" className={buttonClass} disabled={processing}>
                                    Save task
                                </button>
                                <Link href={`/projects/${task.project_id}`} className={secondaryButtonClass}>
                                    Cancel
                                </Link>
                            </div>
                        </>
                    )}
                </Form>
            </Card>
        </AppLayout>
    );
}
