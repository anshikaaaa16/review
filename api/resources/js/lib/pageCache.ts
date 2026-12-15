import { router } from '@inertiajs/react';
import type { Page } from '@inertiajs/core';

import { appActions } from '../store/appStore';

interface CachedPageEntry {
    url: string;
    component: string;
    props: Page['props'];
    version: string | null;
    userId: number;
    storedAt: number;
    expiresAt: number;
}

const STORAGE_PREFIX = 'tf_inertia_cache:';
const MAX_CACHED_PAGES = 25;
const PAGE_CACHE_TTL_MS = 5 * 60 * 1000; // 5 minutes across refreshes within the same tab

const pageCache = new Map<string, CachedPageEntry>();

let installed = false;
let currentUrlKey = '';
let currentComponent = '';
let currentVersion: string | null = null;
let cachedUserId: number | null = null;
let bypassNextGet = false;
let replayingFromCache = false;

function normalizeKey(input: string | URL): string {
    try {
        const u = input instanceof URL ? input : new URL(input, window.location.origin);
        const sorted = new URLSearchParams();
        Array.from(u.searchParams.entries())
            .sort(([a], [b]) => a.localeCompare(b))
            .forEach(([k, v]) => sorted.append(k, v));
        const qs = sorted.toString();
        return qs ? `${u.pathname}?${qs}` : u.pathname;
    } catch {
        return String(input);
    }
}

function extractUserId(page: Page): number | null {
    const auth = (page.props as { auth?: { user?: { id?: number } | null } } | undefined)?.auth;
    return typeof auth?.user?.id === 'number' ? auth.user.id : null;
}

function storageKey(userId: number, urlKey: string): string {
    return `${STORAGE_PREFIX}u_${userId}:${urlKey}`;
}

interface SharedLazyBundle {
    userId: number;
    version: string | null;
    expiresAt: number;
    data: Record<string, unknown>;
}

function lazyBundleKey(userId: number, namespace: string): string {
    return `${STORAGE_PREFIX}u_${userId}:lazy:${namespace}`;
}

export function readSharedLazyProps<T extends Record<string, unknown>>(namespace: string): Partial<T> {
    if (typeof window === 'undefined' || cachedUserId === null) return {};
    try {
        const key = lazyBundleKey(cachedUserId, namespace);
        const raw = window.sessionStorage.getItem(key);
        if (!raw) return {};
        const bundle = JSON.parse(raw) as SharedLazyBundle;
        if (!bundle || bundle.userId !== cachedUserId || bundle.version !== currentVersion || Date.now() >= bundle.expiresAt) {
            window.sessionStorage.removeItem(key);
            return {};
        }
        return (bundle.data as Partial<T>) ?? {};
    } catch {
        return {};
    }
}

export function writeSharedLazyProps(namespace: string, patch: Record<string, unknown>) {
    if (typeof window === 'undefined' || cachedUserId === null) return;
    try {
        const existing = readSharedLazyProps<Record<string, unknown>>(namespace);
        const merged = { ...existing, ...patch };
        const bundle: SharedLazyBundle = {
            userId: cachedUserId,
            version: currentVersion,
            expiresAt: Date.now() + PAGE_CACHE_TTL_MS,
            data: merged,
        };
        window.sessionStorage.setItem(lazyBundleKey(cachedUserId, namespace), JSON.stringify(bundle));
    } catch {
        // Ignore storage errors.
    }
}

function clearSessionPageCache() {
    if (typeof window === 'undefined') return;
    try {
        const keys: string[] = [];
        for (let i = 0; i < window.sessionStorage.length; i++) {
            const k = window.sessionStorage.key(i);
            if (k && k.startsWith(STORAGE_PREFIX)) keys.push(k);
        }
        keys.forEach((k) => window.sessionStorage.removeItem(k));
    } catch {
        // Ignore storage errors.
    }
}

function removeSessionEntry(userId: number | null, urlKey: string) {
    if (typeof window === 'undefined' || userId === null) return;
    try {
        window.sessionStorage.removeItem(storageKey(userId, urlKey));
    } catch {
        // Ignore storage errors.
    }
}

function writeSessionEntry(entry: CachedPageEntry, urlKey: string) {
    if (typeof window === 'undefined') return;
    try {
        window.sessionStorage.setItem(storageKey(entry.userId, urlKey), JSON.stringify(entry));
        // Enforce LRU cap in sessionStorage so quota is never exceeded.
        const stored: { key: string; storedAt: number }[] = [];
        for (let i = 0; i < window.sessionStorage.length; i++) {
            const k = window.sessionStorage.key(i);
            if (!k || !k.startsWith(STORAGE_PREFIX) || k.includes(':lazy:')) continue;
            try {
                const parsed = JSON.parse(window.sessionStorage.getItem(k) || '') as CachedPageEntry;
                if (!parsed || Date.now() >= parsed.expiresAt || parsed.userId !== entry.userId || parsed.version !== currentVersion) {
                    window.sessionStorage.removeItem(k);
                } else {
                    stored.push({ key: k, storedAt: parsed.storedAt || 0 });
                }
            } catch {
                window.sessionStorage.removeItem(k);
            }
        }
        if (stored.length > MAX_CACHED_PAGES) {
            stored.sort((a, b) => a.storedAt - b.storedAt);
            const excess = stored.length - MAX_CACHED_PAGES;
            for (let i = 0; i < excess; i++) {
                window.sessionStorage.removeItem(stored[i].key);
            }
        }
    } catch {
        // Ignore QuotaExceededError or private-browsing storage limits.
    }
}

function hydrateFromSessionStorage(userId: number, version: string | null) {
    if (typeof window === 'undefined') return;
    const prefix = `${STORAGE_PREFIX}u_${userId}:`;
    const now = Date.now();
    try {
        const keys: string[] = [];
        for (let i = 0; i < window.sessionStorage.length; i++) {
            const k = window.sessionStorage.key(i);
            if (k && k.startsWith(STORAGE_PREFIX)) keys.push(k);
        }
        for (const k of keys) {
            // Remove entries belonging to any other user immediately.
            if (!k.startsWith(prefix)) {
                window.sessionStorage.removeItem(k);
                continue;
            }
            if (k.startsWith(`${prefix}lazy:`)) {
                continue;
            }
            const raw = window.sessionStorage.getItem(k);
            if (!raw) continue;
            try {
                const entry = JSON.parse(raw) as CachedPageEntry;
                if (!entry || entry.userId !== userId || entry.version !== version || now >= entry.expiresAt) {
                    window.sessionStorage.removeItem(k);
                    continue;
                }
                const urlKey = k.slice(prefix.length);
                if (!pageCache.has(urlKey)) {
                    pageCache.set(urlKey, entry);
                }
            } catch {
                window.sessionStorage.removeItem(k);
            }
        }
    } catch {
        // Ignore storage errors.
    }
}

function bootstrapFromInitialDomPage() {
    if (typeof document === 'undefined') return;
    const scriptEl = document.querySelector<HTMLScriptElement>('script[data-page="app"]');
    const raw = scriptEl?.textContent || document.getElementById('app')?.getAttribute('data-page');
    if (!raw) return;
    try {
        const initialPage = JSON.parse(raw) as Page;
        storePageSnapshot(initialPage, true);
    } catch {
        // Fallback to first navigate event if data-page is unavailable.
    }
}

function storePageSnapshot(page: Page, fromNetwork: boolean) {
    const uid = extractUserId(page);
    const ver = page.version ?? null;

    if (uid !== cachedUserId || (currentVersion !== null && ver !== currentVersion)) {
        pageCache.clear();
        if (cachedUserId !== null && uid !== cachedUserId) {
            clearSessionPageCache();
        }
        cachedUserId = uid;
        currentVersion = ver;
        if (uid !== null) {
            hydrateFromSessionStorage(uid, ver);
        } else {
            clearSessionPageCache();
            appActions.markCacheInvalidated();
        }
    } else if (currentVersion === null && ver !== null) {
        currentVersion = ver;
    }

    const key = normalizeKey(page.url);
    currentUrlKey = key;
    currentComponent = page.component;

    // Never cache unauthenticated, error, or auth pages.
    if (uid === null || page.component === 'Error' || page.component.startsWith('Auth/')) {
        return;
    }

    const now = Date.now();
    const existing = pageCache.get(key);
    const entry: CachedPageEntry = {
        url: page.url,
        component: page.component,
        props: { ...page.props, errors: {} },
        version: ver,
        userId: uid,
        storedAt: fromNetwork ? now : (existing?.storedAt ?? now),
        expiresAt: fromNetwork ? now + PAGE_CACHE_TTL_MS : (existing?.expiresAt ?? now + PAGE_CACHE_TTL_MS),
    };

    pageCache.delete(key);
    pageCache.set(key, entry);

    if (pageCache.size > MAX_CACHED_PAGES) {
        const oldestKey = pageCache.keys().next().value;
        if (oldestKey !== undefined) pageCache.delete(oldestKey);
    }

    if (fromNetwork) {
        writeSessionEntry(entry, key);
    }

    appActions.syncCacheSnapshot(Array.from(pageCache.keys()), fromNetwork ? key : undefined);
}

export function invalidatePageCache() {
    pageCache.clear();
    clearSessionPageCache();
    appActions.markCacheInvalidated();
}

export function invalidatePageUrl(url: string) {
    const key = normalizeKey(url);
    pageCache.delete(key);
    removeSessionEntry(cachedUserId, key);
    appActions.syncCacheSnapshot(Array.from(pageCache.keys()));
}

export function readXsrfToken(): string {
    if (typeof document === 'undefined') return '';
    const match = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]+)/);
    return match ? decodeURIComponent(match[1]) : '';
}

/**
 * Patches the currently displayed Inertia page's props in-place (RAM + sessionStorage)
 * with 0 follow-up GET requests, while invalidating other cached routes (e.g. Dashboard/Hoteliers)
 * so cross-page counts stay fresh when navigated to later.
 */
export function patchCurrentPageProps(
    updater: (props: Record<string, unknown>) => Record<string, unknown>,
    flashSuccess?: string,
) {
    if (!currentUrlKey) return;
    const current = pageCache.get(currentUrlKey);
    if (!current) return;

    const nextProps = updater(current.props as Record<string, unknown>) as Page['props'];
    const now = Date.now();
    const updated: CachedPageEntry = {
        ...current,
        props: nextProps,
        storedAt: now,
        expiresAt: now + PAGE_CACHE_TTL_MS,
    };

    // Keep the updated current route + shared lazy bundles cached; invalidate other cached pages so counts stay fresh.
    const savedRbacLazy = readSharedLazyProps<Record<string, unknown>>('users_rbac');
    pageCache.clear();
    clearSessionPageCache();
    pageCache.set(currentUrlKey, updated);
    writeSessionEntry(updated, currentUrlKey);
    if (Object.keys(savedRbacLazy).length > 0) {
        writeSharedLazyProps('users_rbac', savedRbacLazy);
    }
    appActions.syncCacheSnapshot([currentUrlKey], currentUrlKey);

    replayingFromCache = true;
    try {
        router.replace({
            url: updated.url,
            component: updated.component,
            props: updated.props,
            flash: flashSuccess ? { success: flashSuccess } : {},
            preserveState: true,
            preserveScroll: true,
        });
    } finally {
        replayingFromCache = false;
    }
}

export function refreshCurrentPage() {
    if (currentUrlKey) {
        pageCache.delete(currentUrlKey);
        removeSessionEntry(cachedUserId, currentUrlKey);
        appActions.syncCacheSnapshot(Array.from(pageCache.keys()));
    }
    bypassNextGet = true;
    router.reload({
        onFinish: () => {
            bypassNextGet = false;
        },
    });
}

/**
 * Installs a client-side, mutation-invalidated, sessionStorage-persisted Inertia page cache:
 *   - First visit fetches from server and stores the snapshot in RAM + user/version-scoped sessionStorage (5m TTL).
 *   - After a full browser refresh (F5), previously visited pages hydrate from sessionStorage so navigating
 *     back to them serves instantly with 0 XHR requests.
 *   - Any non-GET mutation (POST/PUT/PATCH/DELETE), logout, account switch, new app build version,
 *     TTL expiry, or manual Refresh clears the cache so updated data is always fetched fresh.
 */
export function installInertiaPageCache() {
    if (installed || typeof window === 'undefined') return;
    installed = true;

    bootstrapFromInitialDomPage();

    router.on('navigate', (event) => {
        storePageSnapshot(event.detail.page, !replayingFromCache);
    });

    router.on('success', (event) => {
        storePageSnapshot(event.detail.page, true);
    });

    router.on('before', (event) => {
        if (replayingFromCache) return true;

        const visit = event.detail.visit;
        const method = String(visit.method || 'get').toLowerCase();

        // Any write mutation invalidates all cached pages (RAM + sessionStorage) immediately.
        if (method !== 'get') {
            pageCache.clear();
            clearSessionPageCache();
            appActions.markCacheInvalidated();
            return true;
        }

        // Manual refresh always bypasses cache and hits the server.
        if (bypassNextGet) {
            bypassNextGet = false;
            return true;
        }

        const targetKey = normalizeKey(visit.url);
        const isPartial = Boolean((visit.only && visit.only.length > 0) || (visit.except && visit.except.length > 0));

        // On-demand partial reloads on the current URL (e.g. lazy-loading Roles/Permissions/Hotels)
        // must hit the server once so the newly requested optional prop merges into the cached page.
        if (isPartial && targetKey === currentUrlKey) {
            return true;
        }

        let cached = pageCache.get(targetKey);

        // Drop expired or version/user-mismatched entries before serving.
        if (cached && (Date.now() >= cached.expiresAt || cached.userId !== cachedUserId || cached.version !== currentVersion)) {
            pageCache.delete(targetKey);
            removeSessionEntry(cachedUserId, targetKey);
            cached = undefined;
        }

        // If not yet cached (or just invalidated/expired), allow the network visit.
        if (!cached) {
            return true;
        }

        // Already displaying this exact cached snapshot: skip redundant network hit.
        if (targetKey === currentUrlKey) {
            return false;
        }

        // Serve the previously fetched page snapshot instantly without hitting the server.
        replayingFromCache = true;
        try {
            const sameComponent = cached.component === currentComponent;
            currentUrlKey = targetKey;
            currentComponent = cached.component;
            const visitParams = {
                url: cached.url,
                component: cached.component,
                props: cached.props,
                flash: {},
                preserveState: sameComponent,
                preserveScroll: Boolean(visit.preserveScroll),
            };
            if (visit.replace) {
                router.replace(visitParams);
            } else {
                router.push(visitParams);
            }
        } finally {
            replayingFromCache = false;
        }
        return false;
    });
}

