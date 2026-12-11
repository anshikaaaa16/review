import { router, useForm } from '@inertiajs/react';
import { useState, type ChangeEvent } from 'react';

import type { User } from '../../types/models';
import { FieldError } from '../FieldError';
import { FormInput } from '../FormInput';
import type { AdminCurationData, HotelBuilderData } from './types';

interface Props {
    hotelId: number;
    featuredImageUrl: string | null;
    data: HotelBuilderData;
    errors: Partial<Record<keyof HotelBuilderData, string>>;
    setField: <K extends keyof HotelBuilderData>(key: K, value: HotelBuilderData[K]) => void;
    adminData: AdminCurationData;
    setAdminField: <K extends keyof AdminCurationData>(key: K, value: AdminCurationData[K]) => void;
    owner: User;
    canManage: boolean;
    isAdmin: boolean;
    saving: boolean;
    onSave: () => void;
    onDelete?: () => void;
}

export function SummarySidebar({
    hotelId,
    featuredImageUrl,
    data,
    errors,
    setField,
    adminData,
    setAdminField,
    canManage,
    isAdmin,
    saving,
    onSave,
    onDelete,
}: Props) {
    const imgForm = useForm<{ image: File | null }>({ image: null });
    const [removingFeatured, setRemovingFeatured] = useState(false);

    function onUploadFeatured(e: ChangeEvent<HTMLInputElement>) {
        const file = e.target.files?.[0];
        if (!file) {
            return;
        }
        imgForm.transform(() => ({ image: file }));
        imgForm.post(`/hotels/${hotelId}/media/featured`, { forceFormData: true });
        e.target.value = '';
    }

    function onRemoveFeatured() {
        setRemovingFeatured(true);
        router.delete(`/hotels/${hotelId}/media/featured`, {
            preserveScroll: true,
            onFinish: () => setRemovingFeatured(false),
        });
    }

    return (
        <aside className="overflow-hidden rounded-2xl border border-slate-200/80 bg-white shadow-sm">
            <div className="h-1.5 bg-gradient-to-r from-[#0f2544] via-[#1d70d8] to-[#6cb4ff]" />
            <div className="p-5">
            <div className="space-y-3 border-b border-slate-100 pb-4">
                <p className="text-[11px] font-bold tracking-wider text-[#1d70d8] uppercase">Basic Details</p>
                <FormInput
                    label="Hotel Name *"
                    required
                    disabled={!canManage}
                    value={data.name}
                    onChange={(e) => setField('name', e.target.value)}
                    error={errors.name}
                />
                <div>
                    <label className="block text-xs font-medium text-slate-700">Star Rating</label>
                    <select
                        disabled={!canManage}
                        value={data.star_rating}
                        onChange={(e) => setField('star_rating', e.target.value)}
                        className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm disabled:bg-slate-100"
                    >
                        <option value="">Select Star</option>
                        {[1, 2, 3, 4, 5].map((n) => (
                            <option key={n} value={n}>
                                {n} Star{n > 1 ? 's' : ''}
                            </option>
                        ))}
                    </select>
                </div>
                <label className={`flex items-center gap-2 pt-1 text-xs font-medium text-slate-700 ${isAdmin ? 'cursor-pointer' : 'opacity-75'}`}>
                    <input
                        type="checkbox"
                        disabled={!isAdmin}
                        checked={adminData.is_featured}
                        onChange={(e) => setAdminField('is_featured', e.target.checked)}
                        className="h-4 w-4 rounded accent-[#10b981]"
                    />
                    <span>Featured Hotel</span>
                    {!isAdmin && <span className="text-[10px] text-slate-400">(Admin only)</span>}
                </label>
            </div>
            <div className="space-y-3 border-b border-slate-100 py-4">
                <p className="text-[11px] font-bold tracking-wider text-slate-400 uppercase">Location</p>
                <FormInput label="Destination" disabled={!canManage} placeholder="Select / Enter Destination" value={data.destination} onChange={(e) => setField('destination', e.target.value)} error={errors.destination} />
                <FormInput label="City *" required disabled={!canManage} placeholder="Select / Enter City" value={data.city} onChange={(e) => setField('city', e.target.value)} error={errors.city} />
                <FormInput label="Locality / Area" disabled={!canManage} placeholder="e.g. Near MG Road" value={data.locality} onChange={(e) => setField('locality', e.target.value)} error={errors.locality} />
            </div>

            <div className="py-4">
                <p className="text-[11px] font-bold tracking-wider text-slate-400 uppercase">Featured Image</p>
                <div className="mt-2.5 flex items-center gap-3">
                    {featuredImageUrl ? (
                        <div className="relative shrink-0">
                            <img src={featuredImageUrl} alt="Featured" className="h-14 w-16 rounded-lg border border-slate-200 object-cover" />
                            {canManage && (
                                <button
                                    type="button"
                                    disabled={removingFeatured}
                                    onClick={onRemoveFeatured}
                                    title="Remove featured image"
                                    aria-label="Remove featured image"
                                    className="absolute -top-1.5 -right-1.5 flex h-5 w-5 cursor-pointer items-center justify-center rounded-full bg-rose-600 text-[10px] font-bold text-white shadow-sm transition hover:bg-rose-700 disabled:opacity-50"
                                >
                                    ✕
                                </button>
                            )}
                        </div>
                    ) : (
                        <div className="flex h-14 w-16 items-center justify-center rounded-lg border border-dashed border-slate-300 bg-slate-50 text-xs text-slate-400">
                            Img
                        </div>
                    )}
                    {canManage && (
                        <div className="flex flex-wrap items-center gap-2">
                            <label className="cursor-pointer rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50">
                                {imgForm.processing ? 'Uploading...' : featuredImageUrl ? 'Replace' : 'Upload'}
                                <input type="file" accept="image/jpeg,image/png,image/webp" onChange={onUploadFeatured} className="hidden" />
                            </label>
                            {featuredImageUrl && (
                                <button
                                    type="button"
                                    disabled={removingFeatured}
                                    onClick={onRemoveFeatured}
                                    className="cursor-pointer rounded-lg border border-rose-200 bg-rose-50 px-2.5 py-1.5 text-xs font-semibold text-rose-700 hover:bg-rose-100 disabled:opacity-50"
                                >
                                    {removingFeatured ? 'Removing...' : 'Remove'}
                                </button>
                            )}
                        </div>
                    )}
                </div>
                <FieldError message={imgForm.errors.image} />
            </div>

            <div className="space-y-2 pt-2">
                <button
                    type="button"
                    disabled={saving}
                    onClick={onSave}
                    className="w-full cursor-pointer rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] px-4 py-2.5 text-sm font-bold text-white shadow-md shadow-blue-600/25 transition hover:brightness-110 disabled:opacity-50"
                >
                    {saving ? 'Saving...' : 'Save Hotel'}
                </button>
                {onDelete && (
                    <button
                        type="button"
                        onClick={onDelete}
                        className="w-full cursor-pointer rounded-xl border border-rose-200 bg-gradient-to-r from-rose-50 to-pink-50 px-3 py-2 text-xs font-semibold text-rose-700 transition hover:from-rose-100 hover:to-pink-100"
                    >
                        Delete Hotel
                    </button>
                )}
            </div>
            </div>
        </aside>
    );
}
