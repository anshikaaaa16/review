import { createContext, useContext, useEffect, useState, type ReactNode } from 'react';
import { api } from '../lib/api';

export interface BrandConfig {
    brand_name: string;
    tagline: string;
    logo_url: string | null;
    primary_color: string;
    accent_color: string;
}

export const DEFAULT_BRAND: BrandConfig = {
    brand_name: 'TripFactory',
    tagline: 'Partner. Grow. Together.',
    logo_url: null,
    primary_color: '#0f2544',
    accent_color: '#1d70d8',
};

const BrandContext = createContext<BrandConfig>(DEFAULT_BRAND);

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

export function BrandProvider({ children }: { children: ReactNode }) {
    const [brand, setBrand] = useState<BrandConfig>(DEFAULT_BRAND);

    useEffect(() => {
        let active = true;
        api.branding()
            .then((res) => {
                if (!active || !res.branding) return;
                setBrand({
                    brand_name: res.branding.brand_name || DEFAULT_BRAND.brand_name,
                    tagline: res.branding.tagline || DEFAULT_BRAND.tagline,
                    logo_url: res.branding.logo_url || null,
                    primary_color: res.branding.primary_color || DEFAULT_BRAND.primary_color,
                    accent_color: res.branding.accent_color || DEFAULT_BRAND.accent_color,
                });
            })
            .catch(() => {
                // Keep defaults cleanly if backend is temporarily unreachable
            });
        return () => {
            active = false;
        };
    }, []);

    useEffect(() => {
        const root = document.documentElement;
        root.style.setProperty('--brand-primary', brand.primary_color);
        root.style.setProperty('--brand-accent', brand.accent_color);
        root.style.setProperty('--tf-navy', brand.primary_color);
        root.style.setProperty('--tf-blue', brand.accent_color);
        document.title = `${brand.brand_name} — B2B Travel Agent Portal`;
    }, [brand]);

    return <BrandContext.Provider value={brand}>{children}</BrandContext.Provider>;
}

export function useBrand() {
    return useContext(BrandContext);
}
