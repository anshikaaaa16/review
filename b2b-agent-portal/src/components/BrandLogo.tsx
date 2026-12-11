import { resolveMediaUrl } from '../lib/api';
import { splitBrandName, useBrand } from '../context/BrandContext';

export function BrandLogo({
    size = 'md',
    darkSurface = false,
    subtitle,
}: {
    size?: 'sm' | 'md' | 'lg';
    darkSurface?: boolean;
    subtitle?: string;
}) {
    const brand = useBrand();
    const [part1, part2] = splitBrandName(brand.brand_name);
    const logoSrc = resolveMediaUrl(brand.logo_url);
    const boxSize = size === 'lg' ? 'h-10 w-10' : size === 'sm' ? 'h-8 w-8' : 'h-9 w-9';
    const textSize = size === 'lg' ? 'text-xl' : size === 'sm' ? 'text-base' : 'text-lg';
    const sub = subtitle ?? brand.tagline;

    return (
        <div className="flex items-center gap-3">
            {logoSrc ? (
                <img
                    src={logoSrc}
                    alt={brand.brand_name}
                    className={`${boxSize} shrink-0 rounded-xl border border-white/15 bg-white object-contain p-1 shadow-sm`}
                />
            ) : (
                <span
                    className={`flex ${boxSize} shrink-0 items-center justify-center rounded-xl text-white shadow-md`}
                    style={{
                        background: `linear-gradient(135deg, ${brand.accent_color}, color-mix(in srgb, ${brand.accent_color} 72%, #000))`,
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
                        darkSurface ? 'text-white' : 'text-[#0f2544]'
                    }`}
                >
                    {part1}
                    {part2 && (
                        <span
                            style={{
                                color: darkSurface
                                    ? `color-mix(in srgb, ${brand.accent_color} 55%, #ffffff)`
                                    : brand.accent_color,
                            }}
                        >
                            {part2}
                        </span>
                    )}
                </span>
                {sub && (
                    <span
                        className={`block truncate text-[10px] font-bold ${
                            darkSurface ? 'tracking-widest text-blue-200/80 uppercase' : 'font-semibold text-slate-500'
                        }`}
                    >
                        {sub}
                    </span>
                )}
            </div>
        </div>
    );
}
