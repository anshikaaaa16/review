import { useMemo, useState, type FormEvent } from 'react';
import { Head, router } from '@inertiajs/react';

import { AuditDiffModal } from '@/components/AuditDiffModal';
import { PaginationBar } from '@/components/PaginationBar';
import { AppLayout } from '@/layouts/AppLayout';
import { useTablePageSize } from '@/store/appStore';
import type { AuditLog, Hotel } from '@/types/models';

interface Props {
    logs: AuditLog[];
    hotels: Hotel[];
    filters: { hotel_id: string; entity_type: string; q: string };
}

export default function AdminAuditLogsIndex({ logs, hotels, filters }: Props) {
    const [hotelId, setHotelId] = useState(filters.hotel_id || '');
    const [entityType, setEntityType] = useState(filters.entity_type || 'all');
    const [q, setQ] = useState(filters.q || '');
    const [inspectLog, setInspectLog] = useState<AuditLog | null>(null);
    const [perPage, setPerPage] = useTablePageSize('audit_logs');
    const [page, setPage] = useState(1);

    const lastPage = Math.max(1, Math.ceil(logs.length / perPage));
    const safePage = Math.min(page, lastPage);
    const visibleLogs = useMemo(() => {
        const start = (safePage - 1) * perPage;
        return logs.slice(start, start + perPage);
    }, [logs, safePage, perPage]);

    function applyFilters(e: FormEvent) {
        e.preventDefault();
        router.get('/admin/audit-logs', { hotel_id: hotelId, entity_type: entityType, q }, { preserveState: true });
    }

    return (
        <>
            <Head title="Audit Trail — TripFactory" />
            <AppLayout title="Hotel & Platform Audit Trail" subtitle="Every hotel price, room, booking mode, approval, and admin change logged in PostgreSQL.">
                <form onSubmit={applyFilters} className="mb-5 grid gap-3 rounded-2xl border border-slate-200 bg-white p-4 shadow-xs sm:grid-cols-4">
                    <input type="text" value={q} onChange={(e) => setQ(e.target.value)} placeholder="Search summary, actor, action..." className="rounded-xl border border-slate-300 px-3 py-2 text-sm" />
                    <select value={hotelId} onChange={(e) => setHotelId(e.target.value)} className="rounded-xl border border-slate-300 px-3 py-2 text-sm">
                        <option value="">All Hotels</option>
                        {hotels.map((h) => <option key={h.id} value={h.id}>{h.name}</option>)}
                    </select>
                    <select value={entityType} onChange={(e) => setEntityType(e.target.value)} className="rounded-xl border border-slate-300 px-3 py-2 text-sm">
                        <option value="all">All Change Types</option>
                        <option value="room_inventory">Daily Prices &amp; Allotment</option>
                        <option value="room_type">Room Types &amp; Booking Modes</option>
                        <option value="hotel">Hotel Profile &amp; Media</option>
                        <option value="allotment_purchase">Allotment Buyouts</option>
                        <option value="booking">Bookings, Confirmations &amp; HCN</option>
                        <option value="admin_user">Admin Permissions &amp; Scope</option>
                        <option value="branding">Branding &amp; Theme</option>
                        <option value="account">Account &amp; Password</option>
                    </select>
                    <div className="flex gap-2">
                        <button type="submit" className="flex-1 cursor-pointer rounded-xl bg-[#1d70d8] px-4 py-2 text-sm font-bold text-white hover:brightness-110">Filter Logs</button>
                        {(hotelId || entityType !== 'all' || q) && (
                            <button
                                type="button"
                                onClick={() => {
                                    setHotelId('');
                                    setEntityType('all');
                                    setQ('');
                                    router.get('/admin/audit-logs', {}, { preserveState: true });
                                }}
                                className="cursor-pointer rounded-xl border border-slate-300 px-3 py-2 text-xs font-bold text-slate-600 hover:bg-slate-50"
                            >
                                Reset
                            </button>
                        )}
                    </div>
                </form>

                <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
                    <div className="overflow-x-auto">
                        <table className="w-full text-left text-xs">
                            <thead className="border-b border-slate-200 bg-slate-50 font-bold text-slate-600 uppercase">
                                <tr>
                                    <th className="px-4 py-3">Timestamp</th>
                                    <th className="px-4 py-3">Actor</th>
                                    <th className="px-4 py-3">Hotel</th>
                                    <th className="px-4 py-3">Action</th>
                                    <th className="px-4 py-3">Summary</th>
                                    <th className="px-4 py-3 text-right">Details</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-slate-100">
                                {visibleLogs.map((log) => (
                                    <tr key={log.id} onClick={() => setInspectLog(log)} className="cursor-pointer hover:bg-slate-50/70">
                                        <td className="px-4 py-3 whitespace-nowrap font-mono text-[11px] text-slate-500">{new Date(log.created_at).toLocaleString()}</td>
                                        <td className="px-4 py-3">
                                            <p className="font-bold text-slate-900">{log.actor_name}</p>
                                            <p className="text-[11px] text-slate-500">{log.actor_email} · <span className="uppercase">{log.actor_role}</span></p>
                                        </td>
                                        <td className="px-4 py-3 font-semibold text-slate-700">{log.hotel_name ?? 'Platform'}</td>
                                        <td className="px-4 py-3 whitespace-nowrap"><span className="rounded-md bg-blue-50 px-2 py-0.5 font-mono text-[11px] font-bold text-[#1d70d8]">{log.action}</span></td>
                                        <td className="max-w-md break-words px-4 py-3 text-slate-800">{log.summary}</td>
                                        <td className="px-4 py-3 text-right whitespace-nowrap">
                                            <button
                                                type="button"
                                                onClick={(e) => {
                                                    e.stopPropagation();
                                                    setInspectLog(log);
                                                }}
                                                className="cursor-pointer rounded-lg border border-slate-300 px-2.5 py-1 text-[11px] font-bold text-slate-700 hover:bg-slate-100"
                                            >
                                                {log.old_values || log.new_values ? 'Inspect Diff' : 'Details'}
                                            </button>
                                        </td>
                                    </tr>
                                ))}
                                {logs.length === 0 && <tr><td colSpan={6} className="px-4 py-10 text-center text-slate-500">No matching audit entries found.</td></tr>}
                            </tbody>
                        </table>
                    </div>
                </div>
                {logs.length > 0 && (
                    <PaginationBar
                        page={safePage}
                        perPage={perPage}
                        total={logs.length}
                        itemLabel="audit logs"
                        onPageChange={setPage}
                        onPerPageChange={(next) => {
                            setPerPage(next);
                            setPage(1);
                        }}
                    />
                )}
                <AuditDiffModal log={inspectLog} onClose={() => setInspectLog(null)} />
            </AppLayout>
        </>
    );
}
