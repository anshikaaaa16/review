import { router } from '@inertiajs/react';
import { useSyncExternalStore } from 'react';

export type ThemeMode = 'light' | 'dark';
export type UsersConsoleTab = 'users' | 'roles' | 'permissions';

export interface UsersConsoleFilters {
    role: string;
    permission: string;
    query: string;
}

export interface AppState {
    theme: ThemeMode;
    mobileMenuOpen: boolean;
    navLoading: boolean;
    pageSizes: Record<string, number>;
    cachedUrls: string[];
    cacheVersion: number;
    lastFetchedAt: Record<string, number>;
    usersConsole: {
        activeTab: UsersConsoleTab;
        filterPanelOpen: boolean;
        filters: UsersConsoleFilters;
    };
}

export const DEFAULT_PAGE_SIZE = 10;
export const MIN_PAGE_SIZE = 1;
export const MAX_PAGE_SIZE = 100;

const THEME_KEY = 'tf_theme';
const PAGINATION_KEY = 'tf_pagination_prefs';
const LEGACY_USERS_KEY = 'tf_users_per_page';

function clampSize(v: number): number {
    return Number.isFinite(v) ? Math.max(MIN_PAGE_SIZE, Math.min(MAX_PAGE_SIZE, Math.floor(v))) : DEFAULT_PAGE_SIZE;
}

function loadTheme(): ThemeMode {
    return typeof window !== 'undefined' && window.localStorage.getItem(THEME_KEY) === 'dark' ? 'dark' : 'light';
}

function loadPageSizes(): Record<string, number> {
    if (typeof window === 'undefined') return {};
    const out: Record<string, number> = {};
    try {
        const raw = window.localStorage.getItem(PAGINATION_KEY);
        if (raw) {
            const parsed = JSON.parse(raw) as Record<string, unknown>;
            if (parsed && typeof parsed === 'object') {
                for (const [k, v] of Object.entries(parsed)) {
                    const n = Number(v);
                    if (Number.isInteger(n) && n >= MIN_PAGE_SIZE && n <= MAX_PAGE_SIZE) out[k] = n;
                }
            }
        }
        if (out.users === undefined) {
            const legacy = Number(window.localStorage.getItem(LEGACY_USERS_KEY));
            if (Number.isInteger(legacy) && legacy >= MIN_PAGE_SIZE && legacy <= MAX_PAGE_SIZE) out.users = legacy;
        }
    } catch {
        // Fallback to default 10.
    }
    return out;
}

function savePageSizes(sizes: Record<string, number>) {
    if (typeof window === 'undefined') return;
    try {
        window.localStorage.setItem(PAGINATION_KEY, JSON.stringify(sizes));
        if (sizes.users !== undefined) window.localStorage.setItem(LEGACY_USERS_KEY, String(sizes.users));
        else window.localStorage.removeItem(LEGACY_USERS_KEY);
    } catch {
        // Ignore storage errors.
    }
}

function applyTheme(theme: ThemeMode) {
    if (typeof document !== 'undefined') document.documentElement.classList.toggle('dark', theme === 'dark');
    if (typeof window !== 'undefined') {
        try {
            window.localStorage.setItem(THEME_KEY, theme);
        } catch {
            // Ignore storage errors.
        }
    }
}


let state: AppState = {
    theme: loadTheme(),
    mobileMenuOpen: false,
    navLoading: false,
    pageSizes: loadPageSizes(),
    cachedUrls: [],
    cacheVersion: 0,
    lastFetchedAt: {},
    usersConsole: {
        activeTab: 'users',
        filterPanelOpen: false,
        filters: { role: 'all', permission: '', query: '' },
    },
};

const listeners = new Set<() => void>();
let routerBound = false;

function setState(updater: (prev: AppState) => AppState) {
    const next = updater(state);
    if (next === state) return;
    state = next;
    listeners.forEach((fn) => fn());
}

export function subscribeAppStore(listener: () => void): () => void {
    listeners.add(listener);
    return () => listeners.delete(listener);
}

export function getAppState(): AppState {
    return state;
}

export function useAppSelector<T>(selector: (s: AppState) => T): T {
    return useSyncExternalStore(subscribeAppStore, () => selector(state), () => selector(state));
}

export function initAppStore() {
    if (typeof window === 'undefined') return;
    applyTheme(state.theme);
    if (routerBound) return;
    routerBound = true;
    router.on('start', () => setState((p) => (p.navLoading ? p : { ...p, navLoading: true })));
    router.on('finish', () => setState((p) => (!p.navLoading ? p : { ...p, navLoading: false })));
}

export const appActions = {
    toggleTheme() {
        const next: ThemeMode = state.theme === 'dark' ? 'light' : 'dark';
        applyTheme(next);
        setState((p) => ({ ...p, theme: next }));
    },
    setMobileMenuOpen(open: boolean) {
        setState((p) => (p.mobileMenuOpen === open ? p : { ...p, mobileMenuOpen: open }));
    },
    getPageSize(tableKey: string): number {
        return state.pageSizes[tableKey] ?? DEFAULT_PAGE_SIZE;
    },
    setPageSize(tableKey: string, size: number) {
        const clamped = clampSize(size);
        setState((p) => {
            if ((p.pageSizes[tableKey] ?? DEFAULT_PAGE_SIZE) === clamped) return p;
            const nextSizes = { ...p.pageSizes };
            if (clamped === DEFAULT_PAGE_SIZE) delete nextSizes[tableKey];
            else nextSizes[tableKey] = clamped;
            savePageSizes(nextSizes);
            return { ...p, pageSizes: nextSizes };
        });
    },
    resetPageSize(tableKey: string) {
        appActions.setPageSize(tableKey, DEFAULT_PAGE_SIZE);
    },
    syncCacheSnapshot(urls: string[], fetchedKey?: string) {
        setState((p) => ({
            ...p,
            cachedUrls: urls,
            lastFetchedAt: fetchedKey ? { ...p.lastFetchedAt, [fetchedKey]: Date.now() } : p.lastFetchedAt,
        }));
    },
    markCacheInvalidated() {
        setState((p) => ({ ...p, cachedUrls: [], cacheVersion: p.cacheVersion + 1, lastFetchedAt: {} }));
    },
    setUsersActiveTab(activeTab: UsersConsoleTab) {
        setState((p) => (p.usersConsole.activeTab === activeTab ? p : { ...p, usersConsole: { ...p.usersConsole, activeTab } }));
    },
    setUsersFilterPanelOpen(filterPanelOpen: boolean) {
        setState((p) => (p.usersConsole.filterPanelOpen === filterPanelOpen ? p : { ...p, usersConsole: { ...p.usersConsole, filterPanelOpen } }));
    },
    setUsersFilters(filters: UsersConsoleFilters) {
        setState((p) => ({ ...p, usersConsole: { ...p.usersConsole, filters } }));
    },
};

export function useTablePageSize(tableKey: string): [number, (size: number) => void, () => void] {
    const size = useAppSelector((s) => s.pageSizes[tableKey] ?? DEFAULT_PAGE_SIZE);
    return [size, (n) => appActions.setPageSize(tableKey, n), () => appActions.resetPageSize(tableKey)];
}

export function buildUsersNavHref(perPage: number): string {
    return perPage !== DEFAULT_PAGE_SIZE ? `/admin/users?per_page=${perPage}` : '/admin/users';
}
