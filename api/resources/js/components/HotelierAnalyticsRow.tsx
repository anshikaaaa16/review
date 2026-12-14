import type { Hotel } from '../types/models';

export interface HotelSummary {
    hotel_id: number;
    room_types: number;
    total_rooms: number;
    total_allotment: number;
    min_price: string | null;
    currency: string | null;
}

const COLORS = ['#1d70d8', '#0ea5e9', '#10b981', '#f59e0b', '#6366f1'];

export function HotelierAnalyticsRow({
    hotels,
    hotelSummaries,
    totalRooms,
    totalAllotment,
    roomTypes,
}: {
    hotels: Hotel[];
    hotelSummaries: Record<string, HotelSummary>;
    totalRooms: number;
    totalAllotment: number;
    roomTypes: number;
}) {
    const pct = totalRooms > 0 ? Math.round((totalAllotment / totalRooms) * 100) : 0;
    const rem = Math.max(0, totalRooms - totalAllotment);
    const remPct = Math.max(0, 100 - pct);

    const rows = hotels.map((h) => {
        const s = hotelSummaries[String(h.id)];
        const rooms = s?.total_rooms ?? 0;
        const allot = s?.total_allotment ?? 0;
        return {
            id: h.id,
            name: h.name,
            city: h.city,
            rooms,
            allot,
            share: rooms > 0 ? Math.round((allot / rooms) * 100) : 0,
        };
    });
    const maxR = Math.max(...rows.map((r) => r.rooms), 1);

    return (
        <div className="grid grid-cols-1 gap-5 lg:grid-cols-12">
            <div className="rounded-2xl border border-slate-200/80 bg-white p-5 shadow-xs lg:col-span-4">
                <div className="flex items-center justify-between">
                    <div>
                        <h2 className="text-sm font-bold text-[#0f2544]">Property Allotment Share</h2>
                        <p className="text-xs text-slate-500">B2B allocation ratio per property</p>
                    </div>
                    <span className="rounded-lg border border-slate-200 bg-slate-50 px-2.5 py-1 text-[11px] font-semibold text-slate-600">
                        Live
                    </span>
                </div>
                <div className="mt-5 space-y-4">
                    {rows.length === 0 ? (
                        <p className="text-xs text-slate-400">Add a property to view allotment share.</p>
                    ) : (
                        rows.slice(0, 5).map((r, i) => (
                            <div key={r.id}>
                                <div className="flex justify-between text-xs">
                                    <span className="truncate font-semibold text-slate-700">{r.name}</span>
                                    <span className="ml-2 font-bold text-[#0f2544] tabular-nums">{r.share}%</span>
                                </div>
                                <div className="mt-1.5 h-2 w-full overflow-hidden rounded-full bg-slate-100">
                                    <div style={{ width: `${r.share}%`, backgroundColor: COLORS[i % COLORS.length] }} className="h-full rounded-full" />
                                </div>
                            </div>
                        ))
                    )}
                </div>
            </div>
            <div className="rounded-2xl border border-slate-200/80 bg-white p-5 shadow-xs lg:col-span-4">
                <h2 className="text-sm font-bold text-[#0f2544]">Room Capacity &amp; Allotment</h2>
                <p className="text-xs text-slate-500">Physical rooms vs B2B allotment by property</p>
                <div className="mt-4 grid grid-cols-3 gap-2 border-b border-slate-100 pb-4">
                    <div>
                        <p className="text-[11px] text-slate-400">Rooms</p>
                        <p className="text-lg font-extrabold text-[#0f2544] tabular-nums">{totalRooms}</p>
                    </div>
                    <div>
                        <p className="text-[11px] text-slate-400">Allotted</p>
                        <p className="text-lg font-extrabold text-[#1d70d8] tabular-nums">{totalAllotment}</p>
                    </div>
                    <div>
                        <p className="text-[11px] text-slate-400">Categories</p>
                        <p className="text-lg font-extrabold text-emerald-600 tabular-nums">{roomTypes}</p>
                    </div>
                </div>
                <div className="mt-4 flex h-36 items-end justify-around gap-3 pt-2">
                    {rows.length === 0 ? (
                        <p className="self-center text-xs text-slate-400">No room capacity data yet.</p>
                    ) : (
                        rows.slice(0, 6).map((r) => (
                            <div key={r.id} className="flex h-full min-w-0 flex-1 flex-col items-center justify-end gap-1.5">
                                <div className="flex h-28 w-full items-end justify-center gap-1">
                                    <span style={{ height: `${Math.max(12, Math.round((r.rooms / maxR) * 100))}%` }} className="w-3.5 rounded-t bg-[#bfdbfe]" />
                                    <span style={{ height: `${Math.max(8, Math.round((r.allot / maxR) * 100))}%` }} className="w-3.5 rounded-t bg-[#1d70d8]" />
                                </div>
                                <span className="max-w-full truncate text-[10px] font-medium text-slate-500">{r.city}</span>
                            </div>
                        ))
                    )}
                </div>
            </div>

            <div className="rounded-2xl border border-slate-200/80 bg-white p-5 shadow-xs lg:col-span-4">
                <h2 className="text-sm font-bold text-[#0f2544]">Inventory Distribution</h2>
                <p className="text-xs text-slate-500">B2B channel vs direct capacity</p>
                <div className="mt-5 flex flex-col items-center">
                    <div className="flex h-36 w-36 items-center justify-center rounded-full" style={{ background: `conic-gradient(#1d70d8 0% ${pct}%, #6cb4ff ${pct}% 100%)` }}>
                        <div className="flex h-24 w-24 flex-col items-center justify-center rounded-full bg-white text-center shadow-inner">
                            <span className="text-xl font-extrabold text-[#0f2544] tabular-nums">{pct}%</span>
                            <span className="text-[10px] font-semibold text-slate-400 uppercase">B2B Share</span>
                        </div>
                    </div>
                    <div className="mt-5 grid w-full grid-cols-2 gap-3 text-xs">
                        <div className="rounded-xl bg-blue-50/70 p-2.5">
                            <span className="font-semibold text-slate-600">B2B Allotted</span>
                            <p className="mt-1 text-sm font-extrabold text-[#0f2544] tabular-nums">{totalAllotment} ({pct}%)</p>
                        </div>
                        <div className="rounded-xl bg-slate-50 p-2.5">
                            <span className="font-semibold text-slate-600">Direct</span>
                            <p className="mt-1 text-sm font-extrabold text-[#0f2544] tabular-nums">{rem} ({remPct}%)</p>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    );
}
