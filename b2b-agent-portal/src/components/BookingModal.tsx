import { useState, type FormEvent } from 'react';
import { createPortal } from 'react-dom';
import { useNavigate } from 'react-router-dom';
import { api, ApiError } from '../lib/api';
import { useAuth } from '../context/AuthContext';
import type { HotelSearchItem, RoomStayQuote, SearchMeta } from '../types/api';

interface Props {
    hotel: HotelSearchItem;
    quote: RoomStayQuote;
    search: SearchMeta;
    onClose: () => void;
}

export function BookingModal({ hotel, quote, search, onClose }: Props) {
    const navigate = useNavigate();
    const { refreshMe } = useAuth();
    const [guestName, setGuestName] = useState('');
    const [guestEmail, setGuestEmail] = useState('');
    const [guestPhone, setGuestPhone] = useState('');
    const [specialRequests, setSpecialRequests] = useState('');
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState<string | null>(null);

    async function handleBook(e: FormEvent) {
        e.preventDefault();
        setError(null);
        setBusy(true);
        try {
            const res = await api.createBooking({
                hotel_id: hotel.id,
                room_type_id: quote.room_type_id,
                check_in: search.check_in,
                check_out: search.check_out,
                rooms_count: search.rooms,
                guests_count: search.guests,
                guest_name: guestName,
                guest_email: guestEmail,
                guest_phone: guestPhone,
                special_requests: specialRequests || undefined,
            });
            await refreshMe();
            navigate(`/bookings/${res.booking.id}`);
        } catch (err) {
            setError(err instanceof ApiError ? err.message : 'Failed to complete booking.');
        } finally {
            setBusy(false);
        }
    }

    if (typeof document === 'undefined') return null;

    return createPortal(
        <div className="fixed inset-0 z-[100] flex items-center justify-center bg-slate-950/60 p-4 backdrop-blur-xs" onClick={onClose}>
            <div className="tf-surface max-h-[92vh] w-full max-w-xl overflow-y-auto rounded-2xl border border-slate-200 bg-white p-6 shadow-2xl" onClick={(e) => e.stopPropagation()}>
                <div className="flex items-start justify-between gap-3 border-b border-slate-200 pb-3">
                    <div>
                        <p className="text-xs font-bold text-[#1d70d8] uppercase">Confirm B2B Booking</p>
                        <h3 className="text-lg font-extrabold">{hotel.name} — {quote.name}</h3>
                        <p className="tf-muted text-xs text-slate-500">{search.check_in} → {search.check_out} ({search.nights}N · {search.rooms} rm · {search.guests} guests)</p>
                    </div>
                    <button type="button" onClick={onClose} className="cursor-pointer rounded-lg p-1 text-slate-400">✕</button>
                </div>

                <div className="mt-4 rounded-xl bg-blue-50/70 p-3.5 text-xs dark:bg-blue-950/35">
                    <div className="flex justify-between font-bold">
                        <span>Nightly B2B Breakdown</span>
                        <span className="text-emerald-700">{quote.remaining_allotment} left</span>
                    </div>
                    <div className="mt-1.5 space-y-1">
                        {quote.nights.map((n) => (
                            <div key={n.date} className="flex justify-between">
                                <span className="font-mono">{n.date}</span>
                                <span>₹{Number(n.b2b_rate).toLocaleString('en-IN')} × {search.rooms}</span>
                            </div>
                        ))}
                    </div>
                    <div className="mt-2 flex justify-between border-t border-blue-200 pt-2 text-sm font-extrabold">
                        <span>Total Payable</span>
                        <span className="text-[#1d70d8]">₹{Number(quote.total_b2b_price).toLocaleString('en-IN', { minimumFractionDigits: 2 })}</span>
                    </div>
                </div>

                {error && <div className="mt-3 rounded-xl bg-rose-50 px-3 py-2 text-xs font-medium text-rose-700">{error}</div>}

                <form onSubmit={handleBook} className="mt-4 space-y-3">
                    <input type="text" required placeholder="Lead Guest Full Name *" value={guestName} onChange={(e) => setGuestName(e.target.value)} className="tf-input w-full rounded-xl border border-slate-300 px-3 py-2.5 text-sm" />
                    <div className="grid gap-3 sm:grid-cols-2">
                        <input type="email" required placeholder="Guest Email *" value={guestEmail} onChange={(e) => setGuestEmail(e.target.value)} className="tf-input w-full rounded-xl border border-slate-300 px-3 py-2.5 text-sm" />
                        <input type="tel" required placeholder="Guest Phone *" value={guestPhone} onChange={(e) => setGuestPhone(e.target.value)} className="tf-input w-full rounded-xl border border-slate-300 px-3 py-2.5 text-sm" />
                    </div>
                    <textarea rows={2} placeholder="Special Requests (optional)" value={specialRequests} onChange={(e) => setSpecialRequests(e.target.value)} className="tf-input w-full rounded-xl border border-slate-300 px-3 py-2 text-sm" />
                    <div className="flex justify-end gap-2.5 pt-2">
                        <button type="button" onClick={onClose} className="cursor-pointer rounded-xl border border-slate-300 px-4 py-2 text-sm font-semibold">Cancel</button>
                        <button type="submit" disabled={busy} className="cursor-pointer rounded-xl bg-[#1d70d8] px-5 py-2 text-sm font-bold text-white disabled:opacity-60">
                            {busy ? 'Locking Allotment...' : 'Confirm & Issue Voucher'}
                        </button>
                    </div>
                </form>
            </div>
        </div>,
        document.body,
    );
}
