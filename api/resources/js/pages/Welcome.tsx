import { Head, Link, usePage } from '@inertiajs/react';

import { BrandLogo, useBrandTheme } from '../lib/branding';
import type { SharedProps } from '../types/models';

const COLLAGE_CARDS = [
    { title: 'Azure Suite', stars: 4, img: 'https://images.unsplash.com/photo-1618773928121-c32242e63f39?auto=format&fit=crop&w=700&q=80', pos: 'top-0 left-2 z-10 w-[56%]' },
    { title: 'Palm Cove Resort', stars: 5, img: 'https://images.unsplash.com/photo-1582719508461-905c673771fd?auto=format&fit=crop&w=700&q=80', pos: 'top-20 right-0 z-20 w-[60%]' },
    { title: 'Horizon Loft', stars: 5, img: 'https://images.unsplash.com/photo-1590490360182-c33d57733427?auto=format&fit=crop&w=700&q=80', pos: 'bottom-0 left-8 z-30 w-[56%]' },
];

export default function Welcome() {
    const { auth } = usePage<SharedProps>().props;
    const branding = useBrandTheme();
    const dashboardHref =
        auth?.role === 'admin' || auth?.role === 'superadmin'
            ? '/admin/dashboard'
            : auth?.role === 'hotelier'
              ? '/hotelier/dashboard'
              : '/login';

    return (
        <>
            <Head title={`${branding.brand_name} — B2B Hotel Marketplace`} />
            <div className="radiant-canvas min-h-screen text-slate-900">
                <header className="sticky top-0 z-20 border-b border-slate-200/80 bg-white/95 backdrop-blur-md">
                    <div className="mx-auto flex max-w-6xl items-center justify-between px-4 py-4 sm:px-6">
                        <BrandLogo size="md" />
                        <Link
                            href={dashboardHref}
                            className="rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] px-5 py-2 text-sm font-bold text-white shadow-md shadow-blue-600/25 transition hover:brightness-110"
                        >
                            {auth?.user ? 'Open Workspace →' : 'Sign in →'}
                        </Link>
                    </div>
                </header>

                <main className="mx-auto max-w-6xl px-6 py-14 lg:py-20">
                    <div className="grid items-center gap-10 lg:grid-cols-12">
                        <div className="lg:col-span-7">
                            <span className="inline-flex items-center gap-2 rounded-full border border-blue-200 bg-white/90 px-3.5 py-1 text-xs font-bold text-[#1d70d8] shadow-xs">
                                <span className="h-2 w-2 rounded-full bg-[#1d70d8]" />
                                {branding.brand_name} B2B Supply &amp; Rate Engine
                            </span>
                            <h1 className="mt-5 font-serif text-4xl leading-[1.08] tracking-tight text-[#0f2544] sm:text-6xl">
                                Where standout hotels meet{' '}
                                <span className="bg-gradient-to-r from-[#1d70d8] to-[#0ea5e9] bg-clip-text italic text-transparent">
                                    effortless B2B
                                </span>{' '}
                                distribution.
                            </h1>
                            <p className="mt-5 text-base leading-relaxed text-slate-600 sm:text-lg">
                                Build rich hotel profiles, upload galleries, update nightly pricing instantly with zero
                                approval delays, and govern partner supply from one {branding.brand_name} workspace.
                            </p>
                            <div className="mt-8 flex flex-wrap items-center gap-3">
                                <Link
                                    href={dashboardHref}
                                    className="rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] px-7 py-3.5 text-sm font-bold text-white shadow-lg shadow-blue-600/25 transition hover:brightness-110"
                                >
                                    {auth?.user ? 'Launch Dashboard' : `Enter ${branding.brand_name} Portal`}
                                </Link>
                            </div>
                        </div>

                        <div className="relative mx-auto h-[400px] w-full max-w-[460px] sm:h-[430px] lg:col-span-5">
                            {COLLAGE_CARDS.map((card) => (
                                <div
                                    key={card.title}
                                    className={`absolute overflow-hidden rounded-2xl border-4 border-white bg-white shadow-xl shadow-slate-900/15 transition duration-300 hover:z-40 hover:-translate-y-1 ${card.pos}`}
                                >
                                    <img src={card.img} alt={card.title} className="h-36 w-full object-cover sm:h-40" />
                                    <div className="flex items-center justify-between px-3 py-2 text-xs">
                                        <span className="font-semibold text-slate-700">{card.title}</span>
                                        <span className="tracking-tight text-amber-400">{'★'.repeat(card.stars)}</span>
                                    </div>
                                </div>
                            ))}
                        </div>
                    </div>
                </main>
            </div>
        </>
    );
}
