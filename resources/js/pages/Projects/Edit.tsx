import AppLayout from '../../layouts/AppLayout';
import type { Project } from '../../types';
import ProjectForm from '../../components/ProjectForm';

export default function Edit({ project }: { project: Project }) {
    return (
        <AppLayout title={`Edit ${project.name}`}>
            <ProjectForm project={project} />
        </AppLayout>
    );
}
