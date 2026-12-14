import { useEffect, useState } from 'react';
import { api } from '../lib/api';
import type { AvailabilityCalendarResponse, RoomStayQuote } from '../types/api';

interface Props {
    hotelId: number;
    roomQuotes: RoomStayQuote[];
    checkIn: string;
    checkOut: string;
    onSelectRange: (ci: string, co: string) => void;
}

const WEEKDAYS = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];

function shiftMonth(ym: string, delta: number) {
    const [y, m] = ym.split('-').map(Number);
    const d = new Date(Date.UTC(y, m - 1 + delta, 1));
    return `${d.getUTCFullYear()}-${String(d.getUTCMonth() + 1).padStart(2, '0')}`;
}

export function AvailabilityCalendar({ hotelId, roomQuotes, checkIn, checkOut, onSelectRange }: Props) {
    const [rtId, setRtId] = useState<number>(roomQuotes[0]?.room_type_id ?? 0);
    const [month, setMonth] = useState<string>(() => (checkIn || new Date().toISOString().slice(0, 10)).slice(0, 7));
    const [cal, setCal] = useState<AvailabilityCalendarResponse | null>(null);
    const [draftStart, setDraftStart] = useState<string | null>(null);

    useEffect(() => { if (!rtId && roomQuotes[0]) setRtId(roomQuotes[0].room_type_id); }, [roomQuotes, rtId]);
    useEffect(() => {
        if (!hotelId || !rtId) return;
        api.availabilityCalendar(hotelId, { room_type_id: rtId, month }).then(setCal).catch(() => null);
    }, [hotelId, rtId, month]);

    function clickDay(dateStr: string, disabled: boolean) {
        if (disabled) return;
        if (!draftStart || dateStr <= draftStart) { setDraftStart(dateStr); return; }
        onSelectRange(draftStart, dateStr);
        setDraftStart(null);
    }

    const padStart = cal?.days[0]?.weekday ?? 0;

    return (
        <section className="tf-surface rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
            <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
                <div>
                    <h2 className="text-base font-extrabold">Live Room Availability Calendar</h2>
                    <p className="tf-muted text-xs text-slate-500">
                        {draftStart ? `Check-in: ${draftStart} — click a later date for Check-out.` : 'See available vs sold-out dates & click to pick stay.'}
                    </p>
                </div>
                <div className="flex items-center gap-2">
                    <button type="button" onClick={() => setMonth((m) => shiftMonth(m, -1))} className="cursor-pointer rounded-lg border border-slate-300 px-2.5 py-1 text-xs font-bold">← Prev</button>
                    <span className="min-w-28 text-center text-sm font-extrabold">{cal?.month_label ?? month}</span>
                    <button type="button" onClick={() => setMonth((m) => shiftMonth(m, 1))} className="cursor-pointer rounded-lg border border-slate-300 px-2.5 py-1 text-xs font-bold">Next →</button>
                </div>
            </div>

            <div className="mb-3 flex flex-wrap gap-2">
                {roomQuotes.map((q) => (
                    <button key={q.room_type_id} type="button" onClick={() => setRtId(q.room_type_id)} className={`cursor-pointer rounded-xl px-3 py-1.5 text-xs font-bold ${rtId === q.room_type_id ? 'bg-[#0f2544] text-white' : 'border border-slate-300 text-slate-700'}`}>
                        {q.name}
                    </button>
                ))}
            </div>

            <div className="mb-3 flex flex-wrap gap-3 text-[11px] font-semibold text-slate-500">
                <span>🟢 Available</span><span>🟡 Low (1–2)</span><span>🔴 Sold Out</span><span>⬛ Closed</span><span>🔵 Selected</span>
            </div>

            <div className="grid grid-cols-7 gap-1.5 text-center text-[11px] font-bold text-slate-500 uppercase">
                {WEEKDAYS.map((w) => <div key={w} className="py-1">{w}</div>)}
            </div>

            <div className="mt-1 grid grid-cols-7 gap-1.5">
                {Array.from({ length: padStart }).map((_, i) => <div key={`p-${i}`} className="h-20 rounded-xl bg-slate-50/40" />)}
                {cal?.days.map((d) => {
                    const inSel = Boolean(checkIn && checkOut && d.date >= checkIn && d.date < checkOut);
                    const disabled = d.is_past || d.status === 'closed' || d.status === 'sold_out';
                    const cls = inSel || draftStart === d.date
                        ? 'border-[#1d70d8] bg-[#1d70d8] text-white'
                        : d.is_past ? 'border-slate-200 bg-slate-100/70 text-slate-400'
                        : d.status === 'closed' ? 'border-slate-300 bg-slate-200/80 text-slate-600'
                        : d.status === 'sold_out' ? 'border-rose-200 bg-rose-50 text-rose-800'
                        : d.status === 'low' ? 'border-amber-200 bg-amber-50 text-amber-950'
                        : 'border-emerald-200 bg-emerald-50/75 text-emerald-950 hover:border-emerald-500';

                    return (
                        <button key={d.date} type="button" disabled={disabled} onClick={() => clickDay(d.date, disabled)} className={`flex h-20 flex-col justify-between rounded-xl border p-2 text-left transition ${cls} ${disabled ? 'cursor-not-allowed opacity-70' : 'cursor-pointer'}`}>
                            <span className="text-xs font-extrabold">{d.day}</span>
                            <div>
                                <p className="truncate font-mono text-[11px] font-bold">₹{Number(d.b2b_rate).toLocaleString('en-IN')}</p>
                                <p className="truncate text-[10px] font-semibold">{d.status === 'closed' ? 'Closed' : d.status === 'sold_out' ? 'Sold Out' : `${d.remaining_allotment} left`}</p>
                            </div>
                        </button>
                    );
                })}
            </div>
        </section>
    );
}
