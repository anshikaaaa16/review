import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

void createInertiaApp({
    serverHead: true,
    progress: {
        delay: 120,
        color: '#1d70d8',
        includeCSS: true,
        showSpinner: false,
    },
});
