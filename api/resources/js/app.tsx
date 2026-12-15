import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

import { installInertiaPageCache } from './lib/pageCache';
import { initAppStore } from './store/appStore';

initAppStore();
installInertiaPageCache();

void createInertiaApp({
    serverHead: true,
    progress: {
        delay: 120,
        color: '#1d70d8',
        includeCSS: true,
        showSpinner: false,
    },
});
