import { Link } from 'react-router-dom';
import { BrandLogo } from '../components/BrandLogo';
import { HotelCollage } from '../components/HotelCollage';
import { useBrand } from '../context/BrandContext';

export function LandingPage() {
    const brand = useBrand();
    return (
        <div className="radiant-canvas min-h-screen text-slate-900">
            <header className="sticky top-0 z-30 border-b border-slate-200/80 bg-white/95 backdrop-blur-md">
                <div className="mx-auto flex max-w-6xl items-center justify-between px-4 py-4 sm:px-6">
                    <BrandLogo size="md" subtitle="B2B Travel Agent Portal" />
                    <Link to="/login" className="rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] px-5 py-2 text-sm font-bold text-white shadow-md shadow-blue-600/25 transition hover:brightness-110">
                        Sign in →
                    </Link>
                </div>
            </header>

            <main className="mx-auto max-w-6xl px-6 py-14 lg:py-20">
                <div className="grid items-center gap-10 lg:grid-cols-12">
                    <div className="lg:col-span-7">
                        <span className="inline-flex items-center gap-2 rounded-full border border-blue-200 bg-white/90 px-3.5 py-1 text-xs font-bold text-[#1d70d8] shadow-xs">
                            <span className="h-2 w-2 rounded-full bg-[#1d70d8]" />
                            {brand.brand_name} B2B Travel Agent Engine
                        </span>
                        <h1 className="mt-5 font-serif text-4xl leading-[1.06] tracking-tight text-[#0f2544] sm:text-6xl">
                            Where travel agencies book{' '}
                            <span className="bg-gradient-to-r from-[#1d70d8] to-[#0ea5e9] bg-clip-text italic text-transparent">
                                guaranteed B2B
                            </span>{' '}
                            hotel allotment.
                        </h1>
                        <p className="mt-5 text-base leading-relaxed text-slate-600 sm:text-lg">
                            Search {brand.brand_name}&apos;s pre-purchased hotel inventory, inspect live monthly room
                            availability calendars, unlock contracted B2B agent rates, and issue instant booking
                            vouchers.
                        </p>
                        <div className="mt-8">
                            <Link to="/login" className="inline-block rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] px-7 py-3.5 text-sm font-bold text-white shadow-lg shadow-blue-600/25 transition hover:brightness-110">
                                Enter Agent Portal
                            </Link>
                        </div>
                    </div>
                    <HotelCollage />
                </div>
            </main>
        </div>
    );
}
