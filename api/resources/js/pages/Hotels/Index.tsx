import { Head, Link, router, usePage } from '@inertiajs/react';
import { useMemo, useState } from 'react';

import { ConfirmDialog } from '../../components/ConfirmDialog';
import { HotelFormCard } from '../../components/HotelFormCard';
import { HotelListToolbar, type SortOption, type ViewMode } from '../../components/HotelListToolbar';
import { PaginationBar } from '../../components/PaginationBar';
import { StatusBadge } from '../../components/StatusBadge';
import { AppLayout } from '../../layouts/AppLayout';
import { useTablePageSize } from '../../store/appStore';
import type { Hotel, SharedProps, User } from '../../types/models';

interface HotelStat {
    room_types: number;
    total_allotment: number;
    min_price: string | null;
    currency: string;
}

interface Props {
    hotels: Hotel[];
    hoteliers: User[];
    selectedHotelierId: number | null;
    hotelStats?: Record<string, HotelStat>;
}

export default function HotelsIndex({ hotels, hoteliers, selectedHotelierId, hotelStats = {} }: Props) {
    const page = usePage<SharedProps>();
    const role = page.props.auth?.role ?? '';
    const isAdmin = role === 'admin' || role === 'superadmin';
    const [showForm, setShowForm] = useState(() => page.url.includes('new=1'));
    const [deletingHotel, setDeletingHotel] = useState<Hotel | null>(null);
    const [sortBy, setSortBy] = useState<SortOption>('best_selling');
    const [viewMode, setViewMode] = useState<ViewMode>('horizontal');
    const [perPage, setPerPage] = useTablePageSize('hotels');
    const [currentPage, setCurrentPage] = useState(1);
    const hotelierNames = new Map(hoteliers.map((h) => [h.id, h.name]));

    const sortedHotels = useMemo(() => {
        const numPrice = (h: Hotel): number | null => {
            const raw = hotelStats[String(h.id)]?.min_price;
            if (!raw) {
                return null;
            }
            const parsed = Number(raw);
            return Number.isFinite(parsed) ? parsed : null;
        };
        const allot = (h: Hotel): number => hotelStats[String(h.id)]?.total_allotment ?? 0;

        return [...hotels].sort((a, b) => {
            if (sortBy === 'best_selling') {
                if (a.is_featured !== b.is_featured) {
                    return a.is_featured ? -1 : 1;
                }
                const allotDiff = allot(b) - allot(a);
                if (allotDiff !== 0) {
                    return allotDiff;
                }
                return (b.star_rating ?? 0) - (a.star_rating ?? 0);
            }
            if (sortBy === 'price_asc') {
                const pa = numPrice(a);
                const pb = numPrice(b);
                if (pa === null && pb === null) {
                    return a.name.localeCompare(b.name);
                }
                if (pa === null) {
                    return 1;
                }
                if (pb === null) {
                    return -1;
                }
                return pa - pb;
            }
            if (sortBy === 'price_desc') {
                const pa = numPrice(a);
                const pb = numPrice(b);
                if (pa === null && pb === null) {
                    return a.name.localeCompare(b.name);
                }
                if (pa === null) {
                    return 1;
                }
                if (pb === null) {
                    return -1;
                }
                return pb - pa;
            }
            if (a.is_active !== b.is_active) {
                return a.is_active ? -1 : 1;
            }
            if (a.is_featured !== b.is_featured) {
                return a.is_featured ? -1 : 1;
            }
            return a.name.localeCompare(b.name);
        });
    }, [hotels, hotelStats, sortBy]);

    const lastPage = Math.max(1, Math.ceil(sortedHotels.length / perPage));
    const safePage = Math.min(currentPage, lastPage);
    const visibleHotels = useMemo(() => {
        const start = (safePage - 1) * perPage;
        return sortedHotels.slice(start, start + perPage);
    }, [sortedHotels, safePage, perPage]);

    return (
        <>
            <Head title="Hotels — TripFactory" />
            <AppLayout
                title={isAdmin ? 'Marketplace Hotels' : 'My Hotels'}
                subtitle={
                    isAdmin
                        ? 'Onboard hotels for partner hoteliers, curate listings, and inspect room inventory.'
                        : 'Manage all your properties, room categories, pricing, and platform allotment.'
                }
                actions={
                    <button
                        type="button"
                        onClick={() => setShowForm((prev) => !prev)}
                        className="cursor-pointer rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] px-4 py-2 text-sm font-bold text-white shadow-md shadow-blue-600/25 transition hover:brightness-110"
                    >
                        {showForm ? 'Close Form' : '+ Onboard Hotel'}
                    </button>
                }
            >
                {showForm && (
                    <HotelFormCard isAdmin={isAdmin} hoteliers={hoteliers} onClose={() => setShowForm(false)} />
                )}

                <HotelListToolbar
                    totalCount={sortedHotels.length}
                    sortBy={sortBy}
                    onSortChange={setSortBy}
                    viewMode={viewMode}
                    onViewChange={setViewMode}
                    isAdmin={isAdmin}
                    hoteliers={hoteliers}
                    selectedHotelierId={selectedHotelierId}
                    onFilterHotelier={(val) =>
                        router.get('/hotels', val ? { hotelier_id: val } : {}, { preserveState: true })
                    }
                />

                {sortedHotels.length === 0 ? (
                    <div className="rounded-2xl border border-dashed border-slate-300 bg-white p-12 text-center">
                        <p className="text-sm font-semibold text-[#0f2544]">No hotels found</p>
                        <p className="mt-1 text-sm text-slate-500">
                            Click &ldquo;+ Onboard Hotel&rdquo; above to add a property.
                        </p>
                    </div>
                ) : (
                    <div
                        className={
                            viewMode === 'horizontal'
                                ? 'grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3'
                                : 'flex flex-col gap-3.5'
                        }
                    >
                        {visibleHotels.map((hotel) => {
                            const st = hotelStats[String(hotel.id)];
                            const priceLabel = st?.min_price ? `₹${Number(st.min_price).toLocaleString('en-IN')}` : 'Rate not set';

                            return (
                                <div
                                    key={hotel.id}
                                    className={`group overflow-hidden rounded-2xl border border-slate-200/80 bg-white shadow-xs transition hover:-translate-y-0.5 hover:border-blue-300 hover:shadow-md ${
                                        viewMode === 'vertical' ? 'flex flex-col sm:flex-row sm:items-center sm:justify-between' : 'flex flex-col justify-between'
                                    }`}
                                >
                                    {viewMode === 'horizontal' && (
                                        hotel.featured_image_url ? (
                                            <Link href={`/hotels/${hotel.id}`} className="block h-40 w-full overflow-hidden bg-slate-100">
                                                <img
                                                    src={hotel.featured_image_url}
                                                    alt={hotel.name}
                                                    className="h-full w-full object-cover transition duration-300 group-hover:scale-105"
                                                />
                                            </Link>
                                        ) : (
                                            <div className="h-1.5 bg-gradient-to-r from-[#0f2544] via-[#1d70d8] to-[#6cb4ff]" />
                                        )
                                    )}

                                    <div className={viewMode === 'vertical' ? 'flex flex-1 flex-col gap-3 p-5 sm:flex-row sm:items-center sm:justify-between' : 'p-5'}>
                                        {viewMode === 'vertical' && hotel.featured_image_url && (
                                            <Link href={`/hotels/${hotel.id}`} className="h-20 w-28 shrink-0 overflow-hidden rounded-xl bg-slate-100">
                                                <img src={hotel.featured_image_url} alt={hotel.name} className="h-full w-full object-cover" />
                                            </Link>
                                        )}
                                        <div className="min-w-0 flex-1">
                                            <div className="flex flex-wrap items-center gap-2">
                                                <Link href={`/hotels/${hotel.id}`} className="truncate font-bold text-[#0f2544] group-hover:text-[#1d70d8]">
                                                    {hotel.name}
                                                </Link>
                                                {hotel.is_featured && (
                                                    <span className="rounded-full bg-blue-50 px-2 py-0.5 text-[10px] font-bold text-[#1d70d8] uppercase">
                                                        Best Seller
                                                    </span>
                                                )}
                                                <StatusBadge active={hotel.is_active} />
                                            </div>
                                            <p className="mt-1 text-xs text-slate-500">
                                                {hotel.city}, {hotel.country}
                                                {hotel.star_rating ? ` · ${hotel.star_rating}★` : ''}
                                                {isAdmin && ` · ${hotelierNames.get(hotel.hotelier_id) ?? `#${hotel.hotelier_id}`}`}
                                            </p>
                                            <div className="mt-2.5 flex flex-wrap items-center gap-3 text-xs">
                                                <span className="font-extrabold text-[#0f2544]">{priceLabel}</span>
                                                <span className="text-slate-400">·</span>
                                                <span className="font-semibold text-[#1d70d8]">{st?.total_allotment ?? 0} B2B allotment</span>
                                                <span className="text-slate-400">·</span>
                                                <span className="text-slate-500">{st?.room_types ?? 0} room types</span>
                                            </div>
                                        </div>

                                        <div
                                            className={
                                                viewMode === 'vertical'
                                                    ? 'flex shrink-0 items-center gap-2 sm:pl-4'
                                                    : 'mt-4 flex items-center justify-between gap-2 border-t border-slate-100 pt-3'
                                            }
                                        >
                                            <Link
                                                href={`/hotels/${hotel.id}`}
                                                className="rounded-lg bg-blue-50 px-3 py-1.5 text-xs font-bold text-[#1d70d8] transition hover:bg-[#1d70d8] hover:text-white"
                                            >
                                                Open Hotel Builder →
                                            </Link>
                                            <button
                                                type="button"
                                                onClick={() => setDeletingHotel(hotel)}
                                                className="cursor-pointer rounded-lg border border-rose-200 bg-rose-50 px-2.5 py-1.5 text-[11px] font-semibold text-rose-600 hover:bg-rose-100"
                                            >
                                                Delete
                                            </button>
                                        </div>
                                    </div>
                                </div>
                            );
                        })}
                    </div>
                )}

                {sortedHotels.length > 0 && (
                    <PaginationBar
                        page={safePage}
                        perPage={perPage}
                        total={sortedHotels.length}
                        itemLabel="hotels"
                        onPageChange={setCurrentPage}
                        onPerPageChange={(next) => {
                            setPerPage(next);
                            setCurrentPage(1);
                        }}
                    />
                )}

                <ConfirmDialog
                    open={Boolean(deletingHotel)}
                    title="Delete Hotel?"
                    message={`Are you sure you want to permanently delete "${deletingHotel?.name ?? ''}" and all its room types, media, and inventory?`}
                    confirmLabel="Yes, Delete Hotel"
                    onConfirm={() => {
                        if (deletingHotel) {
                            router.delete(`/hotels/${deletingHotel.id}`, { onFinish: () => setDeletingHotel(null) });
                        }
                    }}
                    onCancel={() => setDeletingHotel(null)}
                />
            </AppLayout>
        </>
    );
}
