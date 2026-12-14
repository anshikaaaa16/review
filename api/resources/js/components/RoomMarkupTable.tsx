import { useState } from 'react';
import { router } from '@inertiajs/react';

export interface RoomMarkupRow {
    room_type_id: number;
    hotel_name: string;
    room_type_name: string;
    base_price: string;
    currency: string;
    default_platform_allotment: number;
    b2b_markup_percent: string;
}

export function RoomMarkupTable({ rows }: { rows: RoomMarkupRow[] }) {
    const [markups, setMarkups] = useState<Record<number, string>>(() =>
        Object.fromEntries(rows.map((r) => [r.room_type_id, r.b2b_markup_percent])),
    );

    function saveMarkup(roomTypeId: number) {
        router.patch(
            `/admin/room-types/${roomTypeId}/markup`,
            { b2b_markup_percent: markups[roomTypeId] ?? '10.00' },
            { preserveScroll: true },
        );
    }

    return (
        <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
            <div className="overflow-x-auto">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-slate-200 bg-slate-50 text-xs font-bold text-slate-600 uppercase">
                        <tr>
                            <th className="px-4 py-3">Hotel &amp; Room Category</th>
                            <th className="px-4 py-3">Purchased Allotment</th>
                            <th className="px-4 py-3">Hotel Net Base</th>
                            <th className="px-4 py-3">B2B Markup %</th>
                            <th className="px-4 py-3">Effective Agent Rate</th>
                            <th className="px-4 py-3 text-right">Save</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-100">
                        {rows.map((rm) => {
                            const pct = Number(markups[rm.room_type_id] ?? rm.b2b_markup_percent);
                            const eff = (Number(rm.base_price) * (1 + (Number.isFinite(pct) ? pct : 0) / 100)).toFixed(2);
                            return (
                                <tr key={rm.room_type_id}>
                                    <td className="px-4 py-3">
                                        <p className="font-bold text-slate-900">{rm.hotel_name}</p>
                                        <p className="text-xs text-slate-500">{rm.room_type_name}</p>
                                    </td>
                                    <td className="px-4 py-3 font-semibold text-slate-700">{rm.default_platform_allotment} rooms/night</td>
                                    <td className="px-4 py-3 font-mono text-slate-700">₹{Number(rm.base_price).toLocaleString('en-IN')}</td>
                                    <td className="px-4 py-3">
                                        <input
                                            type="number"
                                            step="0.5"
                                            min="0"
                                            max="200"
                                            value={markups[rm.room_type_id] ?? rm.b2b_markup_percent}
                                            onChange={(e) => setMarkups((prev) => ({ ...prev, [rm.room_type_id]: e.target.value }))}
                                            className="w-24 rounded-lg border border-slate-300 px-2.5 py-1 text-sm font-semibold"
                                        />
                                    </td>
                                    <td className="px-4 py-3 font-mono font-bold text-[#1d70d8]">₹{Number(eff).toLocaleString('en-IN', { minimumFractionDigits: 2 })}</td>
                                    <td className="px-4 py-3 text-right">
                                        <button type="button" onClick={() => saveMarkup(rm.room_type_id)} className="cursor-pointer rounded-lg bg-[#1d70d8] px-3 py-1.5 text-xs font-bold text-white hover:bg-[#0f5bb5]">
                                            Update
                                        </button>
                                    </td>
                                </tr>
                            );
                        })}
                    </tbody>
                </table>
            </div>
        </div>
    );
}
