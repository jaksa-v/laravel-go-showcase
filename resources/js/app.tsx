import '../css/app.css';
import { createInertiaApp, router } from '@inertiajs/react';

// A prefetched page may show data this visit just changed, so drop them all.
router.on('finish', (event) => {
    if (event.detail.visit.method !== 'get') {
        router.flushAll();
    }
});

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#F53003',
    },
});
