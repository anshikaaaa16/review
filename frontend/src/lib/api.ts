import type {
    AgentBooking,
    AgentBookingStats,
    AgentProfile,
    AvailabilityCalendarResponse,
    HotelDetailResponse,
    HotelSearchItem,
    SearchMeta,
    TaxonomiesResponse,
    User,
} from '../types/api';
import {
    canonicalizeApiPath,
    clearPersistedApiCache,
    getPersistTtlMs,
    hashAuthScope,
    readPersistedApiCache,
    writePersistedApiCache,
} from './persistentCache';

const API_BASE = (import.meta.env.VITE_API_BASE_URL as string | undefined) || '/api/v1';
const MEDIA_BASE = (import.meta.env.VITE_MEDIA_BASE_URL as string | undefined) || '';
const TOKEN_KEY = 'tf_b2b_agent_token';

export class ApiError extends Error {
    status: number;
    errors: Record<string, string[] | string>;

    constructor(status: number, message: string, errors: Record<string, string[] | string> = {}) {
        super(message);
        this.status = status;
        this.errors = errors;
    }
}

export function getToken(): string | null {
    return localStorage.getItem(TOKEN_KEY);
}

export function setToken(token: string | null) {
    if (token) localStorage.setItem(TOKEN_KEY, token);
    else localStorage.removeItem(TOKEN_KEY);
    invalidateApiCache();
}

export function resolveMediaUrl(url: string | null | undefined): string | null {
    if (!url) return null;
    if (url.startsWith('http://') || url.startsWith('https://')) return url;
    return `${MEDIA_BASE}${url}`;
}

let activeRequests = 0;
const loadingListeners = new Set<(busy: boolean) => void>();

export function subscribeApiLoading(listener: (busy: boolean) => void): () => void {
    loadingListeners.add(listener);
    listener(activeRequests > 0);
    return () => {
        loadingListeners.delete(listener);
    };
}

function notifyLoading() {
    const busy = activeRequests > 0;
    loadingListeners.forEach((fn) => fn(busy));
}

// Visit-once GET cache + concurrent in-flight deduplication + scoped sessionStorage persistence:
//   - Identical concurrent GETs share one network call (prevents StrictMode double-fetches).
//   - Completed GETs are cached in RAM (`responseCache`); allowlisted catalog GETs (`/hotels?...`,
//     `/taxonomies`) also persist in scoped `sessionStorage` across full browser refreshes.
//   - Any write mutation, token change, logout, 401, or `invalidateApiCache()` purges both RAM
//     and `sessionStorage` immediately.
const inflightGets = new Map<string, Promise<unknown>>();
const responseCache = new Map<string, unknown>();

export function getAuthScope(): string {
    return hashAuthScope(getToken());
}

export function invalidateApiCache() {
    responseCache.clear();
    clearPersistedApiCache();
}

export function buildHotelSearchPath(params: Record<string, string | number | boolean | undefined>): string {
    const qs = new URLSearchParams();
    Object.entries(params)
        .sort(([a], [b]) => a.localeCompare(b))
        .forEach(([k, v]) => {
            if (v !== undefined && v !== '' && v !== false) qs.set(k, String(v));
        });
    const str = qs.toString();
    return str ? `/hotels?${str}` : '/hotels';
}

export function hasCachedHotelSearch(params: Record<string, string | number | boolean | undefined>): boolean {
    const canonical = canonicalizeApiPath(buildHotelSearchPath(params));
    const scope = getAuthScope();
    if (responseCache.has(`${scope}:${canonical}`)) return true;
    return readPersistedApiCache(scope, canonical) !== null;
}

async function request<T>(
    path: string,
    init: RequestInit = {},
    options: { forceRefresh?: boolean } = {},
): Promise<T> {
    const method = (init.method || 'GET').toUpperCase();
    const token = getToken();
    const scope = hashAuthScope(token);
    const canonical = canonicalizeApiPath(path);
    const persistTtl = method === 'GET' ? getPersistTtlMs(canonical) : null;
    const cacheKey = method === 'GET' && !init.signal ? `${scope}:${canonical}` : null;

    if (method !== 'GET') {
        invalidateApiCache();
    }

    if (cacheKey && !options.forceRefresh) {
        if (responseCache.has(cacheKey)) {
            return responseCache.get(cacheKey) as T;
        }
        if (persistTtl !== null) {
            const persisted = readPersistedApiCache<T>(scope, canonical);
            if (persisted !== null) {
                responseCache.set(cacheKey, persisted);
                return persisted;
            }
        }
        const existing = inflightGets.get(cacheKey);
        if (existing) {
            return existing as Promise<T>;
        }
    }

    const run = (async (): Promise<T> => {
        activeRequests++;
        notifyLoading();
        try {
            const headers: Record<string, string> = {
                Accept: 'application/json',
                ...(init.body ? { 'Content-Type': 'application/json' } : {}),
                ...(token ? { Authorization: `Bearer ${token}` } : {}),
                ...(init.headers as Record<string, string> | undefined),
            };

            const res = await fetch(`${API_BASE}${path}`, { ...init, headers });
            const data = await res.json().catch(() => ({}));

            if (!res.ok) {
                if (res.status === 401 && path !== '/auth/login') {
                    setToken(null);
                    window.dispatchEvent(new Event('tf:unauthorized'));
                }
                const firstFieldErr =
                    data?.errors && typeof data.errors === 'object'
                        ? Object.values(data.errors).flat()[0]
                        : null;
                const msg =
                    (typeof firstFieldErr === 'string' && firstFieldErr) ||
                    data?.message ||
                    `Request failed (${res.status})`;
                throw new ApiError(res.status, msg, data?.errors || {});
            }
            if (cacheKey) {
                responseCache.set(cacheKey, data);
                if (persistTtl !== null) {
                    writePersistedApiCache(scope, canonical, data, persistTtl);
                }
            }
            return data as T;
        } finally {
            activeRequests = Math.max(0, activeRequests - 1);
            notifyLoading();
            if (cacheKey) {
                inflightGets.delete(cacheKey);
            }
        }
    })();

    if (cacheKey) {
        inflightGets.set(cacheKey, run);
    }
    return run;
}

export const api = {
    branding() {
        return request<{
            branding: {
                brand_name: string;
                tagline: string;
                logo_url: string | null;
                primary_color: string;
                accent_color: string;
            };
        }>('/branding');
    },
    login(email: string, password: string) {
        return request<{ token: string; role: string; user: User; agency: AgentProfile | null }>('/auth/login', {
            method: 'POST',
            body: JSON.stringify({ email, password, device_name: 'TripFactory B2B Agent Web Portal' }),
        });
    },
    logout() {
        return request<{ message: string }>('/auth/logout', { method: 'POST' });
    },
    me() {
        return request<{ user: User; role: string; agency: AgentProfile | null; stats: AgentBookingStats }>('/auth/me');
    },
    updateProfile(payload: { name: string; agency_name: string; contact_phone?: string; city?: string; country?: string }) {
        return request<{ message: string; user: User; agency: AgentProfile | null }>('/auth/profile', {
            method: 'PUT',
            body: JSON.stringify(payload),
        });
    },
    updatePassword(payload: { current_password: string; password: string; password_confirmation: string }) {
        return request<{ message: string }>('/auth/password', {
            method: 'PUT',
            body: JSON.stringify(payload),
        });
    },
    taxonomies() {
        return request<TaxonomiesResponse>('/taxonomies');
    },
    searchHotels(
        params: Record<string, string | number | boolean | undefined>,
        options: { forceRefresh?: boolean } = {},
    ) {
        return request<{ search: SearchMeta; hotels: HotelSearchItem[]; total: number }>(
            buildHotelSearchPath(params),
            {},
            options,
        );
    },
    hotelDetail(id: number | string, params: Record<string, string | number | undefined>) {
        const qs = new URLSearchParams();
        Object.entries(params).forEach(([k, v]) => {
            if (v !== undefined && v !== '') qs.set(k, String(v));
        });
        return request<HotelDetailResponse>(`/hotels/${id}?${qs.toString()}`);
    },
    availabilityCalendar(hotelId: number | string, params: { room_type_id?: number; month?: string } = {}) {
        const qs = new URLSearchParams();
        if (params.room_type_id) qs.set('room_type_id', String(params.room_type_id));
        if (params.month) qs.set('month', params.month);
        return request<AvailabilityCalendarResponse>(`/hotels/${hotelId}/availability-calendar?${qs.toString()}`);
    },
    listBookings(params: { status?: string; q?: string } = {}) {
        const qs = new URLSearchParams();
        if (params.status && params.status !== 'all') qs.set('status', params.status);
        if (params.q) qs.set('q', params.q);
        return request<{ bookings: AgentBooking[]; total: number }>(`/bookings?${qs.toString()}`);
    },
    getBooking(id: number | string) {
        return request<{ booking: AgentBooking }>(`/bookings/${id}`);
    },
    createBooking(payload: {
        hotel_id: number;
        room_type_id: number;
        check_in: string;
        check_out: string;
        rooms_count: number;
        guests_count: number;
        guest_name: string;
        guest_email: string;
        guest_phone: string;
        special_requests?: string;
    }) {
        return request<{ message: string; booking: AgentBooking }>('/bookings', {
            method: 'POST',
            body: JSON.stringify(payload),
        });
    },
    cancelBooking(id: number, reason?: string) {
        return request<{ message: string; booking: AgentBooking }>(`/bookings/${id}/cancel`, {
            method: 'POST',
            body: JSON.stringify({ reason: reason || null }),
        });
    },
};
