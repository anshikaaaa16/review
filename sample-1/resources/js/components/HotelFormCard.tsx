import { useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import type { Hotel, User } from '../types/models';
import { FieldError } from './FieldError';
import { FormInput } from './FormInput';

interface Props {
    hotel?: Hotel | null;
    isAdmin?: boolean;
    hoteliers?: User[];
    onClose: () => void;
}

export function HotelFormCard({ hotel, isAdmin = false, hoteliers = [], onClose }: Props) {
    const isEdit = Boolean(hotel);
    const form = useForm({
        hotelier_id: hoteliers[0] ? String(hoteliers[0].id) : '',
        name: hotel?.name ?? '',
        star_rating: hotel?.star_rating ? String(hotel.star_rating) : '4',
        address: hotel?.address ?? '',
        city: hotel?.city ?? '',
        country: hotel?.country ?? '',
        phone: hotel?.phone ?? '',
        email: hotel?.email ?? '',
        is_active: hotel?.is_active ?? true,
    });

    function submit(e: FormEvent) {
        e.preventDefault();
        form.transform((d) => ({
            name: d.name,
            address: d.address,
            city: d.city,
            country: d.country,
            phone: d.phone,
            email: d.email,
            star_rating: d.star_rating ? Number(d.star_rating) : null,
            is_active: d.is_active,
            ...(!isEdit && isAdmin && d.hotelier_id ? { hotelier_id: Number(d.hotelier_id) } : {}),
        }));
        if (isEdit && hotel) {
            form.patch(`/hotels/${hotel.id}`, { onSuccess: onClose });
            return;
        }
        form.post('/hotels', {
            onSuccess: () => {
                form.reset();
                onClose();
            },
        });
    }

    const sel = 'mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm';

    return (
        <form onSubmit={submit} className="mb-6 overflow-hidden rounded-2xl border border-slate-200/80 bg-white shadow-sm">
            <div className="h-1.5 bg-gradient-to-r from-[#0f2544] via-[#1d70d8] to-[#6cb4ff]" />
            <div className="p-6">
            <h2 className="text-base font-bold text-slate-900">{isEdit ? 'Edit Hotel Details' : 'Onboard New Hotel'}</h2>
            <p className="mt-0.5 text-xs text-slate-500">Enter name, rating, and location — configure description, amenities, media, policies &amp; rates next in Hotel Builder.</p>
            <div className="mt-4 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                {!isEdit && isAdmin && (
                    <div>
                        <label className="block text-xs font-medium text-stone-700">Assign Hotelier *</label>
                        <select
                            required
                            value={form.data.hotelier_id}
                            onChange={(e) => form.setData('hotelier_id', e.target.value)}
                            className={sel}
                        >
                            <option value="">Select hotelier...</option>
                            {hoteliers.map((h) => (
                                <option key={h.id} value={h.id}>
                                    {h.name} ({h.email})
                                </option>
                            ))}
                        </select>
                        <FieldError message={form.errors.hotelier_id} />
                    </div>
                )}
                <FormInput
                    label="Hotel name *"
                    required
                    value={form.data.name}
                    onChange={(e) => form.setData('name', e.target.value)}
                    error={form.errors.name}
                />
                <div>
                    <label className="block text-xs font-medium text-stone-700">Star rating</label>
                    <select
                        value={form.data.star_rating}
                        onChange={(e) => form.setData('star_rating', e.target.value)}
                        className={sel}
                    >
                        <option value="">Unrated</option>
                        {[1, 2, 3, 4, 5].map((n) => (
                            <option key={n} value={n}>
                                {n} Star{n > 1 ? 's' : ''}
                            </option>
                        ))}
                    </select>
                    <FieldError message={form.errors.star_rating} />
                </div>
                <FormInput
                    label="Street address *"
                    required
                    value={form.data.address}
                    onChange={(e) => form.setData('address', e.target.value)}
                    error={form.errors.address}
                />
                <FormInput
                    label="City *"
                    required
                    value={form.data.city}
                    onChange={(e) => form.setData('city', e.target.value)}
                    error={form.errors.city}
                />
                <FormInput
                    label="Country *"
                    required
                    value={form.data.country}
                    onChange={(e) => form.setData('country', e.target.value)}
                    error={form.errors.country}
                />
                <FormInput
                    label="Contact phone *"
                    required
                    placeholder="e.g. +91 98765 43210"
                    value={form.data.phone}
                    onChange={(e) => form.setData('phone', e.target.value)}
                    error={form.errors.phone}
                />
                <FormInput
                    label="Contact email *"
                    type="email"
                    required
                    placeholder="reservations@hotel.com"
                    value={form.data.email}
                    onChange={(e) => form.setData('email', e.target.value)}
                    error={form.errors.email}
                />
            </div>
            <div className="mt-5 flex justify-end gap-2">
                <button
                    type="button"
                    onClick={onClose}
                    className="cursor-pointer rounded-xl border border-slate-300 bg-white px-4 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50"
                >
                    Cancel
                </button>
                <button
                    type="submit"
                    disabled={form.processing}
                    className="cursor-pointer rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] px-5 py-2 text-sm font-bold text-white shadow-md shadow-blue-600/25 transition hover:brightness-110 disabled:opacity-50"
                >
                    {form.processing ? 'Saving...' : isEdit ? 'Save Changes' : 'Create & Open Builder →'}
                </button>
            </div>
            </div>
        </form>
    );
}
