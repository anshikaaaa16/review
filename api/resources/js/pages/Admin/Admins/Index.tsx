import { useEffect, useMemo, useRef, useState } from 'react';
import { Head, router, usePage } from '@inertiajs/react';

import { AdminAccountModal, type AdminAccountRow } from '@/components/AdminAccountModal';
import { ConfirmDialog } from '@/components/ConfirmDialog';
import type { HotelOption } from '@/components/HotelScopePicker';
import { PaginationBar } from '@/components/PaginationBar';
import { PermissionsTabPanel } from '@/components/PermissionsTabPanel';
import type { RoleRow } from '@/components/RoleFormModal';
import { RolesTabPanel } from '@/components/RolesTabPanel';
import { UserDirectoryCard } from '@/components/UserDirectoryCard';
import { UserPermissionsModal } from '@/components/UserPermissionsModal';
import { UsersFilterBar, type UserDirectoryFilters } from '@/components/UsersFilterBar';
import { AppLayout } from '@/layouts/AppLayout';
import { patchCurrentPageProps, readSharedLazyProps, writeSharedLazyProps } from '@/lib/pageCache';
import { appActions, DEFAULT_PAGE_SIZE, useAppSelector, useTablePageSize } from '@/store/appStore';
import type { PermissionItem, SharedProps } from '@/types/models';

interface PaginationMeta {
    page: number;
    per_page: number;
    total: number;
    last_page: number;
    from: number;
    to: number;
}

interface Props {
    users: AdminAccountRow[];
    pagination: PaginationMeta;
    roleCounts?: Record<string, number>;
    totalUsers?: number;
    superAdminCount?: number;
    rolesCount?: number;
    permissionsCount?: number;
    roles?: RoleRow[];
    allPermissions?: PermissionItem[];
    allHotels?: HotelOption[];
    initialTab?: 'users' | 'roles' | 'permissions';
    filters?: { q?: string; role?: string; permission?: string };
}

const USERS_PARTIAL_ONLY = ['users', 'pagination', 'filters', 'roleCounts', 'totalUsers', 'superAdminCount'];
type LazyPropKey = 'roles' | 'allPermissions' | 'allHotels';

export default function UsersAndAccessIndex({
    users = [],
    pagination = { page: 1, per_page: DEFAULT_PAGE_SIZE, total: 0, last_page: 1, from: 0, to: 0 },
    roleCounts = {},
    totalUsers = 0,
    superAdminCount = 1,
    rolesCount,
    permissionsCount,
    roles: propRoles,
    allPermissions: propAllPermissions,
    allHotels: propAllHotels,
    initialTab = 'users',
    filters: serverFilters = {},
}: Props) {
    const currentUserId = usePage<SharedProps>().props.auth?.user?.id ?? null;
    const activeTab = useAppSelector((s) => s.usersConsole.activeTab);
    const filterPanelOpen = useAppSelector((s) => s.usersConsole.filterPanelOpen);
    const [savedPerPage, setSavedPerPage] = useTablePageSize('users');
    const [lazyLoading, setLazyLoading] = useState(false);

    // Hydrate lazy-loaded datasets (roles, allPermissions, allHotels) from user/version-scoped sessionStorage
    // so they survive F5 refreshes and pagination changes with 0 extra XHR requests.
    const [cachedLazy, setCachedLazy] = useState<{
        roles?: RoleRow[];
        allPermissions?: PermissionItem[];
        allHotels?: HotelOption[];
    }>(() => readSharedLazyProps('users_rbac'));

    useEffect(() => {
        const patch: Record<string, unknown> = {};
        if (propRoles !== undefined) patch.roles = propRoles;
        if (propAllPermissions !== undefined) patch.allPermissions = propAllPermissions;
        if (propAllHotels !== undefined) patch.allHotels = propAllHotels;
        if (Object.keys(patch).length > 0) {
            writeSharedLazyProps('users_rbac', patch);
            setCachedLazy((prev) => ({ ...prev, ...patch }));
        }
    }, [propRoles, propAllPermissions, propAllHotels]);

    const roles = propRoles ?? cachedLazy.roles;
    const allPermissions = propAllPermissions ?? cachedLazy.allPermissions;
    const allHotels = propAllHotels ?? cachedLazy.allHotels;
    const [userModalOpen, setUserModalOpen] = useState(false);
    const [editingUser, setEditingUser] = useState<AdminAccountRow | null>(null);
    const [viewingPerms, setViewingPerms] = useState<AdminAccountRow | null>(null);
    const [deletingUser, setDeletingUser] = useState<AdminAccountRow | null>(null);

    const [roleModalOpen, setRoleModalOpen] = useState(false);
    const [editingRole, setEditingRole] = useState<RoleRow | null>(null);

    const [permModalOpen, setPermModalOpen] = useState(false);
    const [editingPerm, setEditingPerm] = useState<PermissionItem | null>(null);

    const [filters, setFilters] = useState<UserDirectoryFilters>({
        role: serverFilters.role || 'all',
        permission: serverFilters.permission || '',
        query: serverFilters.q || '',
    });

    const searchTimerRef = useRef<number | null>(null);
    const appliedSavedPrefRef = useRef(false);

    useEffect(() => {
        if (initialTab === 'roles' || initialTab === 'permissions') {
            appActions.setUsersActiveTab(initialTab);
        }
        if (serverFilters.q || serverFilters.role || serverFilters.permission) {
            appActions.setUsersFilterPanelOpen(true);
        }
    }, [initialTab, serverFilters.permission, serverFilters.q, serverFilters.role]);

    useEffect(() => {
        return () => {
            if (searchTimerRef.current) window.clearTimeout(searchTimerRef.current);
        };
    }, []);

    // If user landed directly on `/admin/users` (e.g. bookmark/hard refresh) without `?per_page=`
    // and previously customized their page size away from default 10, sync once to their preference.
    useEffect(() => {
        if (appliedSavedPrefRef.current || typeof window === 'undefined') return;
        appliedSavedPrefRef.current = true;
        const urlParams = new URLSearchParams(window.location.search);
        if (urlParams.has('per_page')) return;
        if (savedPerPage !== DEFAULT_PAGE_SIZE && savedPerPage !== pagination.per_page) {
            fetchUsersPage({ page: 1, perPage: savedPerPage, f: filters });
        }
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, []);

    const loadedRoles = roles ?? [];
    const loadedPermissions = allPermissions ?? [];
    const loadedHotels = allHotels ?? [];
    const inflightPropsRef = useRef<Set<LazyPropKey>>(new Set());

    function ensurePropsLoaded(needed: LazyPropKey[], onReady?: () => void) {
        const missing = needed.filter((k) => {
            if (inflightPropsRef.current.has(k)) return false;
            if (k === 'roles') return roles === undefined;
            if (k === 'allPermissions') return allPermissions === undefined;
            if (k === 'allHotels') return allHotels === undefined;
            return false;
        });
        if (missing.length === 0) {
            onReady?.();
            return;
        }
        missing.forEach((k) => inflightPropsRef.current.add(k));
        setLazyLoading(true);
        router.reload({
            only: missing,
            onFinish: () => {
                missing.forEach((k) => inflightPropsRef.current.delete(k));
                setLazyLoading(false);
                onReady?.();
            },
        });
    }

    // Single source of truth for tab-based lazy loading (covers both tab clicks and returning from another page).
    useEffect(() => {
        if (activeTab === 'roles' && roles === undefined) ensurePropsLoaded(['roles']);
        if (activeTab === 'permissions' && allPermissions === undefined) ensurePropsLoaded(['allPermissions']);
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [activeTab]);

    const hotelById = useMemo(() => new Map(loadedHotels.map((h) => [h.id, h])), [loadedHotels]);
    const roleDefaultPerms = useMemo(() => {
        const map: Record<string, string[]> = {};
        for (const r of loadedRoles) map[r.name] = r.permissions ?? [];
        return map;
    }, [loadedRoles]);

    function fetchUsersPage(next: { page: number; perPage: number; f: UserDirectoryFilters }) {
        const params: Record<string, string | number> = {};
        if (next.page > 1) params.page = next.page;
        if (next.perPage !== 10) params.per_page = next.perPage;
        if (next.f.query.trim()) params.q = next.f.query.trim();
        if (next.f.role && next.f.role !== 'all') params.role = next.f.role;
        if (next.f.permission) params.permission = next.f.permission;

        router.get('/admin/users', params, {
            only: USERS_PARTIAL_ONLY,
            preserveState: true,
            preserveScroll: true,
            replace: true,
        });
    }

    function handleFilterChange(next: UserDirectoryFilters) {
        const queryChanged = next.query !== filters.query;
        setFilters(next);
        appActions.setUsersFilters(next);
        if (searchTimerRef.current) window.clearTimeout(searchTimerRef.current);
        if (queryChanged) {
            searchTimerRef.current = window.setTimeout(() => {
                fetchUsersPage({ page: 1, perPage: pagination.per_page, f: next });
            }, 300);
        } else {
            fetchUsersPage({ page: 1, perPage: pagination.per_page, f: next });
        }
    }

    function goToPage(targetPage: number) {
        if (targetPage < 1 || targetPage > pagination.last_page || targetPage === pagination.page) return;
        fetchUsersPage({ page: targetPage, perPage: pagination.per_page, f: filters });
    }

    function changePerPage(nextPerPage: number) {
        const clamped = Math.max(1, Math.min(100, Math.floor(nextPerPage)));
        if (!Number.isFinite(clamped)) return;
        setSavedPerPage(clamped);
        if (clamped === pagination.per_page) return;
        fetchUsersPage({ page: 1, perPage: clamped, f: filters });
    }

    function handleUserCreated(newUser: AdminAccountRow, message: string) {
        const updatedRoles = roles
            ? roles.map((r) => (r.name === newUser.role ? { ...r, users_count: r.users_count + 1 } : r))
            : undefined;
        if (updatedRoles) {
            writeSharedLazyProps('users_rbac', { roles: updatedRoles });
            setCachedLazy((prev) => ({ ...prev, roles: updatedRoles }));
        }
        patchCurrentPageProps((prev) => {
            const prevUsers = (prev.users as AdminAccountRow[] | undefined) ?? [];
            const prevPag = (prev.pagination as PaginationMeta | undefined) ?? pagination;
            const prevTotal = Number(prev.totalUsers ?? totalUsers ?? prevPag.total) + 1;
            const prevRoleCounts = { ...((prev.roleCounts as Record<string, number> | undefined) ?? roleCounts) };
            prevRoleCounts.all = (prevRoleCounts.all ?? prevTotal - 1) + 1;
            if (newUser.role) prevRoleCounts[newUser.role] = (prevRoleCounts[newUser.role] ?? 0) + 1;

            const matchesActiveFilter =
                (!filters.role || filters.role === 'all' || filters.role === newUser.role) &&
                (!filters.permission || newUser.permissions.includes(filters.permission)) &&
                (!filters.query.trim() ||
                    `${newUser.name} ${newUser.email} ${newUser.role}`.toLowerCase().includes(filters.query.trim().toLowerCase()));

            const nextFilteredTotal = matchesActiveFilter ? prevPag.total + 1 : prevPag.total;
            const nextLastPage = Math.max(1, Math.ceil(nextFilteredTotal / prevPag.per_page));
            const nextUsers =
                matchesActiveFilter && prevUsers.length < prevPag.per_page
                    ? [...prevUsers, newUser]
                    : prevUsers;
            const nextFrom = nextFilteredTotal === 0 ? 0 : prevPag.from || 1;
            const nextTo = nextFilteredTotal === 0 ? 0 : nextFrom + nextUsers.length - 1;

            return {
                ...prev,
                users: nextUsers,
                totalUsers: prevTotal,
                superAdminCount: Number(prev.superAdminCount ?? superAdminCount) + (newUser.is_superadmin ? 1 : 0),
                roleCounts: prevRoleCounts,
                pagination: { ...prevPag, total: nextFilteredTotal, last_page: nextLastPage, from: nextFrom, to: nextTo },
                ...(updatedRoles !== undefined ? { roles: updatedRoles } : {}),
            };
        }, message);
    }

    function handleRoleCreated(newRole: RoleRow, message: string) {
        const nextRoles = [...(roles ?? []), newRole];
        writeSharedLazyProps('users_rbac', { roles: nextRoles });
        setCachedLazy((prev) => ({ ...prev, roles: nextRoles }));
        patchCurrentPageProps((prev) => {
            const prevRoleCounts = { ...((prev.roleCounts as Record<string, number> | undefined) ?? roleCounts) };
            if (prevRoleCounts[newRole.name] === undefined) prevRoleCounts[newRole.name] = 0;
            return {
                ...prev,
                roles: nextRoles,
                rolesCount: nextRoles.length,
                roleCounts: prevRoleCounts,
            };
        }, message);
    }

    const primaryAction =
        activeTab === 'users' ? (
            <button
                type="button"
                onClick={() => {
                    setEditingUser(null);
                    ensurePropsLoaded(['roles', 'allPermissions'], () => setUserModalOpen(true));
                }}
                className="cursor-pointer rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] px-4 py-2.5 text-sm font-bold text-white shadow-sm"
            >
                + Add User
            </button>
        ) : activeTab === 'roles' ? (
            <button
                type="button"
                onClick={() => {
                    setEditingRole(null);
                    ensurePropsLoaded(['allPermissions'], () => setRoleModalOpen(true));
                }}
                className="cursor-pointer rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] px-4 py-2.5 text-sm font-bold text-white shadow-sm"
            >
                + Create Role
            </button>
        ) : (
            <button
                type="button"
                onClick={() => { setEditingPerm(null); setPermModalOpen(true); }}
                className="cursor-pointer rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] px-4 py-2.5 text-sm font-bold text-white shadow-sm"
            >
                + Add Permission
            </button>
        );

    return (
        <>
            <Head title="Users & Access - TripFactory" />
            <AppLayout
                title="Users & Access Control"
                subtitle="Unified DB-driven RBAC console: manage users, custom roles, and permissions in one place."
                actions={primaryAction}
            >
                <div className="mb-5 flex flex-wrap items-center gap-2 border-b border-slate-200 pb-3">
                    <button
                        type="button"
                        onClick={() => appActions.setUsersActiveTab('users')}
                        className={`cursor-pointer rounded-xl px-4 py-2 text-sm font-extrabold transition ${
                            activeTab === 'users'
                                ? 'bg-[#0f2544] text-white shadow-xs'
                                : 'bg-white text-slate-600 ring-1 ring-slate-200 hover:bg-slate-50'
                        }`}
                    >
                        Users ({totalUsers || pagination.total})
                    </button>
                    <button
                        type="button"
                        onClick={() => appActions.setUsersActiveTab('roles')}
                        className={`cursor-pointer rounded-xl px-4 py-2 text-sm font-extrabold transition ${
                            activeTab === 'roles'
                                ? 'bg-[#0f2544] text-white shadow-xs'
                                : 'bg-white text-slate-600 ring-1 ring-slate-200 hover:bg-slate-50'
                        }`}
                    >
                        Roles ({roles ? roles.length : (rolesCount ?? 0)})
                    </button>
                    <button
                        type="button"
                        onClick={() => appActions.setUsersActiveTab('permissions')}
                        className={`cursor-pointer rounded-xl px-4 py-2 text-sm font-extrabold transition ${
                            activeTab === 'permissions'
                                ? 'bg-[#0f2544] text-white shadow-xs'
                                : 'bg-white text-slate-600 ring-1 ring-slate-200 hover:bg-slate-50'
                        }`}
                    >
                        Permissions ({allPermissions ? allPermissions.length : (permissionsCount ?? 0)})
                    </button>
                </div>

                {activeTab === 'users' && (
                    <>
                        <UsersFilterBar
                            filters={filters}
                            panelOpen={filterPanelOpen}
                            onTogglePanel={() => {
                                const nextOpen = !filterPanelOpen;
                                appActions.setUsersFilterPanelOpen(nextOpen);
                                if (nextOpen) ensurePropsLoaded(['roles', 'allPermissions']);
                            }}
                            onChange={handleFilterChange}
                            totalUsers={totalUsers || pagination.total}
                            roleCounts={roleCounts}
                            allRoles={loadedRoles}
                            everyPermission={loadedPermissions}
                            matchedCount={pagination.total}
                        />

                        {users.length === 0 ? (
                            <div className="rounded-2xl border border-dashed border-slate-300 bg-white p-10 text-center">
                                <p className="text-sm font-bold text-[#0f2544]">No users match the selected filters.</p>
                                <p className="mt-1 text-xs text-slate-500">Try clearing the role, permission, or search filter.</p>
                            </div>
                        ) : (
                            <>
                                <div className="space-y-3">
                                    {users.map((adm) => (
                                        <UserDirectoryCard
                                            key={adm.id}
                                            account={adm}
                                            currentUserId={currentUserId}
                                            superAdminCount={superAdminCount}
                                            hotelById={hotelById}
                                            onViewPermissions={(acc) =>
                                                ensurePropsLoaded(['allPermissions'], () => setViewingPerms(acc))
                                            }
                                            onEdit={(acc) => {
                                                setEditingUser(acc);
                                                const needed: LazyPropKey[] =
                                                    acc.hotel_scope === 'assigned'
                                                        ? ['roles', 'allPermissions', 'allHotels']
                                                        : ['roles', 'allPermissions'];
                                                ensurePropsLoaded(needed, () => setUserModalOpen(true));
                                            }}
                                            onDelete={(acc) => setDeletingUser(acc)}
                                        />
                                    ))}
                                </div>

                                <PaginationBar
                                    page={pagination.page}
                                    perPage={pagination.per_page}
                                    total={pagination.total}
                                    lastPage={pagination.last_page}
                                    from={pagination.from}
                                    to={pagination.to}
                                    itemLabel="users"
                                    onPageChange={goToPage}
                                    onPerPageChange={changePerPage}
                                />
                            </>
                        )}
                    </>
                )}

                {activeTab === 'roles' &&
                    (roles === undefined && lazyLoading ? (
                        <div className="rounded-2xl border border-slate-200 bg-white p-10 text-center text-sm font-semibold text-slate-500">
                            Loading roles...
                        </div>
                    ) : (
                        <RolesTabPanel
                            roles={loadedRoles}
                            allPermissions={loadedPermissions}
                            modalOpen={roleModalOpen}
                            editing={editingRole}
                            onOpenEdit={(role) => {
                                setEditingRole(role);
                                ensurePropsLoaded(['allPermissions'], () => setRoleModalOpen(true));
                            }}
                            onCreated={handleRoleCreated}
                            onCloseModal={() => { setRoleModalOpen(false); setEditingRole(null); }}
                        />
                    ))}

                {activeTab === 'permissions' &&
                    (allPermissions === undefined && lazyLoading ? (
                        <div className="rounded-2xl border border-slate-200 bg-white p-10 text-center text-sm font-semibold text-slate-500">
                            Loading permissions...
                        </div>
                    ) : (
                        <PermissionsTabPanel
                            permissions={loadedPermissions}
                            modalOpen={permModalOpen}
                            editing={editingPerm}
                            onOpenEdit={(p) => { setEditingPerm(p); setPermModalOpen(true); }}
                            onCloseModal={() => { setPermModalOpen(false); setEditingPerm(null); }}
                        />
                    ))}

                {viewingPerms && (
                    <UserPermissionsModal
                        account={viewingPerms}
                        everyPermission={loadedPermissions}
                        onClose={() => setViewingPerms(null)}
                    />
                )}

                {userModalOpen && (
                    <AdminAccountModal
                        editing={editingUser}
                        currentUserId={currentUserId}
                        allRoles={loadedRoles}
                        allPermissions={loadedPermissions}
                        defaultPerms={roleDefaultPerms.admin ?? []}
                        roleDefaultPerms={roleDefaultPerms}
                        allHotels={loadedHotels}
                        onEnsureHotels={() => ensurePropsLoaded(['allHotels'])}
                        onCreated={handleUserCreated}
                        onClose={() => { setUserModalOpen(false); setEditingUser(null); }}
                    />
                )}

                <ConfirmDialog
                    open={deletingUser !== null}
                    title="Delete User Account?"
                    message={`Permanently delete user "${deletingUser?.name ?? ''}" (${deletingUser?.email ?? ''})?`}
                    confirmLabel="Delete User"
                    onCancel={() => setDeletingUser(null)}
                    onConfirm={() => {
                        if (deletingUser) router.delete(`/admin/users/${deletingUser.id}`, { onFinish: () => setDeletingUser(null) });
                    }}
                />
            </AppLayout>
        </>
    );
}