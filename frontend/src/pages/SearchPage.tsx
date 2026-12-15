import { useEffect, useState, type FormEvent } from 'react';
import { api, ApiError, getAuthScope, hasCachedHotelSearch } from '../lib/api';
import { PortalLayout } from '../components/PortalLayout';
import { HotelCard } from '../components/HotelCard';
import { SearchHeroBar } from '../components/SearchHeroBar';
import { SearchFiltersSidebar } from '../components/SearchFiltersSidebar';
import type { HotelSearchItem, SearchMeta, TaxonomiesResponse } from '../types/api';

const isoOffset = (days: number) => {
    const d = new Date();
    d.setDate(d.getDate() + days);
    return d.toISOString().slice(0, 10);
};

interface SavedSearchFilters {
    q: string;
    city: string;
    checkIn: string;
    checkOut: string;
    rooms: number;
    guests: number;
    starRating: string;
    hotelTypeId: string;
    amenityId: string;
    availableOnly: boolean;
    sort: string;
    viewMode: 'grid' | 'list';
}

function filtersStorageKey(): string {
    return `tf_api_cache:filters:${getAuthScope()}:search`;
}

function loadSavedFilters(): Partial<SavedSearchFilters> {
    if (typeof window === 'undefined') return {};
    try {
        const raw = window.sessionStorage.getItem(filtersStorageKey());
        if (!raw) return {};
        return JSON.parse(raw) as Partial<SavedSearchFilters>;
    } catch {
        return {};
    }
}

export function SearchPage() {
    const initial = loadSavedFilters();
    const [q, setQ] = useState(() => initial.q ?? '');
    const [city, setCity] = useState(() => initial.city ?? '');
    const [checkIn, setCheckIn] = useState(() => initial.checkIn || isoOffset(1));
    const [checkOut, setCheckOut] = useState(() => initial.checkOut || isoOffset(3));
    const [rooms, setRooms] = useState(() => initial.rooms ?? 1);
    const [guests, setGuests] = useState(() => initial.guests ?? 2);
    const [starRating, setStarRating] = useState(() => initial.starRating ?? '');
    const [hotelTypeId, setHotelTypeId] = useState(() => initial.hotelTypeId ?? '');
    const [amenityId, setAmenityId] = useState(() => initial.amenityId ?? '');
    const [availableOnly, setAvailableOnly] = useState(() => initial.availableOnly ?? false);
    const [sort, setSort] = useState(() => initial.sort ?? 'featured');
    const [viewMode, setViewMode] = useState<'grid' | 'list'>(() => initial.viewMode ?? 'list');

    const [taxonomies, setTaxonomies] = useState<TaxonomiesResponse | null>(null);
    const [hotels, setHotels] = useState<HotelSearchItem[]>([]);
    const [searchMeta, setSearchMeta] = useState<SearchMeta>({ check_in: checkIn, check_out: checkOut, nights: 2, rooms, guests });
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState<string | null>(null);

    useEffect(() => {
        if (typeof window === 'undefined') return;
        try {
            const payload: SavedSearchFilters = {
                q, city, checkIn, checkOut, rooms, guests,
                starRating, hotelTypeId, amenityId, availableOnly, sort, viewMode,
            };
            window.sessionStorage.setItem(filtersStorageKey(), JSON.stringify(payload));
        } catch {
            // Ignore storage errors.
        }
    }, [q, city, checkIn, checkOut, rooms, guests, starRating, hotelTypeId, amenityId, availableOnly, sort, viewMode]);

    async function runSearch(forceRefresh = false) {
        const params = {
            q, city, check_in: checkIn, check_out: checkOut, rooms, guests,
            star_rating: starRating, hotel_type_id: hotelTypeId, amenity_id: amenityId,
            available_only: availableOnly, sort,
        };
        const hitCache = !forceRefresh && hasCachedHotelSearch(params);
        if (!hitCache) setLoading(true);
        setError(null);
        try {
            const res = await api.searchHotels(params, { forceRefresh });
            setHotels(res.hotels);
            setSearchMeta(res.search);
        } catch (err) {
            setError(err instanceof ApiError ? err.message : 'Failed to load hotels.');
        } finally {
            setLoading(false);
        }
    }

    useEffect(() => { api.taxonomies().then(setTaxonomies).catch(() => null); }, []);
    useEffect(() => { void runSearch(false); }, [city, starRating, hotelTypeId, amenityId, availableOnly, sort]);

    const handleSubmit = (e: FormEvent) => { e.preventDefault(); void runSearch(false); };

    return (
        <PortalLayout>
            <SearchHeroBar
                q={q} checkIn={checkIn} checkOut={checkOut} rooms={rooms} guests={guests}
                onQ={setQ} onCheckIn={setCheckIn} onCheckOut={setCheckOut} onRooms={setRooms} onGuests={setGuests} onSubmit={handleSubmit}
            />
            <div className="mt-6 grid gap-6 lg:grid-cols-4">
                <SearchFiltersSidebar
                    taxonomies={taxonomies} city={city} starRating={starRating} hotelTypeId={hotelTypeId}
                    amenityId={amenityId} availableOnly={availableOnly}
                    onCity={setCity} onStarRating={setStarRating} onHotelTypeId={setHotelTypeId}
                    onAmenityId={setAmenityId} onAvailableOnly={setAvailableOnly}
                    onReset={() => { setQ(''); setCity(''); setStarRating(''); setHotelTypeId(''); setAmenityId(''); setAvailableOnly(false); }}
                />
                <div className="lg:col-span-3">
                    <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
                        <p className="text-sm font-bold">
                            {loading ? 'Searching live allotment...' : `${hotels.length} hotel${hotels.length === 1 ? '' : 's'} · ${searchMeta.check_in} → ${searchMeta.check_out} (${searchMeta.nights}N)`}
                        </p>
                        <div className="flex items-center gap-2">
                            <select value={sort} onChange={(e) => setSort(e.target.value)} className="tf-input rounded-xl border border-slate-300 bg-white px-3 py-1.5 text-xs font-bold">
                                <option value="featured">Featured &amp; Available</option>
                                <option value="price_asc">Price: Low to High</option>
                                <option value="price_desc">Price: High to Low</option>
                                <option value="rating_desc">Star Rating</option>
                            </select>
                            <div className="inline-flex rounded-xl border border-slate-300 bg-white p-0.5">
                                <button type="button" onClick={() => setViewMode('list')} className={`cursor-pointer rounded-lg px-2.5 py-1 text-xs font-bold ${viewMode === 'list' ? 'bg-[#1d70d8] text-white' : 'text-slate-500'}`}>☰</button>
                                <button type="button" onClick={() => setViewMode('grid')} className={`cursor-pointer rounded-lg px-2.5 py-1 text-xs font-bold ${viewMode === 'grid' ? 'bg-[#1d70d8] text-white' : 'text-slate-500'}`}>⊞</button>
                            </div>
                        </div>
                    </div>
                    {error && <div className="mb-4 rounded-xl bg-rose-50 px-4 py-3 text-sm text-rose-700">{error}</div>}
                    <div className={viewMode === 'grid' ? 'grid gap-5 md:grid-cols-2' : 'space-y-4'}>
                        {hotels.map((h) => <HotelCard key={h.id} hotel={h} search={searchMeta} viewMode={viewMode} />)}
                    </div>
                    {!loading && hotels.length === 0 && (
                        <div className="tf-surface rounded-2xl border p-12 text-center"><p className="text-lg font-extrabold">No matching hotels found</p></div>
                    )}
                </div>
            </div>
        </PortalLayout>
    );
}
