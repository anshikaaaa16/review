import type { TaxonomiesResponse } from '../types/api';

interface Props {
    taxonomies: TaxonomiesResponse | null;
    city: string;
    starRating: string;
    hotelTypeId: string;
    amenityId: string;
    availableOnly: boolean;
    onCity: (v: string) => void;
    onStarRating: (v: string) => void;
    onHotelTypeId: (v: string) => void;
    onAmenityId: (v: string) => void;
    onAvailableOnly: (v: boolean) => void;
    onReset: () => void;
}

export function SearchFiltersSidebar({
    taxonomies,
    city,
    starRating,
    hotelTypeId,
    amenityId,
    availableOnly,
    onCity,
    onStarRating,
    onHotelTypeId,
    onAmenityId,
    onAvailableOnly,
    onReset,
}: Props) {
    return (
        <aside className="tf-surface h-fit space-y-4 rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
            <div className="flex items-center justify-between">
                <h2 className="text-sm font-extrabold uppercase">Filters</h2>
                <button type="button" onClick={onReset} className="cursor-pointer text-xs font-bold text-[#1d70d8] hover:underline">
                    Reset
                </button>
            </div>

            <div>
                <label className="mb-1 block text-xs font-bold text-slate-500 uppercase">City</label>
                <select value={city} onChange={(e) => onCity(e.target.value)} className="tf-input w-full rounded-xl border border-slate-300 px-3 py-2 text-sm">
                    <option value="">All Cities</option>
                    {taxonomies?.cities.map((c) => <option key={c} value={c}>{c}</option>)}
                </select>
            </div>

            <div>
                <label className="mb-1 block text-xs font-bold text-slate-500 uppercase">Star Rating</label>
                <select value={starRating} onChange={(e) => onStarRating(e.target.value)} className="tf-input w-full rounded-xl border border-slate-300 px-3 py-2 text-sm">
                    <option value="">Any Rating</option>
                    {[5, 4, 3].map((s) => <option key={s} value={s}>{s} Star</option>)}
                </select>
            </div>

            <div>
                <label className="mb-1 block text-xs font-bold text-slate-500 uppercase">Property Type</label>
                <select value={hotelTypeId} onChange={(e) => onHotelTypeId(e.target.value)} className="tf-input w-full rounded-xl border border-slate-300 px-3 py-2 text-sm">
                    <option value="">All Types</option>
                    {taxonomies?.hotel_types.map((t) => <option key={t.id} value={t.id}>{t.name}</option>)}
                </select>
            </div>

            <div>
                <label className="mb-1 block text-xs font-bold text-slate-500 uppercase">Amenity</label>
                <select value={amenityId} onChange={(e) => onAmenityId(e.target.value)} className="tf-input w-full rounded-xl border border-slate-300 px-3 py-2 text-sm">
                    <option value="">Any Amenity</option>
                    {taxonomies?.amenities.map((a) => <option key={a.id} value={a.id}>{a.name}</option>)}
                </select>
            </div>

            <label className="flex cursor-pointer items-center gap-2 pt-1 text-sm font-semibold">
                <input type="checkbox" checked={availableOnly} onChange={(e) => onAvailableOnly(e.target.checked)} className="h-4 w-4 rounded accent-[#1d70d8]" />
                <span>Available allotment only</span>
            </label>
        </aside>
    );
}
