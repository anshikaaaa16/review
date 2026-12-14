import { useState } from 'react';
import { router } from '@inertiajs/react';
import { AppLayout } from '@/layouts/AppLayout';
import { ConfirmDialog } from '@/components/ConfirmDialog';
import { RoomMarkupTable, type RoomMarkupRow } from '@/components/RoomMarkupTable';
import { AdminBookingsTable, type AdminBookingRow } from '@/components/AdminBookingsTable';
import { ConfirmationLogTable, type BookingConfirmationLog } from '@/components/ConfirmationLogTable';

export default function AdminBookingsIndex({
    bookings,
    roomMarkups,
    confirmations = [],
}: {
    bookings: AdminBookingRow[];
    roomMarkups: RoomMarkupRow[];
    confirmations?: BookingConfirmationLog[];
}) {
    const [tab, setTab] = useState<'bookings' | 'pricing' | 'confirmations'>('bookings');
    const [cancelTarget, setCancelTarget] = useState<AdminBookingRow | null>(null);

    const confirmed = bookings.filter((b) => b.status === 'confirmed');
    const totalB2B = confirmed.reduce((s, b) => s + Number(b.b2b_total), 0);
    const totalNet = confirmed.reduce((s, b) => s + Number(b.net_total), 0);
    const totalMargin = totalB2B - totalNet;

    return (
        <AppLayout
            title="B2B Bookings & Resale Pricing"
            subtitle="Track agent bookings from pre-purchased allotment, inspect mediated confirmations, and configure B2B margins."
            actions={
                <div className="inline-flex rounded-xl border border-slate-200 bg-white p-1">
                    <button type="button" onClick={() => setTab('bookings')} className={`cursor-pointer rounded-lg px-4 py-1.5 text-xs font-bold ${tab === 'bookings' ? 'bg-[#1d70d8] text-white' : 'text-slate-600'}`}>
                        Agent Bookings ({bookings.length})
                    </button>
                    <button type="button" onClick={() => setTab('pricing')} className={`cursor-pointer rounded-lg px-4 py-1.5 text-xs font-bold ${tab === 'pricing' ? 'bg-[#1d70d8] text-white' : 'text-slate-600'}`}>
                        B2B Markup Rules ({roomMarkups.length})
                    </button>
                    <button type="button" onClick={() => setTab('confirmations')} className={`cursor-pointer rounded-lg px-4 py-1.5 text-xs font-bold ${tab === 'confirmations' ? 'bg-[#1d70d8] text-white' : 'text-slate-600'}`}>
                        Confirmations ({confirmations.length})
                    </button>
                </div>
            }
        >

            <div className="mb-6 grid gap-4 sm:grid-cols-4">
                <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs">
                    <p className="text-xs font-semibold text-slate-500 uppercase">Confirmed Bookings</p>
                    <p className="mt-1 text-2xl font-extrabold text-slate-900">{confirmed.length}</p>
                </div>
                <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs">
                    <p className="text-xs font-semibold text-slate-500 uppercase">Agent B2B Revenue</p>
                    <p className="mt-1 text-2xl font-extrabold text-[#1d70d8]">₹{totalB2B.toLocaleString('en-IN', { minimumFractionDigits: 2 })}</p>
                </div>
                <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs">
                    <p className="text-xs font-semibold text-slate-500 uppercase">Hotel Net Payable</p>
                    <p className="mt-1 text-2xl font-extrabold text-slate-800">₹{totalNet.toLocaleString('en-IN', { minimumFractionDigits: 2 })}</p>
                </div>
                <div className="rounded-2xl border border-emerald-200 bg-emerald-50/70 p-4 shadow-xs">
                    <p className="text-xs font-semibold text-emerald-700 uppercase">TripFactory Margin</p>
                    <p className="mt-1 text-2xl font-extrabold text-emerald-700">₹{totalMargin.toLocaleString('en-IN', { minimumFractionDigits: 2 })}</p>
                </div>
            </div>

            {tab === 'bookings' ? (
                <AdminBookingsTable
                    bookings={bookings}
                    onCancel={setCancelTarget}
                    onApprove={(b) => router.post(`/admin/bookings/${b.id}/approve`, {}, { preserveScroll: true })}
                />
            ) : tab === 'pricing' ? (
                <RoomMarkupTable rows={roomMarkups} />
            ) : (
                <ConfirmationLogTable logs={confirmations} />
            )}

            <ConfirmDialog
                open={cancelTarget !== null}
                title="Cancel B2B Booking?"
                message={`Cancel booking ${cancelTarget?.booking_reference ?? ''} for ${cancelTarget?.guest_name ?? ''}? Allotted rooms will be released back to TripFactory inventory.`}
                confirmLabel="Cancel Booking"
                onCancel={() => setCancelTarget(null)}
                onConfirm={() => {
                    if (cancelTarget) router.post(`/admin/bookings/${cancelTarget.id}/cancel`, {}, { onFinish: () => setCancelTarget(null) });
                }}
            />
        </AppLayout>
    );
}
