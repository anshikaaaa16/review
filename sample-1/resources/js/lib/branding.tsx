import { useEffect } from 'react';
import { usePage } from '@inertiajs/react';

import type { BrandConfig, SharedProps } from '../types/models';

export const DEFAULT_BRANDING: BrandConfig = {
    brand_name: 'TripFactory',
    tagline: 'Partner. Grow. Together.',
    logo_url: null,
    primary_color: '#0f2544',
    accent_color: '#1d70d8',
};

export function useBranding(): BrandConfig {
    const page = usePage<SharedProps>();
    const b = page.props.branding;
    return {
        brand_name: b?.brand_name || DEFAULT_BRANDING.brand_name,
        tagline: b?.tagline || DEFAULT_BRANDING.tagline,
        logo_url: b?.logo_url || null,
        primary_color: b?.primary_color || DEFAULT_BRANDING.primary_color,
        accent_color: b?.accent_color || DEFAULT_BRANDING.accent_color,
    };
}

export function applyBrandCSSVars(branding: Pick<BrandConfig, 'primary_color' | 'accent_color'>) {
    if (typeof document === 'undefined') return;
    const root = document.documentElement;
    root.style.setProperty('--brand-primary', branding.primary_color || DEFAULT_BRANDING.primary_color);
    root.style.setProperty('--brand-accent', branding.accent_color || DEFAULT_BRANDING.accent_color);
}

export function useBrandTheme(override?: Pick<BrandConfig, 'primary_color' | 'accent_color'>) {
    const shared = useBranding();
    const primary = override?.primary_color || shared.primary_color;
    const accent = override?.accent_color || shared.accent_color;

    useEffect(() => {
        applyBrandCSSVars({ primary_color: primary, accent_color: accent });
    }, [primary, accent]);

    return shared;
}

export function splitBrandName(name: string): [string, string] {
    const trimmed = name.trim();
    if (!trimmed) return ['Trip', 'Factory'];
    if (trimmed.includes(' ')) {
        const idx = trimmed.indexOf(' ');
        return [trimmed.slice(0, idx), trimmed.slice(idx)];
    }
    const camel = trimmed.match(/^([A-Z][a-z]+)([A-Z].*)$/);
    if (camel) return [camel[1], camel[2]];
    return [trimmed, ''];
}

interface BrandLogoProps {
    branding?: BrandConfig;
    size?: 'sm' | 'md' | 'lg';
    darkSurface?: boolean;
    showTagline?: boolean;
    subtitleOverride?: string;
}

export function BrandLogo({
    branding: propBranding,
    size = 'md',
    darkSurface = false,
    showTagline = true,
    subtitleOverride,
}: BrandLogoProps) {
    const shared = useBranding();
    const b = propBranding ?? shared;
    const [part1, part2] = splitBrandName(b.brand_name);
    const boxSize = size === 'lg' ? 'h-10 w-10' : size === 'sm' ? 'h-8 w-8' : 'h-9 w-9';
    const textSize = size === 'lg' ? 'text-2xl' : size === 'sm' ? 'text-base' : 'text-lg';
    const subText = subtitleOverride ?? b.tagline;

    return (
        <div className="flex items-center gap-3">
            {b.logo_url ? (
                <img
                    src={b.logo_url}
                    alt={b.brand_name}
                    className={`${boxSize} shrink-0 rounded-xl border border-slate-200/60 bg-white object-contain p-1 shadow-sm`}
                />
            ) : (
                <span
                    className={`flex ${boxSize} shrink-0 items-center justify-center rounded-xl text-white shadow-md`}
                    style={{
                        background: `linear-gradient(135deg, ${b.accent_color}, color-mix(in srgb, ${b.accent_color} 72%, #000))`,
                    }}
                >
                    <svg viewBox="0 0 24 24" className="h-5 w-5" fill="currentColor">
                        <path d="M3 10.5A2.5 2.5 0 015.5 8H19a3 3 0 013 3v6h-2v-2H4v2H2V6h2v4.5zM7 6a2 2 0 110 4 2 2 0 010-4z" />
                    </svg>
                </span>
            )}
            <div className="min-w-0">
                <span
                    className={`block ${textSize} leading-none font-extrabold tracking-tight ${
                        darkSurface ? 'text-white' : 'text-[#0f2544] dark:text-white'
                    }`}
                >
                    {part1}
                    {part2 && (
                        <span
                            style={{
                                color: darkSurface
                                    ? `color-mix(in srgb, ${b.accent_color} 55%, #ffffff)`
                                    : b.accent_color,
                            }}
                        >
                            {part2}
                        </span>
                    )}
                </span>
                {showTagline && subText && (
                    <span
                        className={`block truncate text-[10px] font-semibold ${
                            darkSurface ? 'tracking-wider text-blue-200/80 uppercase' : 'text-slate-500 dark:text-slate-300'
                        }`}
                    >
                        {subText}
                    </span>
                )}
            </div>
        </div>
    );
}
