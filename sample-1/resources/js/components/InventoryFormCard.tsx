import { useForm } from '@inertiajs/react';
import { useEffect, type FormEvent } from 'react';

import type { RoomInventory, RoomType } from '../types/models';
import { FormInput } from './FormInput';

interface Props {
    hotelId: number;
    roomType: RoomType;
    selectedDate?: string | null;
    selectedEntry?: RoomInventory | null;
}

export function InventoryFormCard({ hotelId, roomType, selectedDate, selectedEntry }: Props) {
    const today = new Date().toISOString().slice(0, 10);
    const form = useForm({
        start_date: selectedDate || today,
        end_date: selectedDate || today,
        available_rooms: String(selectedEntry?.available_rooms ?? roomType.total_rooms),
        platform_allotment: String(selectedEntry?.platform_allotment ?? roomType.default_platform_allotment),
        price: selectedEntry?.price ?? roomType.base_price,
        is_closed: selectedEntry?.is_closed ?? false,
    });

    useEffect(() => {
        if (!selectedDate) return;
        form.setData({
            start_date: selectedDate,
            end_date: selectedDate,
            available_rooms: String(selectedEntry?.available_rooms ?? roomType.total_rooms),
            platform_allotment: String(selectedEntry?.platform_allotment ?? roomType.default_platform_allotment),
            price: selectedEntry?.price ?? roomType.base_price,
            is_closed: selectedEntry?.is_closed ?? false,
        });
    }, [selectedDate, selectedEntry?.id, roomType.id]);

    function submit(e: FormEvent) {
        e.preventDefault();
        form.transform((d) => ({
            start_date: d.start_date,
            end_date: d.end_date || null,
            available_rooms: Number(d.available_rooms),
            platform_allotment: Number(d.platform_allotment),
            price: d.price,
            is_closed: d.is_closed,
        }));
        form.put(`/hotels/${hotelId}/room-types/${roomType.id}/inventory`);
    }

    return (
        <form onSubmit={submit} className="mb-5 rounded-xl border border-stone-200 bg-stone-50/70 p-4">
            <div className="flex flex-wrap items-center justify-between gap-2">
                <h3 className="text-sm font-semibold text-stone-900">
                    Update Rates &amp; Platform Allotment — {roomType.name}
                </h3>
                <span className="text-xs text-stone-500">
                    Max rooms: {roomType.total_rooms} · Applies immediately (no admin approval)
                </span>
            </div>
            <div className="mt-3 grid gap-3 sm:grid-cols-2 lg:grid-cols-5">
                <FormInput
                    label="Start date *"
                    type="date"
                    required
                    value={form.data.start_date}
                    onChange={(e) => form.setData('start_date', e.target.value)}
                    error={form.errors.start_date}
                />
                <FormInput
                    label="End date (optional)"
                    type="date"
                    value={form.data.end_date}
                    onChange={(e) => form.setData('end_date', e.target.value)}
                    error={form.errors.end_date}
                />
                <FormInput
                    label="Available rooms *"
                    type="number"
                    min={0}
                    max={roomType.total_rooms}
                    required
                    value={form.data.available_rooms}
                    onChange={(e) => form.setData('available_rooms', e.target.value)}
                    error={form.errors.available_rooms}
                />
                <FormInput
                    label="Platform allotment *"
                    type="number"
                    min={0}
                    required
                    value={form.data.platform_allotment}
                    onChange={(e) => form.setData('platform_allotment', e.target.value)}
                    error={form.errors.platform_allotment}
                />
                <FormInput
                    label={`Nightly rate (${roomType.currency}) *`}
                    type="text"
                    required
                    value={form.data.price}
                    onChange={(e) => form.setData('price', e.target.value)}
                    error={form.errors.price}
                />
            </div>
            <div className="mt-3 flex items-center justify-between">
                <label className="flex items-center gap-2 text-xs font-medium text-stone-700">
                    <input
                        type="checkbox"
                        checked={form.data.is_closed}
                        onChange={(e) => form.setData('is_closed', e.target.checked)}
                        className="h-4 w-4"
                    />
                    Stop-sell (close these dates)
                </label>
                <button
                    type="submit"
                    disabled={form.processing}
                    className="cursor-pointer rounded-lg bg-teal-700 px-4 py-1.5 text-xs font-medium text-white hover:bg-teal-800 disabled:opacity-50"
                >
                    {form.processing ? 'Saving...' : 'Save Rates & Allotment'}
                </button>
            </div>
        </form>
    );
}
