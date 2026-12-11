import { useEffect, useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { api, ApiError } from '../lib/api';
import { useAuth } from '../context/AuthContext';
import { PortalLayout } from '../components/PortalLayout';
import { ConfirmDialog } from '../components/ConfirmDialog';
import { VoucherCard } from '../components/VoucherCard';
import type { AgentBooking } from '../types/api';

export function BookingVoucherPage() {
    const { id } = useParams();
    const { agency, refreshMe } = useAuth();
    const [booking, setBooking] = useState<AgentBooking | null>(null);
    const [error, setError] = useState<string | null>(null);
    const [guestCopy, setGuestCopy] = useState(false);
    const [cancelOpen, setCancelOpen] = useState(false);
    const [busy, setBusy] = useState(false);

    useEffect(() => {
        if (!id) return;
        api.getBooking(id)
            .then((r) => setBooking(r.booking))
            .catch((e) => setError(e instanceof ApiError ? e.message : 'Unable to load booking voucher.'));
    }, [id]);

    async function handleCancel() {
        if (!booking) return;
        setBusy(true);
        try {
            const res = await api.cancelBooking(booking.id, 'Cancelled from voucher view');
            setBooking(res.booking);
            setCancelOpen(false);
            await refreshMe();
        } catch (err) {
            setError(err instanceof ApiError ? err.message : 'Cancel failed.');
        } finally {
            setBusy(false);
        }
    }

    return (
        <PortalLayout>
            <div className="no-print mb-4 flex flex-wrap items-center justify-between gap-3">
                <Link to="/bookings" className="text-xs font-bold text-[#1d70d8] hover:underline">← Back to My Bookings</Link>
                {booking && (
                    <div className="flex flex-wrap items-center gap-2">
                        <div className="inline-flex rounded-xl border border-slate-300 bg-white p-0.5 text-xs font-bold dark:border-slate-700 dark:bg-slate-900">
                            <button type="button" onClick={() => setGuestCopy(false)} className={`cursor-pointer rounded-lg px-3 py-1.5 ${!guestCopy ? 'bg-[#1d70d8] text-white' : 'text-slate-600 dark:text-slate-300'}`}>
                                Agent Copy (With ₹)
                            </button>
                            <button type="button" onClick={() => setGuestCopy(true)} className={`cursor-pointer rounded-lg px-3 py-1.5 ${guestCopy ? 'bg-[#1d70d8] text-white' : 'text-slate-600 dark:text-slate-300'}`}>
                                Guest Copy (No Price)
                            </button>
                        </div>
                        <button type="button" onClick={() => window.print()} className="cursor-pointer rounded-xl border border-slate-300 bg-white px-4 py-2 text-xs font-bold text-slate-800 hover:bg-slate-50">
                            🖨 Print Voucher
                        </button>
                        {(booking.status === 'confirmed' || booking.status === 'pending_approval') && (
                            <button type="button" onClick={() => setCancelOpen(true)} className="cursor-pointer rounded-xl bg-rose-600 px-4 py-2 text-xs font-bold text-white hover:bg-rose-700">
                                Cancel Booking
                            </button>
                        )}
                    </div>
                )}
            </div>

            {error && <div className="mb-4 rounded-xl bg-rose-50 px-4 py-3 text-sm text-rose-700">{error}</div>}
            {booking && <VoucherCard booking={booking} agencyName={agency?.agency_name ?? 'Travel Partner'} guestCopy={guestCopy} />}

            <ConfirmDialog
                open={cancelOpen}
                title="Cancel Booking?"
                message={`Cancel booking ${booking?.booking_reference ?? ''}? Rooms will be released back to TripFactory allotment immediately.`}
                confirmLabel="Cancel Booking"
                busy={busy}
                onCancel={() => setCancelOpen(false)}
                onConfirm={handleCancel}
            />
        </PortalLayout>
    );
}
