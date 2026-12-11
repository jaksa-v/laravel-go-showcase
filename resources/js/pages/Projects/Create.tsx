import AppLayout from '../../layouts/AppLayout';
import ProjectForm from '../../components/ProjectForm';

export default function Create() {
    return (
        <AppLayout title="New project">
            <ProjectForm />
        </AppLayout>
    );
}
