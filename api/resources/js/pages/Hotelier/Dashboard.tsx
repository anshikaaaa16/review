import { Head, Link, usePage } from '@inertiajs/react';

import { HotelierAnalyticsRow, type HotelSummary } from '../../components/HotelierAnalyticsRow';
import { SparkKpiCard } from '../../components/SparkKpiCard';
import { StatusBadge } from '../../components/StatusBadge';
import { AppLayout } from '../../layouts/AppLayout';
import type { Hotel, SharedProps } from '../../types/models';

interface Props {
    hotels: Hotel[];
    hotelSummaries: Record<string, HotelSummary>;
    stats: {
        hotels: number;
        roomTypes: number;
        totalRooms: number;
        totalAllotment: number;
    };
}

export default function HotelierDashboard({ hotels, hotelSummaries, stats }: Props) {
    const permissions = usePage<SharedProps>().props.auth?.permissions ?? [];
    const canViewHotels = permissions.includes('hotel.view');
    const canCreateHotels = permissions.includes('hotel.create');
    const activeHotels = hotels.filter((h) => h.is_active).length;
    const utilization = stats.totalRooms > 0 ? Math.round((stats.totalAllotment / stats.totalRooms) * 100) : 0;

    return (
        <>
            <Head title="Dashboard — TripFactory Partner Portal" />

            <AppLayout
                title="Overview"
                subtitle="Welcome to your TripFactory Hotel Partner workspace — real-time inventory, pricing & B2B allotment."
                actions={
                    <>
                        <Link
                            href="/account"
                            className="rounded-xl border border-slate-200 bg-white px-4 py-2 text-xs font-semibold text-[#0f2544] shadow-xs transition hover:bg-slate-50 sm:text-sm"
                        >
                            Account &amp; Security
                        </Link>
                        {canCreateHotels && (
                            <Link
                                href="/hotels?new=1"
                                className="rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] px-4 py-2 text-xs font-bold text-white shadow-md shadow-blue-600/20 transition hover:brightness-110 sm:text-sm"
                            >
                                + Add New Hotel
                            </Link>
                        )}
                    </>
                }
            >
                <div className="space-y-6">
                    <div className="grid grid-cols-1 gap-5 sm:grid-cols-2 xl:grid-cols-3">
                        <SparkKpiCard
                            title="My Properties"
                            value={stats.hotels}
                            badge={`${activeHotels} Active`}
                            leftLabel="Active"
                            leftValue={activeHotels}
                            rightLabel="Room Types"
                            rightValue={stats.roomTypes}
                            bars={[3, 5, 4, 6, 5, 7, Math.max(4, stats.hotels * 3)]}
                            accent="#1d70d8"
                        />
                        <SparkKpiCard
                            title="Physical Rooms"
                            value={stats.totalRooms}
                            badge="Live Capacity"
                            leftLabel="Allotted"
                            leftValue={stats.totalAllotment}
                            rightLabel="Direct / Reserve"
                            rightValue={Math.max(0, stats.totalRooms - stats.totalAllotment)}
                            bars={[4, 7, 5, 8, 6, 9, Math.max(5, stats.totalRooms)]}
                            accent="#0ea5e9"
                        />
                        <SparkKpiCard
                            title="B2B Platform Allotment"
                            value={stats.totalAllotment}
                            badge={`${utilization}% Share`}
                            leftLabel="Utilization"
                            leftValue={`${utilization}%`}
                            rightLabel="Instant Rates"
                            rightValue="Active"
                            bars={[2, 4, 6, 5, 7, 8, Math.max(4, stats.totalAllotment)]}
                            accent="#10b981"
                        />
                    </div>

                    <HotelierAnalyticsRow
                        hotels={hotels}
                        hotelSummaries={hotelSummaries}
                        totalRooms={stats.totalRooms}
                        totalAllotment={stats.totalAllotment}
                        roomTypes={stats.roomTypes}
                    />

                    {canViewHotels && (
                        <div>
                            <div className="mb-4 flex items-center justify-between">
                                <h2 className="text-base font-bold text-[#0f2544]">Your Properties</h2>
                                <Link href="/hotels" className="text-sm font-semibold text-[#1d70d8] hover:underline">
                                    Manage all →
                                </Link>
                            </div>

                        {hotels.length === 0 ? (
                            <div className="rounded-2xl border border-dashed border-slate-300 bg-white p-10 text-center">
                                <p className="text-sm font-semibold text-[#0f2544]">No properties onboarded yet</p>
                                <p className="mt-1 text-sm text-slate-500">
                                    Add your first hotel to start configuring room types, nightly rates, and B2B allotment.
                                </p>
                                <Link
                                    href="/hotels?new=1"
                                    className="mt-4 inline-block rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] px-5 py-2.5 text-sm font-semibold text-white shadow-md shadow-blue-600/20"
                                >
                                    Onboard your first hotel
                                </Link>
                            </div>
                        ) : (
                            <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
                                {hotels.map((hotel) => {
                                    const s = hotelSummaries[String(hotel.id)];
                                    return (
                                        <div key={hotel.id} className="rounded-2xl border border-slate-200/80 bg-white p-5 shadow-xs transition hover:border-blue-200 hover:shadow-md">
                                            <div className="flex items-start justify-between gap-2">
                                                <div className="min-w-0">
                                                    <h3 className="truncate text-base font-bold text-[#0f2544]">{hotel.name}</h3>
                                                    <p className="truncate text-xs text-slate-500">{hotel.address}, {hotel.city}, {hotel.country}</p>
                                                </div>
                                                <StatusBadge active={hotel.is_active} />
                                            </div>
                                            <div className="mt-4 grid grid-cols-3 gap-2 rounded-xl bg-[#f4f7fc] p-3 text-center">
                                                <div>
                                                    <p className="text-[10px] font-semibold text-slate-500 uppercase">Room Types</p>
                                                    <p className="mt-0.5 text-sm font-bold text-[#0f2544] tabular-nums">{s?.room_types ?? 0}</p>
                                                </div>
                                                <div>
                                                    <p className="text-[10px] font-semibold text-slate-500 uppercase">B2B Allotment</p>
                                                    <p className="mt-0.5 text-sm font-bold text-[#1d70d8] tabular-nums">{s?.total_allotment ?? 0} / {s?.total_rooms ?? 0}</p>
                                                </div>
                                                <div>
                                                    <p className="text-[10px] font-semibold text-slate-500 uppercase">From Rate</p>
                                                    <p className="mt-0.5 text-sm font-bold text-[#0f2544] tabular-nums">{s?.min_price ? `₹${Number(s.min_price).toLocaleString('en-IN')}` : 'Not set'}</p>
                                                </div>
                                            </div>
                                            <div className="mt-4">
                                                <Link href={`/hotels/${hotel.id}`} className="inline-block rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] px-4 py-2 text-xs font-bold text-white shadow-xs transition hover:brightness-110">
                                                    Open Hotel Builder &amp; Rates →
                                                </Link>
                                            </div>
                                        </div>
                                    );
                                })}
                            </div>
                        )}
                        </div>
                    )}
                </div>
            </AppLayout>
        </>
    );
}
