import { Link } from '@inertiajs/react';
import type { SupplyRoomOption } from './PurchaseAllotmentForm';

export function SupplyRoomCard({
    opt,
    isSelected,
    onSelect,
}: {
    opt: SupplyRoomOption;
    isSelected: boolean;
    onSelect: (opt: SupplyRoomOption) => void;
}) {
    const statusLabel = opt.is_published
        ? '✓ Live'
        : opt.pending_count && opt.pending_count > 0
          ? 'Pending'
          : 'Not Bought';
    const statusCls = opt.is_published
        ? 'bg-emerald-100 text-emerald-800'
        : opt.pending_count && opt.pending_count > 0
          ? 'bg-amber-100 text-amber-800'
          : 'bg-slate-100 text-slate-700';

    return (
        <div
            className={`flex flex-col justify-between overflow-hidden rounded-2xl border bg-white transition ${
                isSelected ? 'border-[#1d70d8] ring-2 ring-[#1d70d8]/25' : 'border-slate-200 hover:border-blue-300'
            }`}
        >
            <div>
                {opt.featured_image_url ? (
                    <div className="h-32 w-full overflow-hidden bg-slate-100">
                        <img src={opt.featured_image_url} alt={opt.hotel_name} className="h-full w-full object-cover" />
                    </div>
                ) : (
                    <div className="h-2 bg-gradient-to-r from-[#0f2544] to-[#1d70d8]" />
                )}
                <div className="p-4">
                    <div className="flex items-start justify-between gap-2">
                        <div className="min-w-0">
                            <h3 className="truncate text-sm font-extrabold text-[#0f2544]">{opt.hotel_name}</h3>
                            <p className="truncate text-xs text-slate-500">
                                {opt.hotel_city}
                                {opt.hotel_country ? `, ${opt.hotel_country}` : ''}
                                {opt.star_rating ? ` · ${opt.star_rating}★` : ''}
                            </p>
                            {opt.hotel_address && <p className="mt-0.5 truncate text-[11px] text-slate-400">{opt.hotel_address}</p>}
                        </div>
                        <span className={`shrink-0 rounded-full px-2 py-0.5 text-[10px] font-bold uppercase ${statusCls}`}>
                            {statusLabel}
                        </span>
                    </div>

                    <div className="mt-3 rounded-xl bg-slate-50 p-2.5 text-xs">
                        <div className="flex items-center justify-between gap-2">
                            <span className="font-bold text-slate-800">{opt.room_type_name}</span>
                            <span className="font-extrabold text-[#1d70d8]">₹{Number(opt.base_price).toLocaleString('en-IN')}/N</span>
                        </div>
                        <p className="mt-1 text-[11px] text-slate-500">
                            {opt.total_rooms} total rms · Max {opt.max_occupancy ?? 2} guests ·{' '}
                            {opt.booking_mode === 'approval_required' ? '🕒 Needs Approval' : '⚡ Instant'}
                        </p>
                        {opt.is_published && (
                            <p className="mt-1.5 font-semibold text-emerald-700">
                                ✓ Already purchased: {opt.active_purchased_rooms ?? 0} rms/night
                                {opt.active_until ? ` (until ${opt.active_until})` : ''}
                            </p>
                        )}
                    </div>
                </div>
            </div>

            <div className="flex items-center justify-between gap-2 border-t border-slate-100 px-4 py-3">
                <Link href={`/hotels/${opt.hotel_id}`} className="text-xs font-bold text-slate-600 hover:text-[#1d70d8] hover:underline">
                    Inspect Hotel →
                </Link>
                <button
                    type="button"
                    onClick={() => onSelect(opt)}
                    className={`cursor-pointer rounded-xl px-3.5 py-1.5 text-xs font-bold transition ${
                        opt.is_published
                            ? 'border border-emerald-300 bg-emerald-50 text-emerald-800 hover:bg-emerald-100'
                            : 'bg-[#1d70d8] text-white hover:brightness-110'
                    }`}
                >
                    {opt.is_published ? '+ Top-Up / Extend' : 'Buy Allotment'}
                </button>
            </div>
        </div>
    );
}
