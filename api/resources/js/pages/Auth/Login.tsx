import { Head } from '@inertiajs/react';

import { LoginCard } from '../../components/LoginCard';
import { LoginHeader, LoginHero } from '../../components/LoginHero';
import { useBrandTheme } from '../../lib/branding';

const HERO_IMG =
    'https://images.unsplash.com/photo-1582719508461-905c673771fd?auto=format&fit=crop&w=1600&q=80';

export default function Login() {
    const branding = useBrandTheme();
    return (
        <>
            <Head title={`Sign in — ${branding.brand_name} Partner Portal`} />

            <div className="flex min-h-screen flex-col bg-[#f4f7fc] text-slate-900">
                <LoginHeader />

                <main className="relative flex flex-1 items-center overflow-hidden bg-gradient-to-br from-[#13294b] via-[#1b3b6f] to-[#0f223d]">
                    <div
                        className="absolute inset-0 bg-cover bg-center opacity-55"
                        style={{ backgroundImage: `url('${HERO_IMG}')` }}
                    />
                    <div className="absolute inset-0 bg-gradient-to-r from-[#0b1b34]/90 via-[#10294e]/65 to-[#163664]/45" />
                    <svg
                        viewBox="0 0 1440 160"
                        preserveAspectRatio="none"
                        className="pointer-events-none absolute right-0 bottom-0 left-0 z-10 h-20 w-full text-[#f4f7fc] sm:h-28"
                    >
                        <path
                            fill="currentColor"
                            d="M0,70 C360,165 760,165 1120,90 C1280,55 1380,40 1440,35 L1440,160 L0,160 Z"
                        />
                    </svg>

                    <div className="relative z-20 mx-auto grid w-full max-w-7xl items-center gap-10 px-6 py-12 lg:grid-cols-12 lg:py-16">
                        <LoginHero />
                        <div className="lg:col-span-5">
                            <LoginCard />
                        </div>
                    </div>
                </main>
            </div>
        </>
    );
}
