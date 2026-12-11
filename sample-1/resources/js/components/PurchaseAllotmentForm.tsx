import { useEffect, useMemo, type FormEvent } from 'react';
import { Link, useForm } from '@inertiajs/react';
import { FormInput } from './FormInput';

export interface SupplyRoomOption {
    hotel_id: number;
    hotel_name: string;
    hotel_city: string;
    hotel_country?: string;
    hotel_address?: string;
    star_rating?: number | null;
    featured_image_url?: string | null;
    is_published: boolean;
    active_purchased_rooms?: number;
    active_until?: string | null;
    pending_count?: number;
    room_type_id: number;
    room_type_name: string;
    max_occupancy?: number;
    booking_mode?: 'instant' | 'approval_required';
    total_rooms: number;
    base_price: string;
    currency: string;
}

const isoOffset = (d: number) => new Date(Date.now() + d * 86400000).toISOString().slice(0, 10);

export function PurchaseAllotmentForm({
    options,
    selected,
}: {
    options: SupplyRoomOption[];
    selected?: SupplyRoomOption | null;
}) {
    const first = selected ?? options[0];
    const form = useForm({
        hotel_id: first ? String(first.hotel_id) : '',
        room_type_id: first ? String(first.room_type_id) : '',
        start_date: isoOffset(0),
        end_date: isoOffset(14),
        rooms_per_night: first ? String(Math.min(5, Math.max(1, first.total_rooms))) : '5',
        net_rate: first ? first.base_price : '5000.00',
        b2b_selling_price: first ? (Number(first.base_price) * 1.1).toFixed(2) : '5500.00',
        notes: '',
    });

    useEffect(() => {
        if (!selected) return;
        form.setData({
            ...form.data,
            hotel_id: String(selected.hotel_id),
            room_type_id: String(selected.room_type_id),
            rooms_per_night: String(Math.min(5, Math.max(1, selected.total_rooms))),
            net_rate: selected.base_price,
            b2b_selling_price: (Number(selected.base_price) * 1.1).toFixed(2),
        });
    }, [selected?.room_type_id]);

    const hotels = useMemo(() => {
        const m = new Map<number, SupplyRoomOption>();
        options.forEach((o) => { if (!m.has(o.hotel_id)) m.set(o.hotel_id, o); });
        return Array.from(m.values());
    }, [options]);
    const rooms = useMemo(() => options.filter((o) => String(o.hotel_id) === form.data.hotel_id), [options, form.data.hotel_id]);
    const active = rooms.find((r) => String(r.room_type_id) === form.data.room_type_id) ?? rooms[0];

    const onHotel = (id: string) => {
        const rm = options.find((o) => String(o.hotel_id) === id);
        form.setData({ ...form.data, hotel_id: id, room_type_id: rm ? String(rm.room_type_id) : '', net_rate: rm?.base_price ?? form.data.net_rate, b2b_selling_price: rm ? (Number(rm.base_price) * 1.1).toFixed(2) : form.data.b2b_selling_price, rooms_per_night: rm ? String(Math.min(5, Math.max(1, rm.total_rooms))) : '5' });
    };
    const onRoom = (id: string) => {
        const rm = rooms.find((r) => String(r.room_type_id) === id);
        form.setData({ ...form.data, room_type_id: id, net_rate: rm?.base_price ?? form.data.net_rate, b2b_selling_price: rm ? (Number(rm.base_price) * 1.1).toFixed(2) : form.data.b2b_selling_price });
    };

    const today = isoOffset(0);
    const days = Math.max(1, Math.round((new Date(form.data.end_date).getTime() - new Date(form.data.start_date).getTime()) / 86400000) + 1);
    const totalNet = Number(form.data.net_rate || 0) * Number(form.data.rooms_per_night || 0) * days;
    const totalB2B = Number(form.data.b2b_selling_price || 0) * Number(form.data.rooms_per_night || 0) * days;

    let blockReason: string | null = null;
    if (form.data.start_date && form.data.start_date < today) {
        blockReason = `Cannot purchase past dates (${form.data.start_date}). Please choose today (${today}) or a future start date.`;
    } else if (form.data.start_date && form.data.end_date && form.data.end_date < form.data.start_date) {
        blockReason = 'End date must be on or after the start date.';
    } else if (days > 180) {
        blockReason = `Selected range is ${days} days. Maximum allotment block per purchase is 180 days.`;
    } else if (active && Number(form.data.rooms_per_night) > active.total_rooms) {
        blockReason = `Requested ${form.data.rooms_per_night} rooms/night exceeds "${active.room_type_name}" capacity (${active.total_rooms} total rooms).`;
    } else if (Number(form.data.net_rate) <= 0 || Number(form.data.b2b_selling_price) <= 0) {
        blockReason = 'Both Hotel Net Rate and B2B Selling Price must be greater than ₹0.';
    }

    function submit(e: FormEvent) {
        e.preventDefault();
        form.transform((d) => ({ hotel_id: Number(d.hotel_id), room_type_id: Number(d.room_type_id), start_date: d.start_date, end_date: d.end_date, rooms_per_night: Number(d.rooms_per_night), net_rate: d.net_rate, b2b_selling_price: d.b2b_selling_price, notes: d.notes || null }));
        form.post('/admin/purchases', { preserveScroll: true });
    }

    return (
        <form id="purchase-allotment-form" onSubmit={submit} className="mb-6 rounded-2xl border border-blue-200 bg-white p-5 shadow-xs">
            <div className="flex flex-wrap items-start justify-between gap-3">
                <div>
                    <h2 className="text-base font-extrabold text-[#0f2544]">
                        {active?.is_published ? 'Top-Up or Extend Existing Allotment' : 'Purchase Room Allotment from Hotel'}
                    </h2>
                    <p className="mt-0.5 text-xs text-slate-500">
                        Review the selected hotel below, set your negotiated ₹ net rate and B2B selling price, and lock your room block.
                    </p>
                </div>
                {active && (
                    <Link href={`/hotels/${active.hotel_id}`} className="rounded-xl border border-slate-200 bg-slate-50 px-3 py-1.5 text-xs font-bold text-[#0f2544] hover:bg-blue-50">
                        Inspect Full Hotel Profile →
                    </Link>
                )}
            </div>

            {active && (
                <div className="mt-4 flex flex-wrap items-center gap-4 rounded-xl border border-slate-200 bg-slate-50/80 p-3.5 text-xs">
                    {active.featured_image_url && (
                        <img src={active.featured_image_url} alt={active.hotel_name} className="h-16 w-24 shrink-0 rounded-lg object-cover" />
                    )}
                    <div className="min-w-0 flex-1">
                        <p className="text-sm font-extrabold text-[#0f2544]">
                            {active.hotel_name} · <span className="text-[#1d70d8]">{active.room_type_name}</span>
                        </p>
                        <p className="mt-0.5 text-slate-600">
                            {active.hotel_address ? `${active.hotel_address}, ` : ''}{active.hotel_city}{active.hotel_country ? `, ${active.hotel_country}` : ''}
                            {active.star_rating ? ` · ${active.star_rating}★` : ''}
                        </p>
                        <p className="mt-1 text-slate-500">
                            Hotelier Base Net Rate: <strong className="text-slate-900">₹{Number(active.base_price).toLocaleString('en-IN')}/night</strong> · Total Physical Rooms: <strong>{active.total_rooms}</strong> · Max Occupancy: <strong>{active.max_occupancy ?? 2}</strong>
                        </p>
                    </div>
                </div>
            )}

            {active?.is_published && (
                <div className="mt-3 rounded-xl border border-emerald-200 bg-emerald-50/80 px-4 py-2.5 text-xs font-medium text-emerald-900">
                    ✓ <strong>Already Purchased &amp; Live on Agent Portal</strong> ({active.active_purchased_rooms ?? 0} rooms/night{active.active_until ? ` until ${active.active_until}` : ''}). You do <strong>not</strong> need to buy this room again—only submit below if you want to add extra rooms or extend into new dates.
                </div>
            )}

            <div className="mt-4 grid gap-4 md:grid-cols-3">
                <div>
                    <label className="mb-1 block text-xs font-bold text-slate-600 uppercase">Hotel *</label>
                    <select value={form.data.hotel_id} onChange={(e) => onHotel(e.target.value)} className="w-full rounded-xl border border-slate-300 px-3 py-2 text-sm">
                        {hotels.map((h) => <option key={h.hotel_id} value={h.hotel_id}>{h.hotel_name} ({h.hotel_city})</option>)}
                    </select>
                </div>
                <div>
                    <label className="mb-1 block text-xs font-bold text-slate-600 uppercase">Room Category *</label>
                    <select value={form.data.room_type_id} onChange={(e) => onRoom(e.target.value)} className="w-full rounded-xl border border-slate-300 px-3 py-2 text-sm">
                        {rooms.map((r) => (
                            <option key={r.room_type_id} value={r.room_type_id}>
                                {r.is_published ? '✓ [Live] ' : '○ [Not Bought] '}
                                {r.booking_mode === 'approval_required' ? '🕒 ' : '⚡ '}
                                {r.room_type_name} (Max {r.total_rooms} · ₹{Number(r.base_price).toLocaleString('en-IN')})
                            </option>
                        ))}
                    </select>
                </div>
                <FormInput label={`Rooms/Night * (Max ${active?.total_rooms ?? 0})`} type="number" min={1} max={active?.total_rooms ?? 100} required value={form.data.rooms_per_night} onChange={(e) => form.setData('rooms_per_night', e.target.value)} error={form.errors.rooms_per_night} />
                <FormInput label="From Date *" type="date" min={today} required value={form.data.start_date} onChange={(e) => form.setData({ ...form.data, start_date: e.target.value, end_date: form.data.end_date < e.target.value ? e.target.value : form.data.end_date })} error={form.errors.start_date} />
                <FormInput label="To Date *" type="date" min={form.data.start_date || today} required value={form.data.end_date} onChange={(e) => form.setData('end_date', e.target.value)} error={form.errors.end_date} />
                <FormInput label="Hotel Net Rate (₹) *" required value={form.data.net_rate} onChange={(e) => form.setData('net_rate', e.target.value)} error={form.errors.net_rate} />
                <FormInput label="B2B Selling Price (₹) *" required value={form.data.b2b_selling_price} onChange={(e) => form.setData('b2b_selling_price', e.target.value)} error={form.errors.b2b_selling_price} />
                <div className="md:col-span-2"><FormInput label="Contract Notes" value={form.data.notes} onChange={(e) => form.setData('notes', e.target.value)} /></div>
            </div>
            {blockReason && (
                <div className="mt-4 rounded-xl border border-rose-200 bg-rose-50 px-4 py-2.5 text-xs font-semibold text-rose-700">
                    ⚠ <strong>Why you can&apos;t purchase:</strong> {blockReason}
                </div>
            )}

            <div className="mt-4 flex flex-wrap items-center justify-between gap-3 rounded-xl bg-blue-50/70 px-4 py-3 text-xs">
                <div className="flex flex-wrap gap-4">
                    <span>Block: <strong>{days}d × {form.data.rooms_per_night || 0} rms</strong></span>
                    <span>Cost: <strong>₹{totalNet.toLocaleString('en-IN')}</strong></span>
                    <span>B2B: <strong className="text-[#1d70d8]">₹{totalB2B.toLocaleString('en-IN')}</strong></span>
                    <span>Margin: <strong className="text-emerald-700">+₹{Math.max(0, totalB2B - totalNet).toLocaleString('en-IN')}</strong></span>
                </div>
                <button type="submit" disabled={form.processing || Boolean(blockReason)} className={`cursor-pointer rounded-xl px-5 py-2.5 text-xs font-bold text-white disabled:cursor-not-allowed disabled:opacity-50 ${active?.booking_mode === 'approval_required' ? 'bg-amber-600 hover:bg-amber-700' : 'bg-[#1d70d8] hover:brightness-110'}`}>
                    {form.processing
                        ? 'Submitting...'
                        : active?.booking_mode === 'approval_required'
                          ? '🕒 Request Hotelier Approval'
                          : active?.is_published
                            ? '+ Add Extra Rooms / Extend Dates'
                            : '⚡ Purchase & Publish to Agent Portal'}
                </button>
            </div>
        </form>
    );
}
