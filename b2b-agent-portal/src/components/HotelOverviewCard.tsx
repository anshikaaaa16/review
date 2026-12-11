import { useState } from 'react';
import { resolveMediaUrl } from '../lib/api';
import type { HotelDetailResponse } from '../types/api';

export function HotelOverviewCard({ data }: { data: HotelDetailResponse }) {
    const allPhotos = [
        ...(data.hotel.featured_image_url ? [data.hotel.featured_image_url] : []),
        ...data.gallery.map((g) => g.image_url),
    ].filter((v, idx, arr) => arr.indexOf(v) === idx);

    const [activeIdx, setActiveIdx] = useState(0);
    const activeUrl = resolveMediaUrl(allPhotos[activeIdx] ?? allPhotos[0] ?? null);

    return (
        <div className="tf-surface overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
            {activeUrl && (
                <div>
                    <img src={activeUrl} alt={data.hotel.name} className="h-72 w-full object-cover sm:h-80" />
                    {allPhotos.length > 1 && (
                        <div className="flex gap-2 overflow-x-auto border-b border-slate-200 bg-slate-50/80 p-3 dark:border-slate-700 dark:bg-slate-900/60">
                            {allPhotos.map((u, idx) => {
                                const thumb = resolveMediaUrl(u);
                                if (!thumb) return null;
                                return (
                                    <button
                                        key={u}
                                        type="button"
                                        onClick={() => setActiveIdx(idx)}
                                        className={`h-16 w-24 shrink-0 cursor-pointer overflow-hidden rounded-lg border-2 transition ${
                                            idx === activeIdx ? 'border-[#1d70d8] ring-2 ring-blue-500/30' : 'border-transparent opacity-80 hover:opacity-100'
                                        }`}
                                    >
                                        <img src={thumb} alt={`${data.hotel.name} ${idx + 1}`} className="h-full w-full object-cover" />
                                    </button>
                                );
                            })}
                        </div>
                    )}
                </div>
            )}
            <div className="p-6">
                <div className="flex flex-wrap items-start justify-between gap-4">
                    <div>
                        <div className="flex flex-wrap items-center gap-2">
                            {data.hotel.star_rating && <span className="text-sm font-bold text-amber-500">{'★'.repeat(data.hotel.star_rating)}</span>}
                            {data.badges.map((b) => <span key={b.id} className="rounded-full bg-[#0f2544] px-2.5 py-0.5 text-[11px] font-bold text-white">{b.name}</span>)}
                        </div>
                        <h1 className="mt-1 text-2xl font-extrabold">{data.hotel.name}</h1>
                        <p className="tf-muted mt-0.5 text-sm text-slate-500">{data.hotel.address}, {data.hotel.city}, {data.hotel.country}</p>
                    </div>
                    <div className="text-right text-xs">
                        {data.hotel.check_in_time && <p>Check-in: <strong>{data.hotel.check_in_time}</strong></p>}
                        {data.hotel.check_out_time && <p>Check-out: <strong>{data.hotel.check_out_time}</strong></p>}
                        {data.hotel.distance_airport && <p className="mt-1 text-slate-500">Airport: {data.hotel.distance_airport}</p>}
                    </div>
                </div>
                {data.hotel.description && <p className="tf-muted mt-4 text-sm leading-relaxed text-slate-600">{data.hotel.description}</p>}
                <div className="mt-4 flex flex-wrap gap-1.5">
                    {data.amenities.map((a) => <span key={a.id} className="rounded-lg bg-slate-100 px-2.5 py-1 text-xs font-semibold text-slate-700 dark:bg-slate-800 dark:text-slate-200">{a.name}</span>)}
                </div>
                {data.nearby_places.length > 0 && (
                    <div className="mt-4 border-t border-slate-100 pt-3 text-xs dark:border-slate-800">
                        <span className="font-bold text-slate-500 uppercase">Nearby: </span>
                        {data.nearby_places.map((p) => `${p.name} (${p.distance_text})`).join(' · ')}
                    </div>
                )}
            </div>
        </div>
    );
}
