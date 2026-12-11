import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { api, ApiError } from '../lib/api';
import { useAuth } from '../context/AuthContext';
import { PortalLayout } from '../components/PortalLayout';
import { ConfirmDialog } from '../components/ConfirmDialog';
import { BookingsTable } from '../components/BookingsTable';
import type { AgentBooking } from '../types/api';

export function BookingsPage() {
    const { stats, refreshMe } = useAuth();
    const [status, setStatus] = useState<'all' | 'pending_approval' | 'confirmed' | 'rejected' | 'cancelled'>('all');
    const [q, setQ] = useState('');
    const [bookings, setBookings] = useState<AgentBooking[]>([]);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState<string | null>(null);
    const [cancelTarget, setCancelTarget] = useState<AgentBooking | null>(null);
    const [cancelling, setCancelling] = useState(false);

    async function load() {
        setLoading(true);
        setError(null);
        try {
            const res = await api.listBookings({ status, q });
            setBookings(res.bookings);
        } catch (err) {
            setError(err instanceof ApiError ? err.message : 'Failed to fetch bookings.');
        } finally {
            setLoading(false);
        }
    }

    useEffect(() => { void load(); }, [status]);

    async function confirmCancel() {
        if (!cancelTarget) return;
        setCancelling(true);
        try {
            await api.cancelBooking(cancelTarget.id, 'Cancelled by travel agent via B2B Portal');
            setCancelTarget(null);
            await Promise.all([load(), refreshMe()]);
        } catch (err) {
            setError(err instanceof ApiError ? err.message : 'Cancellation failed.');
        } finally {
            setCancelling(false);
        }
    }

    return (
        <PortalLayout>
            <div className="mb-6 flex flex-wrap items-center justify-between gap-3">
                <div>
                    <h1 className="text-2xl font-extrabold">My Agency Bookings</h1>
                    <p className="tf-muted mt-0.5 text-sm text-slate-500">View confirmed vouchers, manage client stays, or cancel to release allotment.</p>
                </div>
                <Link to="/" className="rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] px-4 py-2.5 text-sm font-bold text-white shadow-sm">
                    + New Hotel Booking
                </Link>
            </div>

            {stats && (
                <div className="mb-6 grid gap-4 sm:grid-cols-4">
                    <div className="tf-surface rounded-2xl border border-slate-200 bg-white p-4"><p className="text-xs font-semibold text-slate-500 uppercase">Total Bookings</p><p className="mt-1 text-2xl font-extrabold">{stats.total_bookings}</p></div>
                    <div className="tf-surface rounded-2xl border border-slate-200 bg-white p-4"><p className="text-xs font-semibold text-slate-500 uppercase">Confirmed Stays</p><p className="mt-1 text-2xl font-extrabold text-emerald-600">{stats.confirmed_bookings}</p></div>
                    <div className="tf-surface rounded-2xl border border-slate-200 bg-white p-4"><p className="text-xs font-semibold text-slate-500 uppercase">Rooms Booked</p><p className="mt-1 text-2xl font-extrabold text-[#1d70d8]">{stats.total_rooms_booked}</p></div>
                    <div className="tf-surface rounded-2xl border border-slate-200 bg-white p-4"><p className="text-xs font-semibold text-slate-500 uppercase">Confirmed B2B Spend</p><p className="mt-1 text-2xl font-extrabold">₹{Number(stats.confirmed_spend).toLocaleString('en-IN')}</p></div>
                </div>
            )}

            <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
                <div className="inline-flex rounded-xl border border-slate-200 bg-white p-1 dark:border-slate-700 dark:bg-slate-900">
                    {(['all', 'pending_approval', 'confirmed', 'rejected', 'cancelled'] as const).map((s) => (
                        <button key={s} type="button" onClick={() => setStatus(s)} className={`cursor-pointer rounded-lg px-3 py-1.5 text-xs font-bold capitalize ${status === s ? 'bg-[#1d70d8] text-white' : 'text-slate-600 dark:text-slate-300'}`}>{s.replace('_', ' ')}</button>
                    ))}
                </div>
                <form onSubmit={(e) => { e.preventDefault(); void load(); }} className="flex gap-2">
                    <input type="text" value={q} onChange={(e) => setQ(e.target.value)} placeholder="Reference, guest, hotel..." className="tf-input rounded-xl border border-slate-300 bg-white px-3 py-1.5 text-sm" />
                    <button type="submit" className="cursor-pointer rounded-xl bg-slate-800 px-3.5 py-1.5 text-xs font-bold text-white">Search</button>
                </form>
            </div>

            {error && <div className="mb-4 rounded-xl bg-rose-50 px-4 py-3 text-sm text-rose-700">{error}</div>}
            <BookingsTable bookings={bookings} loading={loading} onCancel={setCancelTarget} />

            <ConfirmDialog
                open={cancelTarget !== null}
                title="Cancel Booking?"
                message={`Cancel booking ${cancelTarget?.booking_reference ?? ''} for ${cancelTarget?.guest_name ?? ''}? Allotted rooms will be released back to TripFactory inventory.`}
                confirmLabel="Cancel Booking"
                busy={cancelling}
                onCancel={() => setCancelTarget(null)}
                onConfirm={confirmCancel}
            />
        </PortalLayout>
    );
}
