import { Link } from 'react-router-dom';
import { resolveMediaUrl } from '../lib/api';
import type { HotelSearchItem, SearchMeta } from '../types/api';

interface Props {
    hotel: HotelSearchItem;
    search: SearchMeta;
    viewMode: 'grid' | 'list';
}

export function HotelCard({ hotel, search, viewMode }: Props) {
    const imgUrl = resolveMediaUrl(hotel.featured_image_url);
    const href = `/hotels/${hotel.id}?check_in=${search.check_in}&check_out=${search.check_out}&rooms=${search.rooms}&guests=${search.guests}`;

    return (
        <article className={`tf-surface group overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs transition hover:border-[#1d70d8]/50 hover:shadow-md ${viewMode === 'list' ? 'flex flex-col sm:flex-row' : 'flex flex-col'}`}>
            <div className={`relative overflow-hidden bg-gradient-to-br from-[#0f2544] to-[#1d70d8] ${viewMode === 'list' ? 'h-52 w-full shrink-0 sm:h-auto sm:w-72' : 'h-48 w-full'}`}>
                {imgUrl ? (
                    <img src={imgUrl} alt={hotel.name} className="h-full w-full object-cover transition duration-300 group-hover:scale-105" />
                ) : (
                    <div className="flex h-full w-full flex-col items-center justify-center p-4 text-blue-100/80">
                        <span className="text-2xl">🏨</span>
                        <span className="mt-1 text-xs font-semibold">{hotel.city}, {hotel.country}</span>
                    </div>
                )}
                <div className="absolute top-3 left-3 flex flex-wrap gap-1.5">
                    {hotel.is_featured && <span className="rounded-full bg-amber-400 px-2.5 py-0.5 text-[11px] font-extrabold text-slate-950">Featured B2B</span>}
                    {hotel.badges.slice(0, 2).map((b) => (
                        <span key={b.id} className="rounded-full bg-[#0f2544]/85 px-2.5 py-0.5 text-[11px] font-bold text-white">{b.name}</span>
                    ))}
                </div>
                {hotel.star_rating && (
                    <span className="absolute right-3 bottom-3 rounded-lg bg-slate-950/75 px-2 py-0.5 text-xs font-bold text-amber-300">{'★'.repeat(hotel.star_rating)}</span>
                )}
            </div>

            <div className="flex flex-1 flex-col justify-between p-5">
                <div>
                    <div className="flex flex-wrap items-start justify-between gap-2">
                        <div>
                            <h3 className="text-lg font-extrabold leading-snug">{hotel.name}</h3>
                            <p className="tf-muted mt-0.5 text-xs text-slate-500">
                                {[hotel.locality, hotel.city, hotel.country].filter(Boolean).join(', ')}
                                {hotel.distance_city_center ? ` · ${hotel.distance_city_center}` : ''}
                            </p>
                        </div>
                        <span className={`rounded-full px-2.5 py-1 text-[11px] font-bold ${hotel.has_availability ? 'bg-emerald-100 text-emerald-800' : 'bg-rose-100 text-rose-700'}`}>
                            {hotel.has_availability ? `${hotel.total_remaining_allotment} rooms left` : 'Sold out'}
                        </span>
                    </div>
                    {hotel.description && <p className="tf-muted mt-2 line-clamp-2 text-xs text-slate-600">{hotel.description}</p>}
                    <div className="mt-3 flex flex-wrap gap-1.5">
                        {hotel.hotel_types.slice(0, 2).map((ht) => (
                            <span key={ht.id} className="rounded-md bg-blue-50 px-2 py-0.5 text-[11px] font-semibold text-[#1d70d8]">{ht.name}</span>
                        ))}
                        {hotel.amenities.slice(0, 4).map((am) => (
                            <span key={am.id} className="rounded-md bg-slate-100 px-2 py-0.5 text-[11px] font-medium text-slate-600 dark:bg-slate-800 dark:text-slate-300">{am.name}</span>
                        ))}
                    </div>
                </div>

                <div className="mt-4 flex flex-wrap items-end justify-between gap-3 border-t border-slate-100 pt-4 dark:border-slate-800">
                    <div>
                        {hotel.lowest_nightly_b2b_rate ? (
                            <>
                                <p className="text-[11px] font-semibold text-slate-500 uppercase">B2B Agent Rate</p>
                                <p className="text-xl font-extrabold text-[#1d70d8]">
                                    ₹{Number(hotel.lowest_nightly_b2b_rate).toLocaleString('en-IN', { minimumFractionDigits: 2 })}
                                    <span className="text-xs font-medium text-slate-500"> /night</span>
                                </p>
                                <p className="tf-muted text-[11px] text-slate-500">
                                    Total ₹{Number(hotel.lowest_total_b2b_price).toLocaleString('en-IN', { minimumFractionDigits: 2 })} ({search.nights}N · {search.rooms} rm)
                                </p>
                            </>
                        ) : (
                            <p className="text-xs font-semibold text-rose-600">No rooms available on dates</p>
                        )}
                    </div>
                    <Link to={href} className="rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] px-4 py-2.5 text-xs font-bold text-white shadow-sm hover:opacity-95">
                        {hotel.has_availability ? 'View Rooms & Book →' : 'View Property'}
                    </Link>
                </div>
            </div>
        </article>
    );
}
