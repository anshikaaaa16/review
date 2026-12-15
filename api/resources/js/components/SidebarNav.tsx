import { Link } from '@inertiajs/react';

import { BrandLogo, useBranding } from '../lib/branding';
import { buildUsersNavHref, useTablePageSize } from '../store/appStore';

interface Props {
    isAdmin: boolean;
    isSuperAdmin?: boolean;
    permissions?: string[];
    canManageBranding?: boolean;
    canViewAudit?: boolean;
    fullUrl: string;
    mobileOpen?: boolean;
    onCloseMobile?: () => void;
}

const ICONS = {
    dashboard: 'M4 5a1 1 0 011-1h5v7H4V5zm10-1h5a1 1 0 011 1v4h-6V4zM4 14h6v6H5a1 1 0 01-1-1v-5zm10-2h6v7a1 1 0 01-1 1h-5v-8z',
    users: 'M17 20h5v-2a4 4 0 00-4-4h-1m-4 6H2v-2a4 4 0 014-4h5a4 4 0 014 4v2zm-6-9a4 4 0 110-8 4 4 0 010 8zm9 1a3 3 0 100-6 3 3 0 000 6z',
    hotels: 'M3 21h18M5 21V7l7-4 7 4v14M9 9h2m4 0h2M9 13h2m4 0h2M11 21v-4h2v4',
    bookings: 'M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z',
    agents: 'M21 13.255A23.931 23.931 0 0112 15c-3.183 0-6.22-.62-9-1.745M16 6V4a2 2 0 00-2-2h-4a2 2 0 00-2 2v2m4 6h.01M5 20h14a2 2 0 002-2V8a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z',
    purchase: 'M3 3h2l.4 2M7 13h10l4-8H5.4M7 13L5.4 5M7 13l-2.293 2.293c-.63.63-.184 1.707.707 1.707H17m0 0a2 2 0 100 4 2 2 0 000-4zm-8 2a2 2 0 11-4 0 2 2 0 014 0z',
    shield: 'M12 3l7 4v5c0 5-3.5 8.5-7 9-3.5-.5-7-4-7-9V7l7-4z',
    audit: 'M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2m-6 9l2 2 4-4',
    palette: 'M7 21a4 4 0 01-4-4V5a2 2 0 012-2h4a2 2 0 012 2v12a4 4 0 01-4 4zm0 0h12a2 2 0 002-2v-4a2 2 0 00-2-2h-2.343M11 7.343l1.657-1.657a2 2 0 012.828 0l2.829 2.829a2 2 0 010 2.828l-8.486 8.485M7 17h.01',
    profile: 'M12 12a4 4 0 100-8 4 4 0 000 8zm-7 9a7 7 0 0114 0',
};

function NavIcon({ path }: { path: string }) {
    return (
        <svg viewBox="0 0 24 24" className="h-4 w-4 shrink-0" fill="none" stroke="currentColor" strokeWidth="1.9">
            <path strokeLinecap="round" strokeLinejoin="round" d={path} />
        </svg>
    );
}

export function SidebarNav({ isAdmin, isSuperAdmin = false, permissions = [], canManageBranding = false, canViewAudit = false, fullUrl, mobileOpen = false, onCloseMobile }: Props) {
    const branding = useBranding();
    const [usersPerPage] = useTablePageSize('users');
    const usersHref = buildUsersNavHref(usersPerPage);
    const currentPath = fullUrl.split('?')[0];
    const inHotels = currentPath.startsWith('/hotels') || currentPath.startsWith('/admin/master-data');
    const isBuilder = /^\/hotels\/\d+/.test(currentPath);

    const has = (perm: string) => permissions.includes(perm);
    const canViewHoteliers = has('hotelier.view');
    const canViewAgents = has('agent.view');
    const canViewHotels = has('hotel.view');
    const canCreateHotels = has('hotel.create');
    const canViewBookings = has('booking.view');

    const subLinks = isAdmin
        ? [
              ...(canViewHotels ? [{ label: 'Hotels', href: '/hotels', active: fullUrl === '/hotels' }] : []),
              ...(canCreateHotels ? [{ label: 'Add New Hotel', href: '/hotels?new=1', active: fullUrl === '/hotels?new=1' }] : []),
              ...(canViewHotels
                  ? [
                        { label: 'Hotel Amenities', href: '/admin/master-data?tab=amenities', active: fullUrl.includes('tab=amenities') },
                        {
                            label: 'Hotel Types',
                            href: '/admin/master-data?tab=hotel-types',
                            active: fullUrl.includes('tab=hotel-types') || (currentPath === '/admin/master-data' && !fullUrl.includes('tab=')),
                        },
                        { label: 'Hotel Badges', href: '/admin/master-data?tab=badges', active: fullUrl.includes('tab=badges') },
                        { label: 'Traveller Types', href: '/admin/master-data?tab=traveller-types', active: fullUrl.includes('tab=traveller-types') },
                    ]
                  : []),
          ]
        : [
              ...(canViewHotels ? [{ label: 'My Hotels', href: '/hotels', active: fullUrl === '/hotels' }] : []),
              ...(canCreateHotels ? [{ label: 'Add New Hotel', href: '/hotels?new=1', active: fullUrl === '/hotels?new=1' }] : []),
          ];

    const mainCls = (active: boolean) =>
        `mx-2.5 flex items-center gap-2.5 rounded-xl px-3.5 py-2.5 font-medium transition ${
            active
                ? 'bg-gradient-to-r from-[#1d70d8] to-[#2e85ee] text-white font-semibold shadow-md shadow-blue-950/40'
                : 'text-blue-100/80 hover:bg-white/10 hover:text-white'
        }`;

    const navContent = (
        <aside className="flex h-full w-64 shrink-0 flex-col bg-gradient-to-b from-[#0f2544] via-[#122c52] to-[#0b1b34] text-blue-100 shadow-xl select-none">
            <div className="flex items-center justify-between border-b border-white/10 px-4 py-4">
                <Link href={isAdmin ? '/admin/dashboard' : '/hotelier/dashboard'} onClick={onCloseMobile}>
                    <BrandLogo darkSurface />
                </Link>
                {onCloseMobile && (
                    <button type="button" onClick={onCloseMobile} className="cursor-pointer rounded-lg p-1.5 text-blue-200 hover:bg-white/10 lg:hidden" aria-label="Close">
                        ✕
                    </button>
                )}
            </div>

            <nav className="flex-1 space-y-1 overflow-y-auto py-3 text-[13px]">
                <Link href={isAdmin ? '/admin/dashboard' : '/hotelier/dashboard'} onClick={onCloseMobile} className={mainCls(currentPath === '/admin/dashboard' || currentPath === '/hotelier/dashboard')}>
                    <NavIcon path={ICONS.dashboard} /><span>Dashboard</span>
                </Link>
                {isSuperAdmin && (
                    <Link
                        href={usersHref}
                        onClick={onCloseMobile}
                        className={mainCls(
                            currentPath.startsWith('/admin/users') ||
                                currentPath.startsWith('/admin/admins') ||
                                currentPath.startsWith('/admin/roles'),
                        )}
                    >
                        <NavIcon path={ICONS.shield} /><span>Users &amp; Access</span>
                    </Link>
                )}
                {isAdmin && (
                    <>
                        {canViewHoteliers && (
                            <Link href="/admin/hoteliers" onClick={onCloseMobile} className={mainCls(currentPath.startsWith('/admin/hoteliers'))}>
                                <NavIcon path={ICONS.users} /><span>Hoteliers</span>
                            </Link>
                        )}
                        {canViewAgents && (
                            <Link href="/admin/agents" onClick={onCloseMobile} className={mainCls(currentPath.startsWith('/admin/agents'))}>
                                <NavIcon path={ICONS.agents} /><span>Travel Agents</span>
                            </Link>
                        )}
                        {canViewHotels && (
                            <Link href="/admin/purchases" onClick={onCloseMobile} className={mainCls(currentPath.startsWith('/admin/purchases'))}>
                                <NavIcon path={ICONS.purchase} /><span>Buy Hotel Inventory</span>
                            </Link>
                        )}
                        {canViewBookings && (
                            <Link href="/admin/bookings" onClick={onCloseMobile} className={mainCls(currentPath.startsWith('/admin/bookings'))}>
                                <NavIcon path={ICONS.bookings} /><span>B2B Bookings</span>
                            </Link>
                        )}
                        {canViewAudit && (
                            <Link href="/admin/audit-logs" onClick={onCloseMobile} className={mainCls(currentPath.startsWith('/admin/audit-logs'))}>
                                <NavIcon path={ICONS.audit} /><span>Audit Trail</span>
                            </Link>
                        )}
                    </>
                )}
                {canViewHotels && (
                    <div>
                        <Link href="/hotels" onClick={onCloseMobile} className={mainCls(inHotels)}>
                            <NavIcon path={ICONS.hotels} /><span>Hotels</span>
                        </Link>
                        {inHotels && subLinks.length > 0 && (
                            <div className="mx-2.5 mt-1 rounded-xl bg-white/5 py-1.5">
                                {subLinks.map((sub) => (
                                    <Link key={sub.href} href={sub.href} onClick={onCloseMobile} className={`block px-4 py-1.5 text-xs transition ${sub.active ? 'font-bold text-[#6cb4ff]' : 'text-blue-100/75 hover:text-white'}`}>
                                        {sub.label}
                                    </Link>
                                ))}
                                {isBuilder && <span className="block px-4 py-1.5 text-xs font-bold text-[#6cb4ff]">Hotel Builder</span>}
                            </div>
                        )}
                    </div>
                )}
                {!isAdmin && canViewBookings && (
                    <Link href="/hotelier/bookings" onClick={onCloseMobile} className={mainCls(currentPath.startsWith('/hotelier/bookings'))}>
                        <NavIcon path={ICONS.bookings} /><span>Allotment Bookings</span>
                    </Link>
                )}

                <div className="mx-3 pt-3 pb-1">
                    <p className="border-t border-white/10 pt-3 text-[10px] font-bold tracking-widest text-blue-200/60 uppercase">
                        Settings
                    </p>
                </div>
                {canManageBranding && (
                    <Link href="/admin/branding" onClick={onCloseMobile} className={mainCls(currentPath.startsWith('/admin/branding'))}>
                        <NavIcon path={ICONS.palette} /><span>Brand Settings</span>
                    </Link>
                )}
                <Link
                    href="/account"
                    onClick={onCloseMobile}
                    className={mainCls(currentPath.startsWith('/account') || currentPath.startsWith('/hotelier/profile'))}
                >
                    <NavIcon path={ICONS.profile} /><span>Account &amp; Password</span>
                </Link>
            </nav>

            <div className="m-3 rounded-xl border border-white/10 bg-white/5 p-3 text-[11px] text-blue-100/80">
                <p className="font-bold text-white">{branding.brand_name} Partner Hub</p>
                <p className="mt-0.5 leading-snug text-blue-200/75">Secure B2B rates, rich media &amp; live allotment.</p>
            </div>
        </aside>
    );

    return (
        <>
            <div className="hidden lg:sticky lg:top-0 lg:block lg:h-screen">{navContent}</div>
            {mobileOpen && (
                <div className="fixed inset-0 z-40 flex lg:hidden">
                    <div className="fixed inset-0 bg-slate-950/50 backdrop-blur-xs" onClick={onCloseMobile} />
                    <div className="relative z-10 h-full">{navContent}</div>
                </div>
            )}
        </>
    );
}
