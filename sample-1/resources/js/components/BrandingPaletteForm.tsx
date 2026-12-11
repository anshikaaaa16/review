import type { FormEvent } from 'react';
import { FieldError } from './FieldError';

const COLOR_PRESETS = [
    { name: 'TripFactory Classic', primary: '#0f2544', accent: '#1d70d8' },
    { name: 'Emerald Luxury', primary: '#0c2d27', accent: '#0f9d7a' },
    { name: 'Royal Indigo', primary: '#1e1b4b', accent: '#4f46e5' },
    { name: 'Sunset Coral', primary: '#2d142c', accent: '#e11d48' },
    { name: 'Obsidian Amber', primary: '#18181b', accent: '#d97706' },
];

interface Props {
    data: { brand_name: string; tagline: string; primary_color: string; accent_color: string };
    errors: Partial<Record<'brand_name' | 'tagline' | 'primary_color' | 'accent_color', string>>;
    processing: boolean;
    validPrimary: string;
    validAccent: string;
    onChange: (patch: Partial<Props['data']>) => void;
    onSubmit: (e: FormEvent) => void;
}

export function BrandingPaletteForm({ data, errors, processing, validPrimary, validAccent, onChange, onSubmit }: Props) {
    return (
        <form onSubmit={onSubmit} className="space-y-5 rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
            <div>
                <h2 className="text-sm font-bold text-[#0f2544]">Brand Identity &amp; Palette</h2>
                <p className="mt-0.5 text-xs text-slate-500">
                    Changes save to PostgreSQL and sync automatically to Admin, Hotelier, and B2B Travel Agent portals.
                </p>
            </div>

            <div className="grid gap-4 sm:grid-cols-2">
                <div>
                    <label className="mb-1 block text-xs font-bold text-slate-600 uppercase">Brand Name</label>
                    <input type="text" required value={data.brand_name} onChange={(e) => onChange({ brand_name: e.target.value })} className="w-full rounded-xl border border-slate-300 px-3.5 py-2 text-sm text-slate-900 focus:border-[#1d70d8] focus:outline-none" />
                    <FieldError message={errors.brand_name} />
                </div>
                <div>
                    <label className="mb-1 block text-xs font-bold text-slate-600 uppercase">Tagline</label>
                    <input type="text" value={data.tagline} onChange={(e) => onChange({ tagline: e.target.value })} className="w-full rounded-xl border border-slate-300 px-3.5 py-2 text-sm text-slate-900 focus:border-[#1d70d8] focus:outline-none" />
                    <FieldError message={errors.tagline} />
                </div>
            </div>

            <div className="grid gap-4 sm:grid-cols-2">
                <div>
                    <label className="mb-1 block text-xs font-bold text-slate-600 uppercase">Primary Color</label>
                    <div className="flex items-center gap-2.5">
                        <input type="color" value={validPrimary} onChange={(e) => onChange({ primary_color: e.target.value })} className="h-10 w-12 cursor-pointer rounded-lg border border-slate-300 p-0.5" />
                        <input type="text" value={data.primary_color} onChange={(e) => onChange({ primary_color: e.target.value })} className="w-full rounded-xl border border-slate-300 px-3 py-2 font-mono text-sm uppercase focus:border-[#1d70d8] focus:outline-none" />
                    </div>
                    <FieldError message={errors.primary_color} />
                </div>
                <div>
                    <label className="mb-1 block text-xs font-bold text-slate-600 uppercase">Accent Color</label>
                    <div className="flex items-center gap-2.5">
                        <input type="color" value={validAccent} onChange={(e) => onChange({ accent_color: e.target.value })} className="h-10 w-12 cursor-pointer rounded-lg border border-slate-300 p-0.5" />
                        <input type="text" value={data.accent_color} onChange={(e) => onChange({ accent_color: e.target.value })} className="w-full rounded-xl border border-slate-300 px-3 py-2 font-mono text-sm uppercase focus:border-[#1d70d8] focus:outline-none" />
                    </div>
                    <FieldError message={errors.accent_color} />
                </div>
            </div>

            <div>
                <p className="mb-2 text-xs font-bold text-slate-500 uppercase">Quick Presets</p>
                <div className="flex flex-wrap gap-2">
                    {COLOR_PRESETS.map((p) => (
                        <button key={p.name} type="button" onClick={() => onChange({ primary_color: p.primary, accent_color: p.accent })} className="inline-flex cursor-pointer items-center gap-2 rounded-xl border border-slate-200 bg-slate-50 px-3 py-1.5 text-xs font-semibold text-slate-700 hover:border-slate-400">
                            <span className="flex -space-x-1">
                                <span className="h-3.5 w-3.5 rounded-full border border-white" style={{ backgroundColor: p.primary }} />
                                <span className="h-3.5 w-3.5 rounded-full border border-white" style={{ backgroundColor: p.accent }} />
                            </span>
                            <span>{p.name}</span>
                        </button>
                    ))}
                </div>
            </div>

            <div className="flex justify-end border-t border-slate-100 pt-4">
                <button type="submit" disabled={processing} className="cursor-pointer rounded-xl bg-[#1d70d8] px-6 py-2.5 text-sm font-bold text-white shadow-sm transition hover:brightness-110 disabled:opacity-50">
                    {processing ? 'Saving...' : 'Save Branding Settings'}
                </button>
            </div>
        </form>
    );
}
