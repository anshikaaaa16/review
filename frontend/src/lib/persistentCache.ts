// Scoped, TTL-bounded sessionStorage persistence for allowlisted catalog GET endpoints:
//   - Survives full browser refresh (F5) within the same tab, auto-wipes when tab closes.
//   - Keyed by a non-reversible FNV-1a hash of the Bearer token (raw tokens are never persisted).
//   - Strictly allowlists `/hotels?...` (3m TTL) and `/taxonomies` (15m TTL) so booking-critical
//     live quotes (`/hotels/:id`), availability calendars, bookings, and `/auth/me` stay fresh.
export const PERSIST_PREFIX = 'tf_api_cache:';
const MAX_PERSISTED_ENTRIES = 15;
const HOTELS_LIST_TTL_MS = 3 * 60 * 1000;
const TAXONOMIES_TTL_MS = 15 * 60 * 1000;

interface PersistedEntry<T = unknown> {
    scope: string;
    storedAt: number;
    expiresAt: number;
    data: T;
}

export function hashAuthScope(token: string | null): string {
    if (!token) return 'anon';
    let h = 0x811c9dc5;
    for (let i = 0; i < token.length; i++) {
        h ^= token.charCodeAt(i);
        h = Math.imul(h, 0x01000193) >>> 0;
    }
    return `u_${h.toString(16)}`;
}

export function canonicalizeApiPath(path: string): string {
    const qIdx = path.indexOf('?');
    if (qIdx === -1) return path;
    const pathname = path.slice(0, qIdx);
    const params = new URLSearchParams(path.slice(qIdx + 1));
    const sorted = new URLSearchParams();
    Array.from(params.entries())
        .sort(([a], [b]) => a.localeCompare(b))
        .forEach(([k, v]) => sorted.append(k, v));
    const qs = sorted.toString();
    return qs ? `${pathname}?${qs}` : pathname;
}

export function getPersistTtlMs(canonicalPath: string): number | null {
    const pathname = canonicalPath.split('?')[0];
    if (pathname === '/hotels') return HOTELS_LIST_TTL_MS;
    if (pathname === '/taxonomies' || pathname === '/branding') return TAXONOMIES_TTL_MS;
    return null;
}

function storageKey(scope: string, canonicalPath: string): string {
    return `${PERSIST_PREFIX}${scope}:${canonicalPath}`;
}

export function readPersistedApiCache<T>(scope: string, canonicalPath: string): T | null {
    if (typeof window === 'undefined') return null;
    try {
        const key = storageKey(scope, canonicalPath);
        const raw = window.sessionStorage.getItem(key);
        if (!raw) return null;
        const entry = JSON.parse(raw) as PersistedEntry<T>;
        if (!entry || entry.scope !== scope || typeof entry.expiresAt !== 'number' || Date.now() >= entry.expiresAt) {
            window.sessionStorage.removeItem(key);
            return null;
        }
        return entry.data;
    } catch {
        return null;
    }
}

export function writePersistedApiCache<T>(scope: string, canonicalPath: string, data: T, ttlMs: number) {
    if (typeof window === 'undefined') return;
    try {
        const now = Date.now();
        const key = storageKey(scope, canonicalPath);
        const entry: PersistedEntry<T> = { scope, storedAt: now, expiresAt: now + ttlMs, data };
        window.sessionStorage.setItem(key, JSON.stringify(entry));

        const entries: { key: string; storedAt: number }[] = [];
        for (let i = 0; i < window.sessionStorage.length; i++) {
            const k = window.sessionStorage.key(i);
            if (!k || !k.startsWith(PERSIST_PREFIX) || k.startsWith(`${PERSIST_PREFIX}filters:`)) continue;
            try {
                const parsed = JSON.parse(window.sessionStorage.getItem(k) || '') as PersistedEntry;
                if (!parsed || Date.now() >= parsed.expiresAt) {
                    window.sessionStorage.removeItem(k);
                } else {
                    entries.push({ key: k, storedAt: parsed.storedAt || 0 });
                }
            } catch {
                window.sessionStorage.removeItem(k);
            }
        }
        if (entries.length > MAX_PERSISTED_ENTRIES) {
            entries.sort((a, b) => a.storedAt - b.storedAt);
            const excess = entries.length - MAX_PERSISTED_ENTRIES;
            for (let i = 0; i < excess; i++) {
                window.sessionStorage.removeItem(entries[i].key);
            }
        }
    } catch {
        // Ignore QuotaExceededError or restricted storage environments gracefully.
    }
}

export function clearPersistedApiCache() {
    if (typeof window === 'undefined') return;
    try {
        const keys: string[] = [];
        for (let i = 0; i < window.sessionStorage.length; i++) {
            const k = window.sessionStorage.key(i);
            if (k && k.startsWith(PERSIST_PREFIX)) keys.push(k);
        }
        keys.forEach((k) => window.sessionStorage.removeItem(k));
    } catch {
        // Ignore storage errors.
    }
}
