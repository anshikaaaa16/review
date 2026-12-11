import { useState } from 'react';
import { router } from '@inertiajs/react';
import { ConfirmDialog } from '@/components/ConfirmDialog';
import { HotelierPurchaseRequestsTable, type HotelierPurchaseRow } from '@/components/HotelierPurchaseRequestsTable';
import { AppLayout } from '@/layouts/AppLayout';

interface HotelierBookingRow {
    id: number;
    booking_reference: string;
    hotel_name: string;
    room_type_name: string;
    check_in: string;
    check_out: string;
    nights: number;
    rooms_count: number;
    guests_count: number;
    guest_name: string;
    guest_phone: string;
    special_requests: string | null;
    currency: string;
    net_total: string;
    status: string;
    hotel_confirmation_number?: string | null;
}

export default function HotelierBookingsIndex({
    bookings,
    purchaseRequests = [],
}: {
    bookings: HotelierBookingRow[];
    purchaseRequests?: HotelierPurchaseRow[];
}) {
    const [rejectTarget, setRejectTarget] = useState<HotelierBookingRow | null>(null);
    const [rejectPurchase, setRejectPurchase] = useState<HotelierPurchaseRow | null>(null);
    const [hcnDrafts, setHcnDrafts] = useState<Record<number, string>>({});
    const pendingPurchases = purchaseRequests.filter((p) => p.status === 'pending_approval');
    const pending = bookings.filter((b) => b.status === 'pending_approval');
    const confirmed = bookings.filter((b) => b.status === 'confirmed');
    const netTotal = confirmed.reduce((sum, b) => sum + Number(b.net_total), 0);

    return (
        <AppLayout
            title="Allotment & Bookings"
            subtitle="Approve allotment purchase requests and track confirmed guest reservations at contracted net rates."
        >

            <div className="mb-6 grid gap-4 sm:grid-cols-4">
                <div className="rounded-2xl border border-amber-200 bg-amber-50/70 p-4 shadow-xs">
                    <p className="text-xs font-semibold text-amber-800 uppercase">Pending Approvals</p>
                    <p className="mt-1 text-2xl font-extrabold text-amber-800">{pendingPurchases.length + pending.length}</p>
                </div>
                <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs">
                    <p className="text-xs font-semibold text-slate-500 uppercase">Confirmed Stays</p>
                    <p className="mt-1 text-2xl font-extrabold text-slate-900">{confirmed.length}</p>
                </div>
                <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs">
                    <p className="text-xs font-semibold text-slate-500 uppercase">Rooms Utilized</p>
                    <p className="mt-1 text-2xl font-extrabold text-[#1d70d8]">{confirmed.reduce((s, b) => s + b.rooms_count, 0)}</p>
                </div>
                <div className="rounded-2xl border border-emerald-200 bg-emerald-50/70 p-4 shadow-xs">
                    <p className="text-xs font-semibold text-emerald-700 uppercase">Contracted Net Payout</p>
                    <p className="mt-1 text-2xl font-extrabold text-emerald-700">₹{netTotal.toLocaleString('en-IN', { minimumFractionDigits: 2 })}</p>
                </div>
            </div>

            <HotelierPurchaseRequestsTable
                requests={purchaseRequests}
                onApprove={(p) => router.post(`/hotelier/purchases/${p.id}/approve`, {}, { preserveScroll: true })}
                onReject={setRejectPurchase}
            />

            <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
                <div className="overflow-x-auto">
                    <table className="w-full text-left text-sm">
                        <thead className="border-b border-slate-200 bg-slate-50 text-xs font-bold text-slate-600 uppercase">
                            <tr>
                                <th className="px-4 py-3">Reference</th>
                                <th className="px-4 py-3">Property &amp; Room</th>
                                <th className="px-4 py-3">Guest Details</th>
                                <th className="px-4 py-3">Stay Dates</th>
                                <th className="px-4 py-3">Contracted Net</th>
                                <th className="px-4 py-3">Status</th>
                                <th className="px-4 py-3 text-right">Actions</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-slate-100">
                            {bookings.map((b) => (
                                <tr key={b.id} className="hover:bg-slate-50/70">
                                    <td className="px-4 py-3 font-mono text-xs font-bold text-[#1d70d8]">{b.booking_reference}</td>
                                    <td className="px-4 py-3">
                                        <p className="font-bold text-slate-900">{b.hotel_name}</p>
                                        <p className="text-xs text-slate-500">{b.room_type_name}</p>
                                    </td>
                                    <td className="px-4 py-3">
                                        <p className="font-semibold text-slate-800">{b.guest_name}</p>
                                        <p className="text-xs text-slate-500">{b.guest_phone}</p>
                                    </td>
                                    <td className="px-4 py-3 text-xs">
                                        <p className="font-semibold text-slate-800">{b.check_in} → {b.check_out}</p>
                                        <p className="text-slate-500">{b.nights}N · {b.rooms_count} rm · {b.guests_count} guests</p>
                                    </td>
                                    <td className="px-4 py-3 font-bold text-slate-900">₹{Number(b.net_total).toLocaleString('en-IN')}</td>
                                    <td className="px-4 py-3">
                                        <span className={`inline-flex rounded-full px-2.5 py-0.5 text-xs font-bold capitalize ${b.status === 'confirmed' ? 'bg-emerald-100 text-emerald-800' : b.status === 'pending_approval' ? 'bg-amber-100 text-amber-900' : 'bg-slate-200 text-slate-700'}`}>
                                            {b.status.replace('_', ' ')}
                                        </span>
                                    </td>
                                    <td className="px-4 py-3 text-right">
                                        {b.status === 'pending_approval' ? (
                                            <div className="inline-flex gap-2">
                                                <button type="button" onClick={() => router.post(`/hotelier/bookings/${b.id}/approve`, {}, { preserveScroll: true })} className="cursor-pointer rounded-lg bg-emerald-600 px-2.5 py-1 text-xs font-bold text-white hover:bg-emerald-700">Approve</button>
                                                <button type="button" onClick={() => setRejectTarget(b)} className="cursor-pointer rounded-lg border border-rose-200 px-2.5 py-1 text-xs font-bold text-rose-600 hover:bg-rose-50">Reject</button>
                                            </div>
                                        ) : b.status === 'confirmed' ? (
                                            b.hotel_confirmation_number ? (
                                                <span className="inline-flex rounded-lg bg-emerald-50 px-2.5 py-1 font-mono text-xs font-bold text-emerald-800">
                                                    HCN: {b.hotel_confirmation_number}
                                                </span>
                                            ) : (
                                                <div className="inline-flex items-center gap-1.5">
                                                    <input
                                                        type="text"
                                                        placeholder="Enter HCN..."
                                                        value={hcnDrafts[b.id] ?? ''}
                                                        onChange={(e) => setHcnDrafts((prev) => ({ ...prev, [b.id]: e.target.value }))}
                                                        className="w-28 rounded-lg border border-slate-300 px-2 py-1 font-mono text-xs"
                                                    />
                                                    <button
                                                        type="button"
                                                        onClick={() => {
                                                            const val = (hcnDrafts[b.id] ?? '').trim();
                                                            if (val) router.post(`/hotelier/bookings/${b.id}/confirm-hcn`, { hotel_confirmation_number: val }, { preserveScroll: true });
                                                        }}
                                                        className="cursor-pointer rounded-lg bg-[#1d70d8] px-2.5 py-1 text-xs font-bold text-white hover:bg-[#0f5bb5]"
                                                    >
                                                        Save HCN
                                                    </button>
                                                </div>
                                            )
                                        ) : null}
                                    </td>
                                </tr>
                            ))}
                            {bookings.length === 0 && (
                                <tr><td colSpan={7} className="px-4 py-10 text-center text-slate-500">No allotment bookings received yet.</td></tr>
                            )}
                        </tbody>
                    </table>
                </div>
            </div>

            <ConfirmDialog
                open={rejectTarget !== null}
                title="Reject On-Request Booking?"
                message={`Reject booking ${rejectTarget?.booking_reference ?? ''}? Held rooms will be released back to allotment.`}
                confirmLabel="Reject Booking"
                onCancel={() => setRejectTarget(null)}
                onConfirm={() => { if (rejectTarget) router.post(`/hotelier/bookings/${rejectTarget.id}/reject`, { reason: 'Declined by hotel partner' }, { onFinish: () => setRejectTarget(null) }); }}
            />
            <ConfirmDialog
                open={rejectPurchase !== null}
                title="Reject TripFactory Allotment Request?"
                message={`Reject purchase request ${rejectPurchase?.purchase_reference ?? ''} (${rejectPurchase?.rooms_per_night ?? 0} rooms/night)? These rooms will NOT be allocated or published to Travel Agents.`}
                confirmLabel="Reject Request"
                onCancel={() => setRejectPurchase(null)}
                onConfirm={() => { if (rejectPurchase) router.post(`/hotelier/purchases/${rejectPurchase.id}/reject`, { reason: 'Declined by hotelier' }, { onFinish: () => setRejectPurchase(null) }); }}
            />
        </AppLayout>
    );
}
