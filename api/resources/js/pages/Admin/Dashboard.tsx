import { Head, Link, usePage } from '@inertiajs/react';

import { RecentAuditPanel } from '../../components/RecentAuditPanel';
import { SparkKpiCard } from '../../components/SparkKpiCard';
import { StatusBadge } from '../../components/StatusBadge';
import { AppLayout } from '../../layouts/AppLayout';
import type { AuditLog, Hotel, SharedProps, User } from '../../types/models';

interface Props {
    stats: { hoteliers: number; hotels: number; activeHotels: number; roomTypes: number; auditLogs?: number; pendingApprovals?: number };
    hoteliers: User[];
    hotelCounts: Record<string, number>;
    recentHotels: Hotel[];
    recentAudits?: AuditLog[];
    hotelScope?: 'all' | 'assigned';
    assignedHotelCount?: number;
}

export default function AdminDashboard({
    stats,
    hoteliers,
    hotelCounts,
    recentHotels,
    recentAudits = [],
    hotelScope = 'all',
    assignedHotelCount = 0,
}: Props) {
    const auth = usePage<SharedProps>().props.auth;
    const permissions = auth?.permissions ?? [];
    const canViewAudit = permissions.includes('audit.view');
    const canViewHoteliers = permissions.includes('hotelier.view');
    const canViewHotels = permissions.includes('hotel.view');
    const ownerMap = new Map(hoteliers.map((h) => [h.id, h.name]));
    const activePct = stats.hotels > 0 ? Math.round((stats.activeHotels / stats.hotels) * 100) : 0;

    return (
        <>
            <Head title="Admin Overview — TripFactory" />
            <AppLayout
                title="Platform Overview"
                subtitle="Manage hotelier partner accounts, curate featured properties, and oversee B2B marketplace supply."
                actions={
                    <>
                        {canViewHoteliers && (
                            <Link
                                href="/admin/hoteliers"
                                className="rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] px-4 py-2 text-xs font-bold text-white shadow-md shadow-blue-600/20 transition hover:brightness-110 sm:text-sm"
                            >
                                + Manage Hoteliers
                            </Link>
                        )}
                        {canViewHotels && (
                            <Link
                                href="/hotels"
                                className="rounded-xl border border-slate-200 bg-white px-4 py-2 text-xs font-semibold text-[#0f2544] shadow-xs transition hover:bg-slate-50 sm:text-sm"
                            >
                                Inspect Supply
                            </Link>
                        )}
                    </>
                }
            >
                {hotelScope === 'assigned' && (
                    <div className="mb-5 flex flex-wrap items-center justify-between gap-2 rounded-2xl border border-purple-200 bg-purple-50/80 px-4 py-3 text-xs font-semibold text-purple-900">
                        <span>
                            Territory Scope Active: Showing only your <strong>{assignedHotelCount}</strong> assigned hotel(s), buyouts, and B2B sales.
                        </span>
                        <span className="rounded-full bg-purple-200/80 px-2.5 py-0.5 text-[11px] font-bold uppercase">Assigned Hotels Only</span>
                    </div>
                )}

                {(canViewHoteliers || canViewHotels) && (
                    <div className="mb-6 grid grid-cols-1 gap-5 sm:grid-cols-2 xl:grid-cols-3">
                        {canViewHoteliers && (
                            <SparkKpiCard
                                title="Partner Hoteliers"
                                value={stats.hoteliers}
                                badge="Admin CRUD"
                                leftLabel="Accounts"
                                leftValue={stats.hoteliers}
                                rightLabel="Active Role"
                                rightValue="Hotelier"
                                bars={[2, 4, 3, 5, 4, 6, Math.max(4, stats.hoteliers * 2)]}
                                accent="#1d70d8"
                            />
                        )}
                        {canViewHotels && (
                            <>
                                <SparkKpiCard
                                    title="Marketplace Hotels"
                                    value={stats.hotels}
                                    badge={`${activePct}% Active`}
                                    leftLabel="Active"
                                    leftValue={stats.activeHotels}
                                    rightLabel="Inactive"
                                    rightValue={Math.max(0, stats.hotels - stats.activeHotels)}
                                    bars={[3, 5, 4, 7, 6, 8, Math.max(5, stats.hotels * 2)]}
                                    accent="#0ea5e9"
                                />
                                <SparkKpiCard
                                    title="Room Categories"
                                    value={stats.roomTypes}
                                    badge="Direct Pricing"
                                    leftLabel="Categories"
                                    leftValue={stats.roomTypes}
                                    rightLabel="Governance"
                                    rightValue="Curate & Delete"
                                    bars={[4, 6, 5, 7, 8, 9, Math.max(6, stats.roomTypes)]}
                                    accent="#0f2544"
                                />
                            </>
                        )}
                    </div>
                )}

                {(canViewHoteliers || canViewHotels) && (
                    <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
                        {canViewHoteliers && (
                            <div className={`rounded-2xl border border-slate-200/80 bg-white p-5 shadow-xs sm:p-6 ${canViewHotels ? 'lg:col-span-2' : 'lg:col-span-3'}`}>
                                <div className="flex flex-wrap items-center justify-between gap-2">
                                    <div>
                                        <h2 className="text-base font-bold text-[#0f2544]">Partner Hoteliers</h2>
                                        <p className="text-xs text-slate-500">Create, edit, or delete hotelier accounts.</p>
                                    </div>
                                    <Link href="/admin/hoteliers" className="text-xs font-bold text-[#1d70d8] hover:underline sm:text-sm">
                                        Open Hotelier CRUD →
                                    </Link>
                                </div>
                                <div className="mt-4 divide-y divide-slate-100">
                                    {hoteliers.map((h) => (
                                        <div key={h.id} className="flex flex-wrap items-center justify-between gap-2 py-3">
                                            <div className="min-w-0">
                                                <p className="truncate text-sm font-semibold text-[#0f2544]">{h.name}</p>
                                                <p className="truncate text-xs text-slate-500">{h.email}</p>
                                            </div>
                                            {canViewHotels && (
                                                <Link href={`/hotels?hotelier_id=${h.id}`} className="rounded-lg bg-blue-50 px-3 py-1 text-xs font-semibold text-[#1d70d8] transition hover:bg-blue-100">
                                                    {hotelCounts[String(h.id)] ?? 0} hotels →
                                                </Link>
                                            )}
                                        </div>
                                    ))}
                                </div>
                            </div>
                        )}

                        {canViewHotels && (
                            <div className={`space-y-6 ${canViewHoteliers ? '' : 'lg:col-span-3'}`}>
                                <div className="rounded-2xl border border-slate-200/80 bg-white p-5 shadow-xs sm:p-6">
                                    <h2 className="text-base font-bold text-[#0f2544]">Recent Marketplace Supply</h2>
                                    {recentHotels.length === 0 ? (
                                        <p className="mt-3 text-xs text-slate-500">No hotels onboarded yet.</p>
                                    ) : (
                                        <div className="mt-3 divide-y divide-slate-100">
                                            {recentHotels.map((hotel) => (
                                                <div key={hotel.id} className="flex items-center justify-between gap-2 py-2.5">
                                                    <div className="min-w-0">
                                                        <Link href={`/hotels/${hotel.id}`} className="block truncate text-sm font-semibold text-[#0f2544] hover:text-[#1d70d8]">{hotel.name}</Link>
                                                        <p className="truncate text-xs text-slate-500">{hotel.city} · {ownerMap.get(hotel.hotelier_id) ?? `#${hotel.hotelier_id}`}</p>
                                                    </div>
                                                    <StatusBadge active={hotel.is_active} />
                                                </div>
                                            ))}
                                        </div>
                                    )}
                                </div>
                            </div>
                        )}
                    </div>
                )}

                {canViewAudit && <RecentAuditPanel logs={recentAudits} />}
            </AppLayout>
        </>
    );
}
