import type { FormEvent } from 'react';
import { useBrand } from '../context/BrandContext';

interface Props {
    q: string;
    checkIn: string;
    checkOut: string;
    rooms: number;
    guests: number;
    onQ: (v: string) => void;
    onCheckIn: (v: string) => void;
    onCheckOut: (v: string) => void;
    onRooms: (v: number) => void;
    onGuests: (v: number) => void;
    onSubmit: (e: FormEvent) => void;
}

export function SearchHeroBar({ q, checkIn, checkOut, rooms, guests, onQ, onCheckIn, onCheckOut, onRooms, onGuests, onSubmit }: Props) {
    const brand = useBrand();
    const today = new Date().toISOString().slice(0, 10);
    return (
        <section className="rounded-2xl bg-gradient-to-r from-[#0f2544] via-[#13325f] to-[#1d70d8] p-5 text-white shadow-lg">
            <h1 className="text-xl font-extrabold">Search {brand.brand_name} Pre-Purchased Room Allotment</h1>
            <p className="mb-3 text-xs text-blue-100/85">Real-time B2B agent rates with instant confirmation from {brand.brand_name} inventory.</p>
            <form onSubmit={onSubmit} className="grid gap-3 md:grid-cols-6">
                <input type="text" value={q} onChange={(e) => onQ(e.target.value)} placeholder="Hotel, city, destination..." className="rounded-xl bg-white px-3.5 py-2.5 text-sm text-slate-900 md:col-span-2" />
                <input type="date" min={today} value={checkIn} onChange={(e) => onCheckIn(e.target.value)} className="rounded-xl bg-white px-3 py-2.5 text-sm text-slate-900" />
                <input type="date" min={checkIn || today} value={checkOut} onChange={(e) => onCheckOut(e.target.value)} className="rounded-xl bg-white px-3 py-2.5 text-sm text-slate-900" />
                <div className="flex gap-2">
                    <select value={rooms} onChange={(e) => onRooms(Number(e.target.value))} className="w-1/2 rounded-xl bg-white px-2 py-2.5 text-sm font-semibold text-slate-900">
                        {[1, 2, 3, 4, 5].map((n) => <option key={n} value={n}>{n} Rm</option>)}
                    </select>
                    <select value={guests} onChange={(e) => onGuests(Number(e.target.value))} className="w-1/2 rounded-xl bg-white px-2 py-2.5 text-sm font-semibold text-slate-900">
                        {[1, 2, 3, 4, 6, 8].map((n) => <option key={n} value={n}>{n} Gst</option>)}
                    </select>
                </div>
                <button type="submit" className="cursor-pointer rounded-xl bg-amber-400 px-4 py-2.5 text-sm font-extrabold text-slate-950 hover:bg-amber-300">
                    Check Live Rates
                </button>
            </form>
        </section>
    );
}
