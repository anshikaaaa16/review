import { router, useForm } from '@inertiajs/react';
import type { ChangeEvent } from 'react';
import { useState } from 'react';

import type { HotelImage } from '../../types/models';
import { ConfirmDialog } from '../ConfirmDialog';
import { FieldError } from '../FieldError';
import { FormInput } from '../FormInput';
import type { HotelBuilderData } from './types';

interface Props {
    hotelId: number;
    images: HotelImage[];
    data: HotelBuilderData;
    errors: Partial<Record<keyof HotelBuilderData, string>>;
    setField: <K extends keyof HotelBuilderData>(key: K, value: HotelBuilderData[K]) => void;
    canManage: boolean;
}

export function GalleryMediaTab({ hotelId, images, data, errors, setField, canManage }: Props) {
    const galleryForm = useForm<{ image: File | null }>({ image: null });
    const [deletingImage, setDeletingImage] = useState<HotelImage | null>(null);

    function upload(e: ChangeEvent<HTMLInputElement>, target: 'gallery') {
        const file = e.target.files?.[0];
        if (!file) {
            return;
        }
        galleryForm.transform(() => ({ image: file }));
        galleryForm.post(`/hotels/${hotelId}/media/${target}`, { forceFormData: true });
        e.target.value = '';
    }

    function moveImage(index: number, delta: number) {
        const target = index + delta;
        if (target < 0 || target >= images.length) {
            return;
        }
        const next = [...images];
        const [moved] = next.splice(index, 1);
        next.splice(target, 0, moved);
        router.put(`/hotels/${hotelId}/media/gallery/order`, { image_ids: next.map((i) => i.id) });
    }

    return (
        <div className="space-y-6">
            <div>
                <h3 className="text-sm font-semibold text-slate-800">Hotel Gallery</h3>
                {canManage && (
                    <div className="mt-3">
                        <label className="inline-block cursor-pointer rounded-lg bg-[#0d6e52] px-4 py-2 text-xs font-semibold text-white hover:bg-[#0a5741]">
                            {galleryForm.processing ? 'Uploading...' : 'Add Gallery Images'}
                            <input
                                type="file"
                                accept="image/jpeg,image/png,image/webp"
                                onChange={(e) => upload(e, 'gallery')}
                                className="hidden"
                            />
                        </label>
                    </div>
                )}
                <FieldError message={galleryForm.errors.image} />

                {images.length > 0 && (
                    <div className="mt-4 grid gap-3 sm:grid-cols-2 md:grid-cols-3">
                        {images.map((img, idx) => (
                            <div key={img.id} className="overflow-hidden rounded-lg border border-slate-200 bg-white">
                                <img src={img.image_url} alt={`Gallery ${idx + 1}`} className="h-32 w-full object-cover" />
                                {canManage && (
                                    <div className="flex items-center justify-between px-2.5 py-1.5 text-xs">
                                        <div className="flex gap-1">
                                            <button type="button" disabled={idx === 0} onClick={() => moveImage(idx, -1)} className="cursor-pointer rounded border border-slate-300 px-1.5 py-0.5 disabled:opacity-40">←</button>
                                            <button type="button" disabled={idx === images.length - 1} onClick={() => moveImage(idx, 1)} className="cursor-pointer rounded border border-slate-300 px-1.5 py-0.5 disabled:opacity-40">→</button>
                                        </div>
                                        <button type="button" onClick={() => setDeletingImage(img)} className="cursor-pointer font-medium text-rose-600 hover:underline">Remove</button>
                                    </div>
                                )}
                            </div>
                        ))}
                    </div>
                )}
            </div>

            <div className="max-w-md">
                <FormInput
                    label="Video URL (YouTube/Vimeo)"
                    type="url"
                    disabled={!canManage}
                    placeholder="https://www.youtube.com/..."
                    value={data.video_url}
                    onChange={(e) => setField('video_url', e.target.value)}
                    error={errors.video_url}
                />
            </div>

            <ConfirmDialog
                open={Boolean(deletingImage)}
                title="Remove Gallery Photo?"
                message="Are you sure you want to permanently remove this photo from the hotel gallery?"
                confirmLabel="Yes, Remove Photo"
                onConfirm={() => {
                    if (deletingImage) {
                        router.delete(`/hotels/${hotelId}/media/gallery/${deletingImage.id}`, {
                            onFinish: () => setDeletingImage(null),
                        });
                    }
                }}
                onCancel={() => setDeletingImage(null)}
            />
        </div>
    );
}
