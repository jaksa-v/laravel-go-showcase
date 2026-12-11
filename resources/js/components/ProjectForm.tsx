import { Form, Link } from '@inertiajs/react';

import { buttonClass, Card, Field, Input, secondaryButtonClass, Textarea } from './ui';
import type { Project } from '../types';

export default function ProjectForm({ project }: { project?: Project }) {
    return (
        <Card className="max-w-xl">
            <Form
                action={project ? `/projects/${project.id}` : '/projects'}
                method={project ? 'put' : 'post'}
                className="flex flex-col gap-4"
            >
                {({ errors, processing }) => (
                    <>
                        <Field label="Name" error={errors.name}>
                            <Input name="name" defaultValue={project?.name} autoFocus required />
                        </Field>

                        <Field label="Description" error={errors.description} hint="Optional.">
                            <Textarea name="description" defaultValue={project?.description ?? ''} />
                        </Field>

                        <div className="flex gap-2">
                            <button type="submit" className={buttonClass} disabled={processing}>
                                {project ? 'Save changes' : 'Create project'}
                            </button>
                            <Link
                                href={project ? `/projects/${project.id}` : '/projects'}
                                className={secondaryButtonClass}
                            >
                                Cancel
                            </Link>
                        </div>
                    </>
                )}
            </Form>
        </Card>
    );
}
