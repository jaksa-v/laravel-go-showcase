export interface AuthUser {
    id: number;
    name: string;
    email: string;
}

export type Priority = 'low' | 'medium' | 'high';

export interface Tag {
    id: number;
    name: string;
}

export interface Project {
    id: number;
    user_id: number;
    name: string;
    description: string | null;
    archived_at: string | null;
    created_at: string;
    updated_at: string;
    tasks_count?: number;
    open_tasks_count?: number;
}

export interface Task {
    id: number;
    project_id: number;
    title: string;
    notes: string | null;
    priority: Priority;
    due_on: string | null;
    completed_at: string | null;
    created_at: string;
    updated_at: string;
    project?: Project;
    tags?: Tag[];
}

export interface PaginationLink {
    url: string | null;
    label: string;
    page: number | null;
    active: boolean;
}

export interface Paginator<T> {
    data: T[];
    current_page: number;
    last_page: number;
    total: number;
    from: number | null;
    to: number | null;
    links: PaginationLink[];
}

declare module '@inertiajs/core' {
    export interface InertiaConfig {
        sharedPageProps: {
            name: string;
            status?: string | null;
            auth?: { user: AuthUser };
        };
        flashDataType: {
            toast?: string;
            token?: string;
        };
    }
}
