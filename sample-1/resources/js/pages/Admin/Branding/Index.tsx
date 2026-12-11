import { Head, router, useForm } from '@inertiajs/react';
import { useState, type FormEvent } from 'react';

import { BrandingLogoCard } from '../../../components/BrandingLogoCard';
import { BrandingPaletteForm } from '../../../components/BrandingPaletteForm';
import { BrandingPreviewCard } from '../../../components/BrandingPreviewCard';
import { ConfirmDialog } from '../../../components/ConfirmDialog';
import { AppLayout } from '../../../layouts/AppLayout';
import { useBrandTheme } from '../../../lib/branding';
import type { BrandConfig } from '../../../types/models';

export default function BrandingIndex({ branding }: { branding: BrandConfig }) {
    const form = useForm({
        brand_name: branding.brand_name,
        tagline: branding.tagline,
        primary_color: branding.primary_color,
        accent_color: branding.accent_color,
    });
    const [resetOpen, setResetOpen] = useState(false);
    const [resetting, setResetting] = useState(false);

    const validPrimary = /^#[0-9a-fA-F]{6}$/.test(form.data.primary_color) ? form.data.primary_color : branding.primary_color;
    const validAccent = /^#[0-9a-fA-F]{6}$/.test(form.data.accent_color) ? form.data.accent_color : branding.accent_color;
    useBrandTheme({ primary_color: validPrimary, accent_color: validAccent });

    function saveSettings(e: FormEvent) {
        e.preventDefault();
        form.put('/admin/branding', { preserveScroll: true });
    }

    function handleReset() {
        setResetting(true);
        router.post('/admin/branding/reset', {}, {
            preserveScroll: true,
            onSuccess: () => {
                setResetOpen(false);
                form.setData({
                    brand_name: 'TripFactory',
                    tagline: 'Partner. Grow. Together.',
                    primary_color: '#0f2544',
                    accent_color: '#1d70d8',
                });
            },
            onFinish: () => setResetting(false),
        });
    }

    const draft: BrandConfig = {
        brand_name: form.data.brand_name || 'TripFactory',
        tagline: form.data.tagline || 'Partner. Grow. Together.',
        logo_url: branding.logo_url,
        primary_color: validPrimary,
        accent_color: validAccent,
    };

    return (
        <>
            <Head title={`Brand Settings — ${branding.brand_name}`} />
            <AppLayout
                title="Brand & Theme Settings"
                subtitle="Configure logo, brand name, tagline, and brand colors across Admin, Hotelier & B2B Agent portals."
                actions={
                    <button
                        type="button"
                        onClick={() => setResetOpen(true)}
                        className="cursor-pointer rounded-xl border border-slate-300 bg-white px-4 py-2 text-xs font-bold text-slate-700 hover:bg-slate-50"
                    >
                        Reset to Default
                    </button>
                }
            >
                <div className="grid gap-6 lg:grid-cols-12">
                    <div className="space-y-6 lg:col-span-7">
                        <BrandingLogoCard branding={branding} accentColor={validAccent} />
                        <BrandingPaletteForm
                            data={form.data}
                            errors={form.errors}
                            processing={form.processing}
                            validPrimary={validPrimary}
                            validAccent={validAccent}
                            onChange={(patch) => form.setData({ ...form.data, ...patch })}
                            onSubmit={saveSettings}
                        />
                    </div>
                    <div className="lg:col-span-5">
                        <BrandingPreviewCard draft={draft} />
                    </div>
                </div>

                <ConfirmDialog
                    open={resetOpen}
                    tone="danger"
                    title="Reset Branding to Defaults?"
                    message="This will clear any custom logo and restore the default TripFactory name and colors across all portals."
                    confirmLabel="Reset Branding"
                    processing={resetting}
                    onConfirm={handleReset}
                    onCancel={() => setResetOpen(false)}
                />
            </AppLayout>
        </>
    );
}
