import { useMemo, useState } from 'react';
import type { RoomInventory, RoomType } from '../types/models';

interface Props {
    roomType: RoomType;
    inventories: RoomInventory[];
    selectedDate: string | null;
    canManage: boolean;
    onSelectDate: (isoDate: string, entry: RoomInventory | null) => void;
}

const WEEKDAYS = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];
const pad2 = (n: number) => String(n).padStart(2, '0');

export function AvailabilityCalendar({ roomType, inventories, selectedDate, canManage, onSelectDate }: Props) {
    const [cursor, setCursor] = useState(() => {
        const now = new Date();
        return new Date(now.getFullYear(), now.getMonth(), 1);
    });

    const byDate = useMemo(() => {
        const map = new Map<string, RoomInventory>();
        inventories.forEach((inv) => map.set(inv.date.slice(0, 10), inv));
        return map;
    }, [inventories]);

    const year = cursor.getFullYear();
    const month = cursor.getMonth();
    const firstWeekday = new Date(year, month, 1).getDay();
    const daysInMonth = new Date(year, month + 1, 0).getDate();
    const monthLabel = cursor.toLocaleString('en-US', { month: 'long', year: 'numeric' });
    const todayIso = new Date().toISOString().slice(0, 10);

    const cells: Array<{ iso: string; day: number } | null> = [
        ...Array<null>(firstWeekday).fill(null),
        ...Array.from({ length: daysInMonth }, (_, i) => ({ iso: `${year}-${pad2(month + 1)}-${pad2(i + 1)}`, day: i + 1 })),
    ];

    return (
        <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs sm:p-5">
            <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
                <div>
                    <h3 className="text-sm font-extrabold text-[#0f2544]">Room Availability Calendar — {roomType.name}</h3>
                    <p className="text-xs text-slate-500">{canManage ? 'Click any date to pre-fill rate, allotment, or stop-sell.' : 'Live allotment & booked status.'}</p>
                </div>
                <div className="flex items-center gap-2">
                    <button type="button" onClick={() => setCursor(new Date(year, month - 1, 1))} className="cursor-pointer rounded-lg border border-slate-200 px-2.5 py-1 text-xs font-bold">← Prev</button>
                    <span className="min-w-28 text-center text-sm font-extrabold text-[#0f2544]">{monthLabel}</span>
                    <button type="button" onClick={() => setCursor(new Date(year, month + 1, 1))} className="cursor-pointer rounded-lg border border-slate-200 px-2.5 py-1 text-xs font-bold">Next →</button>
                </div>
            </div>

            <div className="mb-3 flex flex-wrap gap-3 text-[11px] font-semibold text-slate-600">
                <span>🟢 Available</span><span>🟡 Low (1–2)</span><span>🔴 Sold Out</span><span>⬛ Closed</span><span>🔵 Default Rate</span>
            </div>

            <div className="grid grid-cols-7 gap-1.5 text-center text-[11px] font-bold text-slate-500 uppercase">
                {WEEKDAYS.map((w) => <div key={w} className="py-1">{w}</div>)}
            </div>

            <div className="mt-1 grid grid-cols-7 gap-1.5">
                {cells.map((cell, idx) => {
                    if (!cell) return <div key={`e-${idx}`} className="h-20 rounded-xl bg-slate-50/50" />;
                    const entry = byDate.get(cell.iso) ?? null;
                    const allot = entry ? entry.platform_allotment : roomType.default_platform_allotment;
                    const booked = entry?.booked_allotment ?? 0;
                    const closed = entry?.is_closed ?? false;
                    const left = closed ? 0 : Math.max(allot - booked, 0);
                    const price = entry ? entry.price : roomType.base_price;

                    const tone = closed
                        ? 'border-slate-300 bg-slate-200/80 text-slate-700'
                        : left === 0
                          ? 'border-rose-200 bg-rose-50 text-rose-900'
                          : left <= 2
                            ? 'border-amber-200 bg-amber-50 text-amber-950'
                            : !entry
                              ? 'border-dashed border-blue-200 bg-blue-50/35 text-slate-800'
                              : 'border-emerald-200 bg-emerald-50/70 text-emerald-950';

                    return (
                        <button
                            key={cell.iso}
                            type="button"
                            onClick={() => onSelectDate(cell.iso, entry)}
                            className={`flex h-20 flex-col justify-between rounded-xl border p-2 text-left transition ${tone} ${canManage ? 'cursor-pointer hover:border-[#1d70d8]' : 'cursor-default'} ${selectedDate === cell.iso ? 'ring-2 ring-[#1d70d8]' : ''}`}
                        >
                            <div className="flex items-center justify-between">
                                <span className={`text-xs font-extrabold ${cell.iso === todayIso ? 'rounded bg-[#1d70d8] px-1.5 text-white' : ''}`}>{cell.day}</span>
                                {booked > 0 && <span className="text-[10px] font-bold text-[#1d70d8]">{booked} bkd</span>}
                            </div>
                            <div>
                                <p className="truncate font-mono text-[11px] font-bold">₹{Number(price).toLocaleString('en-IN')}</p>
                                <p className="truncate text-[10px] font-semibold opacity-90">{closed ? 'Closed' : left === 0 ? 'Sold Out' : `${left}/${allot} left`}</p>
                            </div>
                        </button>
                    );
                })}
            </div>
        </div>
    );
}
