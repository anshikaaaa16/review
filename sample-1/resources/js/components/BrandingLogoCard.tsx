import { router } from '@inertiajs/react';
import { useRef, useState } from 'react';

import type { BrandConfig } from '../types/models';

export function BrandingLogoCard({ branding, accentColor }: { branding: BrandConfig; accentColor: string }) {
    const [uploading, setUploading] = useState(false);
    const [uploadErr, setUploadErr] = useState<string | null>(null);
    const fileRef = useRef<HTMLInputElement | null>(null);

    function handleLogoUpload(file: File | null) {
        if (!file) return;
        setUploadErr(null);
        setUploading(true);
        const fd = new FormData();
        fd.append('logo', file);
        router.post('/admin/branding/logo', fd, {
            forceFormData: true,
            preserveScroll: true,
            onError: (errs) => setUploadErr(errs.logo || 'Logo upload failed. Use PNG, JPG, WebP, or SVG under 5MB.'),
            onFinish: () => {
                setUploading(false);
                if (fileRef.current) fileRef.current.value = '';
            },
        });
    }

    function handleRemoveLogo() {
        router.delete('/admin/branding/logo', { preserveScroll: true });
    }

    return (
        <section className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
            <h2 className="text-sm font-bold text-[#0f2544]">Platform Logo</h2>
            <p className="mt-0.5 text-xs text-slate-500">
                Upload a logo (PNG, JPG, WebP, or SVG up to 5MB). Applied automatically to navbars, login pages, and printable agent vouchers.
            </p>

            <div className="mt-4 flex flex-wrap items-center gap-4">
                <div className="flex h-16 w-16 items-center justify-center overflow-hidden rounded-2xl border border-slate-200 bg-slate-50 p-2">
                    {branding.logo_url ? (
                        <img src={branding.logo_url} alt={branding.brand_name} className="h-full w-full object-contain" />
                    ) : (
                        <span
                            className="flex h-11 w-11 items-center justify-center rounded-xl text-white"
                            style={{ backgroundColor: accentColor }}
                        >
                            <svg viewBox="0 0 24 24" className="h-6 w-6" fill="currentColor">
                                <path d="M3 10.5A2.5 2.5 0 015.5 8H19a3 3 0 013 3v6h-2v-2H4v2H2V6h2v4.5zM7 6a2 2 0 110 4 2 2 0 010-4z" />
                            </svg>
                        </span>
                    )}
                </div>

                <div className="flex flex-wrap items-center gap-2.5">
                    <label className="cursor-pointer rounded-xl bg-[#1d70d8] px-4 py-2 text-xs font-bold text-white shadow-xs transition hover:brightness-110">
                        {uploading ? 'Uploading...' : branding.logo_url ? 'Replace Logo' : 'Upload Logo'}
                        <input
                            ref={fileRef}
                            type="file"
                            accept=".png,.jpg,.jpeg,.webp,.svg,image/*"
                            className="hidden"
                            disabled={uploading}
                            onChange={(e) => handleLogoUpload(e.target.files?.[0] ?? null)}
                        />
                    </label>
                    {branding.logo_url && (
                        <button
                            type="button"
                            onClick={handleRemoveLogo}
                            className="cursor-pointer rounded-xl border border-rose-200 bg-rose-50 px-3.5 py-2 text-xs font-bold text-rose-700 hover:bg-rose-100"
                        >
                            Remove Custom Logo
                        </button>
                    )}
                </div>
            </div>
            {uploadErr && <p className="mt-2 text-xs font-semibold text-rose-600">{uploadErr}</p>}
        </section>
    );
}
