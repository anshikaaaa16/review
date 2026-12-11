import { useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import type { RoomType } from '../types/models';
import { FormInput } from './FormInput';

interface Props {
    hotelId: number;
    roomType?: RoomType | null;
    onClose: () => void;
}

export function RoomTypeFormCard({ hotelId, roomType, onClose }: Props) {
    const isEdit = Boolean(roomType);
    const form = useForm({
        name: roomType?.name ?? '',
        max_occupancy: String(roomType?.max_occupancy ?? 2),
        total_rooms: String(roomType?.total_rooms ?? 10),
        base_price: roomType?.base_price ?? '2500.00',
        currency: roomType?.currency ?? 'INR',
        default_platform_allotment: String(roomType?.default_platform_allotment ?? 5),
        booking_mode: roomType?.booking_mode ?? 'instant',
        description: roomType?.description ?? '',
    });

    function submit(e: FormEvent) {
        e.preventDefault();
        form.transform((data) => ({
            name: data.name,
            max_occupancy: Number(data.max_occupancy),
            total_rooms: Number(data.total_rooms),
            base_price: data.base_price,
            currency: data.currency.toUpperCase(),
            default_platform_allotment: Number(data.default_platform_allotment),
            booking_mode: data.booking_mode,
            description: data.description || null,
        }));

        if (isEdit && roomType) {
            form.patch(`/hotels/${hotelId}/room-types/${roomType.id}`, { onSuccess: onClose });
            return;
        }
        form.post(`/hotels/${hotelId}/room-types`, {
            onSuccess: () => {
                form.reset();
                onClose();
            },
        });
    }

    return (
        <form
            onSubmit={submit}
            className={`mb-4 rounded-xl border bg-stone-50/70 p-5 ${isEdit ? 'border-teal-300' : 'border-stone-200'}`}
        >
            <h3 className="text-sm font-semibold text-stone-900">
                {isEdit ? `Edit Room Type: ${roomType?.name}` : 'Add Room Type'}
            </h3>
            <div className="mt-3 grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                <FormInput
                    label="Room type name *"
                    required
                    value={form.data.name}
                    onChange={(e) => form.setData('name', e.target.value)}
                    error={form.errors.name}
                />
                <FormInput
                    label="Max occupancy *"
                    type="number"
                    min={1}
                    max={50}
                    required
                    value={form.data.max_occupancy}
                    onChange={(e) => form.setData('max_occupancy', e.target.value)}
                    error={form.errors.max_occupancy}
                />
                <FormInput
                    label="Total physical rooms *"
                    type="number"
                    min={0}
                    required
                    value={form.data.total_rooms}
                    onChange={(e) => form.setData('total_rooms', e.target.value)}
                    error={form.errors.total_rooms}
                />
                <FormInput
                    label="Base nightly price *"
                    type="text"
                    required
                    placeholder="4500.00"
                    value={form.data.base_price}
                    onChange={(e) => form.setData('base_price', e.target.value)}
                    error={form.errors.base_price}
                />
                <FormInput
                    label="Currency (3 letters) *"
                    required
                    maxLength={3}
                    value={form.data.currency}
                    onChange={(e) => form.setData('currency', e.target.value.toUpperCase())}
                    error={form.errors.currency}
                />
                <FormInput
                    label="Default platform allotment *"
                    type="number"
                    min={0}
                    required
                    value={form.data.default_platform_allotment}
                    onChange={(e) => form.setData('default_platform_allotment', e.target.value)}
                    error={form.errors.default_platform_allotment}
                />
                <div>
                    <label className="mb-1 block text-xs font-semibold text-stone-700">Booking Confirmation Mode *</label>
                    <select
                        value={form.data.booking_mode}
                        onChange={(e) => form.setData('booking_mode', e.target.value as 'instant' | 'approval_required')}
                        className="w-full rounded-lg border border-stone-300 bg-white px-3 py-2 text-sm text-stone-900 focus:border-teal-600 focus:outline-none"
                    >
                        <option value="instant">⚡ Instant Confirmation</option>
                        <option value="approval_required">🕒 Requires Hotel Approval</option>
                    </select>
                </div>
            </div>
            <div className="mt-4 flex justify-end gap-2">
                <button
                    type="button"
                    onClick={onClose}
                    className="cursor-pointer rounded-lg border border-stone-300 bg-white px-3 py-1.5 text-xs font-medium hover:bg-stone-100"
                >
                    Cancel
                </button>
                <button
                    type="submit"
                    disabled={form.processing}
                    className="cursor-pointer rounded-lg bg-slate-900 px-3.5 py-1.5 text-xs font-medium text-white hover:bg-slate-800 disabled:opacity-50"
                >
                    {form.processing ? 'Saving...' : isEdit ? 'Update Room Type' : 'Create Room Type'}
                </button>
            </div>
        </form>
    );
}
