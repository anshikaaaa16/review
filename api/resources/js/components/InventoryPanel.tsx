import { router } from '@inertiajs/react';
import { useState } from 'react';

import type { RoomInventory, RoomType } from '../types/models';
import { AvailabilityCalendar } from './AvailabilityCalendar';
import { InventoryFormCard } from './InventoryFormCard';
import { StatusBadge } from './StatusBadge';

interface Props {
    hotelId: number;
    roomTypes: RoomType[];
    inventories: RoomInventory[];
    canManage: boolean;
}

export function InventoryPanel({ hotelId, roomTypes, inventories, canManage }: Props) {
    const [selectedRtId, setSelectedRtId] = useState<number>(roomTypes[0]?.id ?? 0);
    const [viewMode, setViewMode] = useState<'calendar' | 'table'>('calendar');
    const [selectedDate, setSelectedDate] = useState<string | null>(null);
    const [selectedEntry, setSelectedEntry] = useState<RoomInventory | null>(null);
    const activeRt = roomTypes.find((rt) => rt.id === selectedRtId) ?? roomTypes[0] ?? null;

    if (!activeRt) {
        return <p className="text-sm text-stone-500">Add a room type first to view its availability calendar and rates.</p>;
    }

    const rows = inventories.filter((i) => i.room_type_id === activeRt.id);

    return (
        <div className="space-y-4">
            <div className="flex flex-wrap items-center justify-between gap-3">
                <div className="flex flex-wrap gap-2">
                    {roomTypes.map((rt) => (
                        <button
                            key={rt.id}
                            type="button"
                            onClick={() => { setSelectedRtId(rt.id); setSelectedDate(null); setSelectedEntry(null); }}
                            className={rt.id === activeRt.id ? 'cursor-pointer rounded-lg bg-[#0f2544] px-3 py-1.5 text-xs font-bold text-white' : 'cursor-pointer rounded-lg border border-stone-300 bg-white px-3 py-1.5 text-xs font-medium text-stone-700 hover:bg-stone-100'}
                        >
                            {rt.name} (₹{Number(rt.base_price).toLocaleString('en-IN')})
                        </button>
                    ))}
                </div>
                <div className="inline-flex rounded-xl border border-slate-200 bg-slate-100 p-1 text-xs font-bold">
                    <button type="button" onClick={() => setViewMode('calendar')} className={`cursor-pointer rounded-lg px-3 py-1 ${viewMode === 'calendar' ? 'bg-[#1d70d8] text-white' : 'text-slate-600'}`}>📅 Calendar</button>
                    <button type="button" onClick={() => setViewMode('table')} className={`cursor-pointer rounded-lg px-3 py-1 ${viewMode === 'table' ? 'bg-[#1d70d8] text-white' : 'text-slate-600'}`}>📋 Table</button>
                </div>
            </div>

            {canManage && <InventoryFormCard key={activeRt.id} hotelId={hotelId} roomType={activeRt} selectedDate={selectedDate} selectedEntry={selectedEntry} />}

            {viewMode === 'calendar' ? (
                <AvailabilityCalendar
                    roomType={activeRt}
                    inventories={rows}
                    selectedDate={selectedDate}
                    canManage={canManage}
                    onSelectDate={(iso, entry) => { setSelectedDate(iso); setSelectedEntry(entry); }}
                />
            ) : (
                <div className="overflow-x-auto rounded-xl border border-stone-200">
                    <table className="min-w-full divide-y divide-stone-200 text-sm">
                        <thead className="bg-stone-50 text-left text-xs font-semibold text-stone-500 uppercase">
                            <tr><th className="px-4 py-2.5">Date</th><th className="px-4 py-2.5">Avail</th><th className="px-4 py-2.5">Allotment</th><th className="px-4 py-2.5">Booked / Left</th><th className="px-4 py-2.5">Rate</th><th className="px-4 py-2.5">Status</th>{canManage && <th className="px-4 py-2.5 text-right">Action</th>}</tr>
                        </thead>
                        <tbody className="divide-y divide-stone-100 bg-white">
                            {rows.length === 0 ? (
                                <tr><td colSpan={canManage ? 7 : 6} className="px-4 py-6 text-center text-xs text-stone-500">No daily overrides yet.</td></tr>
                            ) : rows.map((e) => {
                                const bkd = e.booked_allotment ?? 0;
                                const left = e.is_closed ? 0 : Math.max(e.platform_allotment - bkd, 0);
                                return (
                                    <tr key={e.id}>
                                        <td className="px-4 py-2.5 font-mono text-xs">{e.date}</td>
                                        <td className="px-4 py-2.5">{e.available_rooms}</td>
                                        <td className="px-4 py-2.5 font-medium text-teal-800">{e.platform_allotment}</td>
                                        <td className="px-4 py-2.5 text-xs"><span className="font-bold text-[#1d70d8]">{bkd} bkd</span> · <span className={left === 0 ? 'font-bold text-rose-600' : 'font-semibold text-emerald-700'}>{left} left</span></td>
                                        <td className="px-4 py-2.5 font-semibold">₹{Number(e.price).toLocaleString('en-IN')}</td>
                                        <td className="px-4 py-2.5"><StatusBadge active={!e.is_closed} activeLabel="Open" inactiveLabel="Closed" /></td>
                                        {canManage && <td className="px-4 py-2.5 text-right"><button type="button" onClick={() => router.delete(`/hotels/${hotelId}/room-types/${activeRt.id}/inventory/${e.id}`)} className="cursor-pointer text-xs font-medium text-rose-600 hover:underline">Delete</button></td>}
                                    </tr>
                                );
                            })}
                        </tbody>
                    </table>
                </div>
            )}
        </div>
    );
}
