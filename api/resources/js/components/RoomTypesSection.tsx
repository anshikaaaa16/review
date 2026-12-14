import { router } from '@inertiajs/react';
import { useState } from 'react';

import type { RoomType } from '../types/models';
import { ConfirmDialog } from './ConfirmDialog';
import { RoomTypeFormCard } from './RoomTypeFormCard';

interface Props {
    hotelId: number;
    roomTypes: RoomType[];
    canManage: boolean;
}

export function RoomTypesSection({ hotelId, roomTypes, canManage }: Props) {
    const [showAdd, setShowAdd] = useState(false);
    const [editing, setEditing] = useState<RoomType | null>(null);
    const [deleting, setDeleting] = useState<RoomType | null>(null);

    function remove(rt: RoomType) {
        setDeleting(rt);
    }

    function toggleBookingMode(rt: RoomType) {
        const nextMode = rt.booking_mode === 'approval_required' ? 'instant' : 'approval_required';
        router.patch(
            `/hotels/${hotelId}/room-types/${rt.id}/booking-mode`,
            { booking_mode: nextMode },
            { preserveScroll: true },
        );
    }

    return (
        <section className="mb-8 rounded-2xl border border-stone-200 bg-white p-6">
            <div className="mb-4 flex items-center justify-between gap-2">
                <div>
                    <h2 className="text-base font-semibold">Room Types &amp; Base Pricing</h2>
                    <p className="text-xs text-stone-500">
                        Room categories, inventory totals, base rates, and default B2B allotment.
                    </p>
                </div>
                {canManage && (
                    <button
                        type="button"
                        onClick={() => {
                            setEditing(null);
                            setShowAdd((prev) => !prev);
                        }}
                        className="cursor-pointer rounded-lg bg-slate-900 px-3.5 py-2 text-xs font-medium text-white hover:bg-slate-800"
                    >
                        {showAdd ? 'Close Form' : '+ Add Room Type'}
                    </button>
                )}
            </div>

            {showAdd && canManage && <RoomTypeFormCard hotelId={hotelId} onClose={() => setShowAdd(false)} />}
            {editing && canManage && (
                <RoomTypeFormCard
                    key={editing.id}
                    hotelId={hotelId}
                    roomType={editing}
                    onClose={() => setEditing(null)}
                />
            )}

            <div className="overflow-x-auto rounded-xl border border-stone-200">
                <table className="min-w-full divide-y divide-stone-200 text-sm">
                    <thead className="bg-stone-50 text-left text-xs font-semibold text-stone-500 uppercase">
                        <tr>
                            <th className="px-4 py-2.5">Room Type</th>
                            <th className="px-4 py-2.5">Max Guests</th>
                            <th className="px-4 py-2.5">Total Rooms</th>
                            <th className="px-4 py-2.5">Base Rate</th>
                            <th className="px-4 py-2.5">Default Allotment</th>
                            <th className="px-4 py-2.5">Booking Mode</th>
                            {canManage && <th className="px-4 py-2.5 text-right">Actions</th>}
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-stone-100">
                        {roomTypes.length === 0 ? (
                            <tr>
                                <td
                                    colSpan={canManage ? 7 : 6}
                                    className="px-4 py-6 text-center text-xs text-stone-500"
                                >
                                    No room types configured yet.
                                </td>
                            </tr>
                        ) : (
                            roomTypes.map((rt) => {
                                const isApproval = rt.booking_mode === 'approval_required';
                                return (
                                <tr key={rt.id}>
                                    <td className="px-4 py-3 font-medium text-stone-900">{rt.name}</td>
                                    <td className="px-4 py-3 tabular-nums">{rt.max_occupancy}</td>
                                    <td className="px-4 py-3 tabular-nums">{rt.total_rooms}</td>
                                    <td className="px-4 py-3 font-semibold tabular-nums">
                                        ₹{Number(rt.base_price).toLocaleString('en-IN')}
                                    </td>
                                    <td className="px-4 py-3 font-medium text-teal-800 tabular-nums">
                                        {rt.default_platform_allotment}
                                    </td>
                                    <td className="px-4 py-3">
                                        {canManage ? (
                                            <button
                                                type="button"
                                                onClick={() => toggleBookingMode(rt)}
                                                title="Click to switch between Instant Confirmation and Requires Approval"
                                                className={`cursor-pointer rounded-full px-2.5 py-1 text-xs font-bold transition ${
                                                    isApproval
                                                        ? 'bg-amber-100 text-amber-800 hover:bg-amber-200'
                                                        : 'bg-emerald-100 text-emerald-800 hover:bg-emerald-200'
                                                }`}
                                            >
                                                {isApproval ? '🕒 Needs Approval ⇄' : '⚡ Instant Book ⇄'}
                                            </button>
                                        ) : (
                                            <span className={`inline-flex rounded-full px-2.5 py-0.5 text-xs font-bold ${isApproval ? 'bg-amber-100 text-amber-800' : 'bg-emerald-100 text-emerald-800'}`}>
                                                {isApproval ? '🕒 Needs Approval' : '⚡ Instant Book'}
                                            </span>
                                        )}
                                    </td>
                                    {canManage && (
                                        <td className="px-4 py-3 text-right">
                                            <div className="inline-flex gap-2">
                                                <button
                                                    type="button"
                                                    onClick={() => {
                                                        setShowAdd(false);
                                                        setEditing(rt);
                                                    }}
                                                    className="cursor-pointer rounded border border-stone-300 px-2 py-1 text-xs font-medium hover:bg-stone-100"
                                                >
                                                    Edit
                                                </button>
                                                <button
                                                    type="button"
                                                    onClick={() => remove(rt)}
                                                    className="cursor-pointer rounded border border-rose-200 bg-rose-50 px-2 py-1 text-xs font-medium text-rose-700 hover:bg-rose-100"
                                                >
                                                    Delete
                                                </button>
                                            </div>
                                        </td>
                                    )}
                                </tr>
                                );
                            })
                        )}
                    </tbody>
                </table>
            </div>

            <ConfirmDialog
                open={Boolean(deleting)}
                title="Delete Room Type?"
                message={`Are you sure you want to delete room type "${deleting?.name ?? ''}" and all its daily inventory records?`}
                confirmLabel="Yes, Delete Room Type"
                onConfirm={() => {
                    if (deleting) {
                        router.delete(`/hotels/${hotelId}/room-types/${deleting.id}`, { onFinish: () => setDeleting(null) });
                    }
                }}
                onCancel={() => setDeleting(null)}
            />
        </section>
    );
}
