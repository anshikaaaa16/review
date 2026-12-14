import { Link } from '@inertiajs/react';

import { BrandLogo, useBranding } from '../lib/branding';

export function LoginHeader() {
    return (
        <header className="relative z-20 border-b border-slate-200/80 bg-white/95 backdrop-blur-sm">
            <div className="mx-auto flex max-w-7xl items-center justify-between px-6 py-3.5">
                <Link href="/">
                    <BrandLogo size="lg" />
                </Link>

                <div className="flex items-center gap-2 rounded-full border border-blue-100 bg-blue-50/70 px-3.5 py-1.5 text-xs font-semibold text-[#0f2544]">
                    <svg viewBox="0 0 24 24" className="h-4 w-4 text-[#1d70d8]" fill="none" stroke="currentColor" strokeWidth="2">
                        <path strokeLinecap="round" strokeLinejoin="round" d="M12 3l7 4v5c0 5-3.5 8.5-7 9-3.5-.5-7-4-7-9V7l7-4z" />
                        <path strokeLinecap="round" strokeLinejoin="round" d="M9 12l2 2 4-4" />
                    </svg>
                    <span>Secure B2B Portal</span>
                </div>
            </div>
        </header>
    );
}

export function LoginHero() {
    const branding = useBranding();
    return (
        <div className="text-white lg:col-span-7">
            <h1 className="text-4xl leading-tight font-extrabold tracking-tight sm:text-5xl">
                Welcome to
                <span className="mt-1 block">
                    <span className="text-[#6cb4ff]">{branding.brand_name}</span> Partner Portal
                </span>
            </h1>
            <p className="mt-4 max-w-xl text-base leading-relaxed text-blue-100/95 sm:text-lg">
                Manage your hotel business, streamline rates &amp; B2B allotment, and grow with us.
            </p>

            <div className="mt-10 grid max-w-xl grid-cols-3 divide-x divide-white/25 text-center">
                <div className="px-3">
                    <svg viewBox="0 0 24 24" className="mx-auto h-7 w-7 text-white" fill="none" stroke="currentColor" strokeWidth="1.8">
                        <path strokeLinecap="round" strokeLinejoin="round" d="M3 21h18M5 21V7l7-4 7 4v14M9 10h2m4 0h2M9 14h2m4 0h2" />
                    </svg>
                    <p className="mt-2.5 text-xs font-semibold text-blue-50 sm:text-sm">
                        Manage
                        <br />
                        Your Properties
                    </p>
                </div>
                <div className="px-3">
                    <svg viewBox="0 0 24 24" className="mx-auto h-7 w-7 text-white" fill="none" stroke="currentColor" strokeWidth="1.8">
                        <path strokeLinecap="round" strokeLinejoin="round" d="M4 19h16M7 15v-3m4 3V9m4 6v-5m4 5V6" />
                    </svg>
                    <p className="mt-2.5 text-xs font-semibold text-blue-50 sm:text-sm">
                        Track
                        <br />
                        Performance
                    </p>
                </div>
                <div className="px-3">
                    <svg viewBox="0 0 24 24" className="mx-auto h-7 w-7 text-white" fill="none" stroke="currentColor" strokeWidth="1.8">
                        <path strokeLinecap="round" strokeLinejoin="round" d="M13 7h8m0 0v8m0-8l-8 8-4-4-6 6" />
                    </svg>
                    <p className="mt-2.5 text-xs font-semibold text-blue-50 sm:text-sm">
                        Grow
                        <br />
                        Your Business
                    </p>
                </div>
            </div>
        </div>
    );
}
