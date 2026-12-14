import { useEffect, useState, type FormEvent } from 'react';
import { Link, useParams, useSearchParams } from 'react-router-dom';
import { api, ApiError } from '../lib/api';
import { PortalLayout } from '../components/PortalLayout';
import { BookingModal } from '../components/BookingModal';
import { RoomQuoteCard } from '../components/RoomQuoteCard';
import { HotelOverviewCard } from '../components/HotelOverviewCard';
import { AvailabilityCalendar } from '../components/AvailabilityCalendar';
import type { HotelDetailResponse, RoomStayQuote } from '../types/api';

export function HotelDetailPage() {
    const { id } = useParams();
    const [sp, setSp] = useSearchParams();
    const [checkIn, setCheckIn] = useState(sp.get('check_in') || '');
    const [checkOut, setCheckOut] = useState(sp.get('check_out') || '');
    const [rooms, setRooms] = useState(Number(sp.get('rooms') || 1));
    const [guests, setGuests] = useState(Number(sp.get('guests') || 2));

    const [data, setData] = useState<HotelDetailResponse | null>(null);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState<string | null>(null);
    const [selectedQuote, setSelectedQuote] = useState<RoomStayQuote | null>(null);

    async function load(ci = checkIn, co = checkOut, rm = rooms, gst = guests) {
        if (!id) return;
        setLoading(true);
        setError(null);
        try {
            const res = await api.hotelDetail(id, { check_in: ci || undefined, check_out: co || undefined, rooms: rm, guests: gst });
            setData(res);
            setCheckIn(res.search.check_in);
            setCheckOut(res.search.check_out);
        } catch (err) {
            setError(err instanceof ApiError ? err.message : 'Failed to load property.');
        } finally {
            setLoading(false);
        }
    }

    useEffect(() => { void load(); }, [id]);

    const today = new Date().toISOString().slice(0, 10);
    const dateWarning =
        checkIn && checkIn < today
            ? `Check-in date (${checkIn}) is in the past. Please pick today (${today}) or a future date.`
            : checkIn && checkOut && checkOut <= checkIn
              ? 'Check-out date must be at least 1 night after check-in.'
              : null;

    function recheck(e: FormEvent) {
        e.preventDefault();
        if (dateWarning) {
            setError(dateWarning);
            return;
        }
        setSp({ check_in: checkIn, check_out: checkOut, rooms: String(rooms), guests: String(guests) });
        void load(checkIn, checkOut, rooms, guests);
    }

    return (
        <PortalLayout>
            <Link to="/" className="mb-4 inline-flex items-center gap-1 text-xs font-bold text-[#1d70d8] hover:underline">
                ← Back to Hotel Search
            </Link>
            {error && <div className="mb-4 rounded-xl bg-rose-50 px-4 py-3 text-sm text-rose-700">{error}</div>}
            {loading && !data && <div className="tf-surface rounded-2xl border p-12 text-center text-sm font-semibold">Loading live allotment...</div>}

            {data && (
                <div className="space-y-6">
                    <HotelOverviewCard data={data} />

                    <form onSubmit={recheck} className="tf-surface grid gap-3 rounded-2xl border border-slate-200 bg-white p-4 shadow-xs sm:grid-cols-5">
                        <input type="date" min={today} value={checkIn} onChange={(e) => setCheckIn(e.target.value)} className="tf-input rounded-xl border border-slate-300 px-3 py-2 text-sm" />
                        <input type="date" min={checkIn || today} value={checkOut} onChange={(e) => setCheckOut(e.target.value)} className="tf-input rounded-xl border border-slate-300 px-3 py-2 text-sm" />
                        <select value={rooms} onChange={(e) => setRooms(Number(e.target.value))} className="tf-input rounded-xl border border-slate-300 px-3 py-2 text-sm font-semibold">
                            {[1, 2, 3, 4, 5].map((n) => <option key={n} value={n}>{n} Room(s)</option>)}
                        </select>
                        <select value={guests} onChange={(e) => setGuests(Number(e.target.value))} className="tf-input rounded-xl border border-slate-300 px-3 py-2 text-sm font-semibold">
                            {[1, 2, 3, 4, 6, 8].map((n) => <option key={n} value={n}>{n} Guest(s)</option>)}
                        </select>
                        <button type="submit" className="cursor-pointer rounded-xl bg-[#1d70d8] px-4 py-2 text-sm font-bold text-white hover:brightness-110">Update Dates</button>
                    </form>
                    {dateWarning && (
                        <div className="rounded-xl border border-rose-200 bg-rose-50 px-4 py-2.5 text-xs font-semibold text-rose-700">
                            ⚠ <strong>Why you can&apos;t book these dates:</strong> {dateWarning}
                        </div>
                    )}

                    <AvailabilityCalendar
                        hotelId={data.hotel.id}
                        roomQuotes={data.room_quotes}
                        checkIn={checkIn}
                        checkOut={checkOut}
                        onSelectRange={(ci, co) => {
                            setCheckIn(ci);
                            setCheckOut(co);
                            setSp({ check_in: ci, check_out: co, rooms: String(rooms), guests: String(guests) });
                            void load(ci, co, rooms, guests);
                        }}
                    />

                    <section className="space-y-4">
                        <h2 className="text-lg font-extrabold">Room Categories ({data.search.nights} Night{data.search.nights > 1 ? 's' : ''})</h2>
                        {data.room_quotes.map((qt) => <RoomQuoteCard key={qt.room_type_id} quote={qt} onBook={setSelectedQuote} />)}
                    </section>
                </div>
            )}

            {data && selectedQuote && (
                <BookingModal hotel={data.hotel} quote={selectedQuote} search={data.search} onClose={() => setSelectedQuote(null)} />
            )}
        </PortalLayout>
    );
}
