import { BrandLogo } from '../lib/branding';
import type { BrandConfig } from '../types/models';

export function BrandingPreviewCard({ draft }: { draft: BrandConfig }) {
    return (
        <div className="space-y-4">
            <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
                <div className="border-b border-slate-100 px-5 py-3">
                    <h2 className="text-sm font-bold text-[#0f2544]">Live Portal Preview</h2>
                    <p className="text-xs text-slate-500">Updates in real time as you adjust colors, name, or logo.</p>
                </div>

                {/* Simulated Admin/Hotelier Sidebar + Header */}
                <div className="grid grid-cols-12 border-b border-slate-200">
                    <div
                        className="col-span-5 space-y-2 p-4 text-white"
                        style={{
                            background: `linear-gradient(180deg, ${draft.primary_color}, color-mix(in srgb, ${draft.primary_color} 80%, #000))`,
                        }}
                    >
                        <BrandLogo branding={draft} size="sm" darkSurface />
                        <div className="mt-4 space-y-1.5 text-[11px]">
                            <div
                                className="rounded-lg px-2.5 py-1.5 font-semibold text-white"
                                style={{ backgroundColor: draft.accent_color }}
                            >
                                Dashboard
                            </div>
                            <div className="rounded-lg px-2.5 py-1.5 text-white/75">Hotels &amp; Rooms</div>
                            <div className="rounded-lg px-2.5 py-1.5 text-white/75">B2B Bookings</div>
                        </div>
                    </div>
                    <div className="col-span-7 bg-[#f4f7fc] p-4">
                        <div className="flex items-center justify-between rounded-xl border border-slate-200 bg-white px-3 py-2">
                            <span className="text-xs font-extrabold" style={{ color: draft.primary_color }}>
                                {draft.brand_name}
                            </span>
                            <span
                                className="rounded-full px-2 py-0.5 text-[10px] font-bold text-white uppercase"
                                style={{ backgroundColor: draft.primary_color }}
                            >
                                Admin
                            </span>
                        </div>
                        <div className="mt-3 rounded-xl border border-slate-200 bg-white p-3">
                            <p className="text-[11px] font-bold text-slate-500">Sample Action</p>
                            <div className="mt-2 flex flex-wrap gap-2">
                                <span
                                    className="rounded-lg px-3 py-1.5 text-[11px] font-bold text-white"
                                    style={{ backgroundColor: draft.accent_color }}
                                >
                                    Primary CTA
                                </span>
                                <span
                                    className="rounded-lg border px-3 py-1.5 text-[11px] font-bold"
                                    style={{ borderColor: draft.accent_color, color: draft.accent_color }}
                                >
                                    Secondary
                                </span>
                            </div>
                        </div>
                    </div>
                </div>

                {/* Simulated B2B Agent Voucher Header */}
                <div className="p-4">
                    <p className="mb-2 text-[11px] font-bold tracking-wider text-slate-500 uppercase">
                        Agent Portal &amp; Printable Voucher Header
                    </p>
                    <div
                        className="flex items-center justify-between rounded-xl p-4 text-white"
                        style={{
                            background: `linear-gradient(90deg, ${draft.primary_color}, ${draft.accent_color})`,
                        }}
                    >
                        <BrandLogo branding={draft} size="sm" darkSurface subtitleOverride="B2B Confirmed Voucher" />
                        <span className="rounded-full bg-emerald-400 px-2.5 py-1 text-[10px] font-extrabold text-slate-950 uppercase">
                            Confirmed
                        </span>
                    </div>
                </div>
            </div>
        </div>
    );
}
