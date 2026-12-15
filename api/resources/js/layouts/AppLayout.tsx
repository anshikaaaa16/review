import { Link, router, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { useEffect, useState } from 'react';

import { ConfirmDialog } from '../components/ConfirmDialog';
import { SidebarNav } from '../components/SidebarNav';
import { splitBrandName, useBrandTheme } from '../lib/branding';
import type { SharedProps } from '../types/models';

interface AppLayoutProps {
    title: string;
    subtitle?: string;
    actions?: ReactNode;
    children: ReactNode;
}

// Module-level sync guard so returning from pgAdmin/psql triggers at most 1 silent reload (never 2-3 hits).
let lastVisibilitySyncAt = Date.now();
let visibilityReloadInFlight = false;

export function AppLayout({ title, subtitle, actions, children }: AppLayoutProps) {
    const page = usePage<SharedProps>();
    const branding = useBrandTheme();
    const [brand1, brand2] = splitBrandName(branding.brand_name);
    const auth = page.props.auth;
    const role = auth?.role ?? '';
    const permissions = auth?.permissions ?? [];
    const isSuperAdmin = role === 'superadmin';
    const canManageUsers = isSuperAdmin || permissions.includes('admin.view') || permissions.includes('role.view');
    const isAdmin = role !== 'hotelier' && role !== 'agent' && role !== '';
    const canManageBranding = isSuperAdmin || permissions.includes('branding.manage');
    const canViewAudit = isSuperAdmin || permissions.includes('audit.view');
    const user = auth?.user ?? null;
    const flashSuccess = typeof page.flash?.success === 'string' ? page.flash.success : null;
    const [confirmSignOut, setConfirmSignOut] = useState(false);
    const [signingOut, setSigningOut] = useState(false);
    const [mobileMenuOpen, setMobileMenuOpen] = useState(false);
    const [navLoading, setNavLoading] = useState(false);
    const [darkMode, setDarkMode] = useState(() =>
        typeof window !== 'undefined' ? window.localStorage.getItem('tf_theme') === 'dark' : false,
    );

    useEffect(() => {
        const offStart = router.on('start', () => setNavLoading(true));
        const offFinish = router.on('finish', () => setNavLoading(false));
        return () => {
            offStart();
            offFinish();
        };
    }, []);

    // Automatically re-sync live DB changes once when switching back to this tab (debounced, single listener).
    useEffect(() => {
        const onVisibility = () => {
            if (document.visibilityState !== 'visible') return;
            if (visibilityReloadInFlight || document.querySelector('[role="dialog"]')) return;
            const now = Date.now();
            if (now - lastVisibilitySyncAt < 15000) return;
            lastVisibilitySyncAt = now;
            visibilityReloadInFlight = true;
            router.reload({
                onFinish: () => {
                    visibilityReloadInFlight = false;
                },
            });
        };
        document.addEventListener('visibilitychange', onVisibility);
        return () => document.removeEventListener('visibilitychange', onVisibility);
    }, []);

    useEffect(() => {
        document.documentElement.classList.toggle('dark', darkMode);
        window.localStorage.setItem('tf_theme', darkMode ? 'dark' : 'light');
    }, [darkMode]);

    function handleSignOut() {
        setSigningOut(true);
        router.post('/logout', {}, { onFinish: () => setSigningOut(false) });
    }

    const userInitial = (user?.name?.trim().charAt(0) || 'U').toUpperCase();

    return (
        <div className="radiant-canvas flex min-h-screen w-full overflow-x-hidden text-slate-900">
            {navLoading && <div className="tf-loading-bar" aria-hidden="true" />}

            <SidebarNav
                isAdmin={isAdmin}
                isSuperAdmin={canManageUsers}
                permissions={permissions}
                canManageBranding={canManageBranding}
                canViewAudit={canViewAudit}
                fullUrl={page.url}
                mobileOpen={mobileMenuOpen}
                onCloseMobile={() => setMobileMenuOpen(false)}
            />

            <div className="flex min-w-0 flex-1 flex-col">
                <header className="sticky top-0 z-20 flex flex-wrap items-center justify-between gap-3 border-b border-slate-200/80 bg-white/95 px-5 py-4 text-sm text-slate-700 shadow-xs backdrop-blur-md sm:px-8">
                    <div className="flex items-center gap-3">
                        <button
                            type="button"
                            onClick={() => setMobileMenuOpen(true)}
                            className="cursor-pointer rounded-xl border border-slate-200 bg-slate-50 p-2 text-[#0f2544] hover:bg-blue-50 lg:hidden dark:border-slate-700 dark:bg-slate-800 dark:text-white"
                            aria-label="Open menu"
                        >
                            <svg viewBox="0 0 24 24" className="h-5 w-5" fill="none" stroke="currentColor" strokeWidth="2">
                                <path strokeLinecap="round" strokeLinejoin="round" d="M4 6h16M4 12h16M4 18h16" />
                            </svg>
                        </button>
                        <span className="text-base font-extrabold tracking-tight text-[#0f2544] sm:text-lg dark:text-white">
                            {brand1}
                            {brand2 && <span className="text-[#1d70d8] dark:text-[#6cb4ff]">{brand2}</span>}{' '}
                            <span className="font-semibold text-slate-500 dark:text-slate-300">
                                · {isAdmin ? 'Admin Console' : 'Hotel Partner Portal'}
                            </span>
                        </span>
                        <span
                            className={`hidden rounded-full px-3 py-1 text-[11px] font-bold tracking-wide text-white uppercase sm:inline-block ${
                                isAdmin ? 'bg-[#0f2544] dark:bg-[#1d70d8]' : 'bg-[#1d70d8]'
                            }`}
                        >
                            {user?.name ? `${user.name} · ${role}` : role}
                        </span>
                    </div>

                    <div className="flex flex-wrap items-center gap-2 sm:gap-2.5">
                        {canManageUsers && (
                            <Link
                                href="/admin/users"
                                className={`inline-flex items-center gap-1.5 rounded-xl border px-2.5 py-1.5 text-xs font-bold transition sm:px-3 sm:py-2 ${
                                    page.url.startsWith('/admin/users') || page.url.startsWith('/admin/admins') || page.url.startsWith('/admin/roles')
                                        ? 'border-[#1d70d8] bg-[#1d70d8] text-white'
                                        : 'border-slate-200 bg-slate-50 text-slate-700 hover:border-blue-300 hover:bg-blue-50 dark:border-white/15 dark:bg-white/10 dark:text-slate-100'
                                }`}
                            >
                                <svg viewBox="0 0 24 24" className="h-4 w-4" fill="none" stroke="currentColor" strokeWidth="2">
                                    <path strokeLinecap="round" strokeLinejoin="round" d="M12 3l7 4v5c0 5-3.5 8.5-7 9-3.5-.5-7-4-7-9V7l7-4z" />
                                </svg>
                                <span className="hidden sm:inline">Users &amp; Access</span>
                            </Link>
                        )}
                        {canManageBranding && (
                            <Link
                                href="/admin/branding"
                                className={`inline-flex items-center gap-1.5 rounded-xl border px-2.5 py-1.5 text-xs font-bold transition sm:px-3 sm:py-2 ${
                                    page.url.startsWith('/admin/branding')
                                        ? 'border-[#1d70d8] bg-[#1d70d8] text-white'
                                        : 'border-slate-200 bg-slate-50 text-slate-700 hover:border-blue-300 hover:bg-blue-50 dark:border-white/15 dark:bg-white/10 dark:text-slate-100'
                                }`}
                            >
                                <svg viewBox="0 0 24 24" className="h-4 w-4" fill="none" stroke="currentColor" strokeWidth="2">
                                    <path strokeLinecap="round" strokeLinejoin="round" d="M7 21a4 4 0 01-4-4V5a2 2 0 012-2h4a2 2 0 012 2v12a4 4 0 01-4 4zm0 0h12a2 2 0 002-2v-4a2 2 0 00-2-2h-2.343M11 7.343l1.657-1.657a2 2 0 012.828 0l2.829 2.829a2 2 0 010 2.828l-8.486 8.485M7 17h.01" />
                                </svg>
                                <span className="hidden sm:inline">Brand</span>
                            </Link>
                        )}

                        <button
                            type="button"
                            onClick={() => setDarkMode((prev) => !prev)}
                            title={darkMode ? 'Switch to Light Mode' : 'Switch to Dark Mode'}
                            aria-label={darkMode ? 'Switch to Light Mode' : 'Switch to Dark Mode'}
                            className="inline-flex cursor-pointer items-center gap-1.5 rounded-xl border border-slate-200 bg-slate-50 px-2.5 py-1.5 text-xs font-semibold text-slate-700 transition hover:border-blue-300 hover:bg-blue-50 sm:px-3 sm:py-2 dark:border-white/15 dark:bg-white/10 dark:text-slate-100"
                        >
                            {darkMode ? (
                                <svg viewBox="0 0 24 24" className="h-4 w-4 text-amber-400" fill="none" stroke="currentColor" strokeWidth="2">
                                    <circle cx="12" cy="12" r="4" />
                                    <path strokeLinecap="round" d="M12 2v2m0 16v2M4.93 4.93l1.41 1.41m11.32 11.32l1.41 1.41M2 12h2m16 0h2M4.93 19.07l1.41-1.41m11.32-11.32l1.41-1.41" />
                                </svg>
                            ) : (
                                <svg viewBox="0 0 24 24" className="h-4 w-4 text-[#0f2544]" fill="none" stroke="currentColor" strokeWidth="2">
                                    <path strokeLinecap="round" strokeLinejoin="round" d="M21 12.79A9 9 0 1111.21 3 7 7 0 0021 12.79z" />
                                </svg>
                            )}
                            <span className="hidden md:inline">{darkMode ? 'Light' : 'Dark'}</span>
                        </button>

                        {user && (
                            <Link
                                href="/account"
                                title={`${user.name} (${user.email}) — Account & Password Settings`}
                                className={`inline-flex items-center gap-2 rounded-xl border px-2.5 py-1.5 transition ${
                                    page.url.startsWith('/account') || page.url.startsWith('/hotelier/profile')
                                        ? 'border-[#1d70d8] bg-blue-50 text-[#1d70d8]'
                                        : 'border-slate-200 bg-slate-50 text-slate-700 hover:border-blue-300 hover:bg-blue-50 dark:border-white/15 dark:bg-white/10 dark:text-slate-100'
                                }`}
                            >
                                <span className="flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-gradient-to-br from-[#1d70d8] to-[#0f2544] text-[11px] font-bold text-white sm:h-7 sm:w-7 sm:text-xs">
                                    {userInitial}
                                </span>
                                <span className="max-w-[140px] truncate text-xs font-bold">{user.name}</span>
                            </Link>
                        )}

                        <button
                            type="button"
                            onClick={() => setConfirmSignOut(true)}
                            className="cursor-pointer rounded-xl border border-[#1d70d8]/30 bg-blue-50 px-4 py-2 text-sm font-semibold text-[#1d70d8] transition hover:bg-[#1d70d8] hover:text-white dark:border-white/20 dark:bg-white/10 dark:text-[#6cb4ff]"
                        >
                            Sign out
                        </button>
                    </div>
                </header>

                <ConfirmDialog
                    open={confirmSignOut}
                    tone="primary"
                    title={`Sign out of ${branding.brand_name}?`}
                    message="Are you sure you want to sign out? You will need to log in again to access your workspace."
                    confirmLabel="Yes, Sign out"
                    cancelLabel="Stay signed in"
                    processing={signingOut}
                    onConfirm={handleSignOut}
                    onCancel={() => setConfirmSignOut(false)}
                />

                <main key={page.url} className="tf-page-enter mx-auto w-full max-w-[1440px] flex-1 px-4 py-5 sm:px-6 sm:py-6 lg:px-8">
                    {flashSuccess && (
                        <div className="mb-4 rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm font-semibold text-emerald-800 shadow-xs">
                            {flashSuccess}
                        </div>
                    )}

                    {(title || actions) && (
                        <div className="mb-6 flex flex-col justify-between gap-3 sm:flex-row sm:items-center">
                            <div className="min-w-0">
                                <h1 className="text-xl font-extrabold tracking-tight text-[#0f2544] sm:text-2xl">
                                    {title}
                                </h1>
                                {subtitle && <p className="mt-0.5 text-xs text-slate-500 sm:text-sm">{subtitle}</p>}
                            </div>
                            {actions && <div className="flex flex-wrap items-center gap-2">{actions}</div>}
                        </div>
                    )}

                    {children}
                </main>

                {navLoading && (
                    <div className="pointer-events-none fixed right-5 bottom-5 z-50 flex items-center gap-2.5 rounded-2xl border border-white/20 bg-[#0f2544] px-4 py-2.5 text-xs font-bold text-white shadow-xl">
                        <span className="h-4 w-4 animate-spin rounded-full border-2 border-white/30 border-t-white" />
                        <span>Loading workspace...</span>
                    </div>
                )}
            </div>
        </div>
    );
}
