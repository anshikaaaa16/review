import { useEffect, useState, type ReactNode } from 'react';
import { Link, useLocation, useNavigate } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import { useBrand } from '../context/BrandContext';
import { subscribeApiLoading } from '../lib/api';
import { BrandLogo } from './BrandLogo';
import { ConfirmDialog } from './ConfirmDialog';

export function PortalLayout({ children }: { children: ReactNode }) {
    const { user, agency, stats, logout } = useAuth();
    const brand = useBrand();
    const { pathname } = useLocation();
    const navigate = useNavigate();
    const [signOutOpen, setSignOutOpen] = useState(false);
    const [apiBusy, setApiBusy] = useState(false);
    const [dark, setDark] = useState(() => localStorage.getItem('tf_agent_theme') === 'dark');

    useEffect(() => subscribeApiLoading(setApiBusy), []);

    useEffect(() => {
        document.documentElement.classList.toggle('dark', dark);
        localStorage.setItem('tf_agent_theme', dark ? 'dark' : 'light');
    }, [dark]);

    async function handleSignOut() {
        await logout();
        setSignOutOpen(false);
        navigate('/login');
    }

    return (
        <div className="min-h-screen">
            {apiBusy && <div className="tf-loading-bar no-print" aria-hidden="true" />}
            <header className="no-print sticky top-0 z-30 border-b border-white/10 bg-gradient-to-r from-[#0f2544] via-[#122c52] to-[#0e2240] text-white shadow-lg">
                <div className="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-4 px-4 py-3.5 sm:px-6">
                    <div className="flex items-center gap-6">
                        <Link to="/">
                            <BrandLogo size="lg" darkSurface subtitle="B2B Travel Agent Portal" />
                        </Link>

                        <nav className="flex items-center gap-1.5">
                            <Link
                                to="/"
                                className={`rounded-xl px-3.5 py-2 text-sm font-semibold transition ${
                                    pathname === '/' || pathname.startsWith('/hotels')
                                        ? 'bg-[#1d70d8] text-white shadow-sm'
                                        : 'text-blue-100/85 hover:bg-white/10 hover:text-white'
                                }`}
                            >
                                Search Hotels
                            </Link>
                            <Link
                                to="/bookings"
                                className={`flex items-center gap-2 rounded-xl px-3.5 py-2 text-sm font-semibold transition ${
                                    pathname.startsWith('/bookings')
                                        ? 'bg-[#1d70d8] text-white shadow-sm'
                                        : 'text-blue-100/85 hover:bg-white/10 hover:text-white'
                                }`}
                            >
                                <span>My Bookings</span>
                                {stats && stats.confirmed_bookings > 0 && (
                                    <span className="rounded-full bg-white/20 px-2 py-0.5 text-[11px] font-bold">
                                        {stats.confirmed_bookings}
                                    </span>
                                )}
                            </Link>
                            <Link
                                to="/account"
                                className={`rounded-xl px-3.5 py-2 text-sm font-semibold transition ${
                                    pathname.startsWith('/account')
                                        ? 'bg-[#1d70d8] text-white shadow-sm'
                                        : 'text-blue-100/85 hover:bg-white/10 hover:text-white'
                                }`}
                            >
                                Account Settings
                            </Link>
                        </nav>
                    </div>

                    <div className="flex items-center gap-3">
                        <Link to="/account" className="hidden rounded-xl px-2.5 py-1 text-right transition hover:bg-white/10 sm:block" title="Account & Password Settings">
                            <p className="text-xs font-bold text-white">{agency?.agency_name ?? user?.name}</p>
                            <p className="text-[11px] text-blue-200/80">{user?.email}</p>
                        </Link>
                        <button
                            type="button"
                            onClick={() => setDark((d) => !d)}
                            title={dark ? 'Switch to light mode' : 'Switch to dark mode'}
                            className="cursor-pointer rounded-xl border border-white/15 bg-white/10 px-3 py-2 text-xs font-bold text-white hover:bg-white/20"
                        >
                            {dark ? '☀️ Light' : '🌙 Dark'}
                        </button>
                        <button
                            type="button"
                            onClick={() => setSignOutOpen(true)}
                            className="cursor-pointer rounded-xl border border-rose-400/40 bg-rose-500/20 px-3.5 py-2 text-xs font-bold text-rose-100 hover:bg-rose-500/35"
                        >
                            Sign Out
                        </button>
                    </div>
                </div>
            </header>

            <main key={pathname} className="tf-page-enter mx-auto max-w-7xl px-4 py-6 sm:px-6">{children}</main>

            {apiBusy && (
                <div className="no-print pointer-events-none fixed right-5 bottom-5 z-50 flex items-center gap-2.5 rounded-2xl border border-white/20 bg-[#0f2544] px-4 py-2.5 text-xs font-bold text-white shadow-xl">
                    <span className="h-4 w-4 animate-spin rounded-full border-2 border-white/30 border-t-white" />
                    <span>Syncing live rates...</span>
                </div>
            )}

            <ConfirmDialog
                open={signOutOpen}
                title="Sign Out of Agent Portal?"
                message={`Your B2B API session token will be revoked on the ${brand.brand_name} server.`}
                confirmLabel="Sign Out"
                onCancel={() => setSignOutOpen(false)}
                onConfirm={handleSignOut}
            />
        </div>
    );
}
