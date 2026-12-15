import { useMemo, useState } from 'react';
import { Head, router, usePage } from '@inertiajs/react';

import { AdminAccountModal, type AdminAccountRow } from '@/components/AdminAccountModal';
import { ConfirmDialog } from '@/components/ConfirmDialog';
import type { HotelOption } from '@/components/HotelScopePicker';
import { PermissionsTabPanel } from '@/components/PermissionsTabPanel';
import type { RoleRow } from '@/components/RoleFormModal';
import { RolesTabPanel } from '@/components/RolesTabPanel';
import { UserDirectoryCard } from '@/components/UserDirectoryCard';
import { UserPermissionsModal } from '@/components/UserPermissionsModal';
import { UsersFilterBar, type UserDirectoryFilters } from '@/components/UsersFilterBar';
import { AppLayout } from '@/layouts/AppLayout';
import type { PermissionItem, RoleItem, SharedProps } from '@/types/models';

interface Props {
    admins: AdminAccountRow[];
    allUsers?: AdminAccountRow[];
    roles?: RoleRow[];
    allRoles?: RoleItem[];
    allPermissions: PermissionItem[];
    everyPermission?: PermissionItem[];
    defaultAdminPerms: string[];
    roleDefaultPerms?: Record<string, string[]>;
    allHotels?: HotelOption[];
    initialTab?: 'users' | 'roles' | 'permissions';
}

export default function UsersAndAccessIndex({
    admins,
    allUsers,
    roles = [],
    allRoles = [],
    allPermissions,
    everyPermission,
    defaultAdminPerms,
    roleDefaultPerms = {},
    allHotels = [],
    initialTab = 'users',
}: Props) {
    const currentUserId = usePage<SharedProps>().props.auth?.user?.id ?? null;
    const [activeTab, setActiveTab] = useState<'users' | 'roles' | 'permissions'>(
        initialTab === 'roles' || initialTab === 'permissions' ? initialTab : 'users',
    );
    const [userModalOpen, setUserModalOpen] = useState(false);
    const [editingUser, setEditingUser] = useState<AdminAccountRow | null>(null);
    const [viewingPerms, setViewingPerms] = useState<AdminAccountRow | null>(null);
    const [deletingUser, setDeletingUser] = useState<AdminAccountRow | null>(null);

    const [roleModalOpen, setRoleModalOpen] = useState(false);
    const [editingRole, setEditingRole] = useState<RoleRow | null>(null);

    const [permModalOpen, setPermModalOpen] = useState(false);
    const [editingPerm, setEditingPerm] = useState<PermissionItem | null>(null);

    const [filterPanelOpen, setFilterPanelOpen] = useState(false);
    const [page, setPage] = useState(1);
    const [perPage, setPerPage] = useState(10);
    const [filters, setFilters] = useState<UserDirectoryFilters>({
        showAllUsers: true,
        role: 'all',
        permission: '',
        userId: '',
        query: '',
    });

    const directoryUsers = allUsers && allUsers.length > 0 ? allUsers : admins;
    const filterPermissions = everyPermission && everyPermission.length > 0 ? everyPermission : allPermissions;
    const hotelById = useMemo(() => new Map(allHotels.map((h) => [h.id, h])), [allHotels]);
    const superAdminCount = useMemo(
        () => directoryUsers.filter((u) => Boolean(u.is_superadmin || u.role === 'superadmin')).length,
        [directoryUsers],
    );

    const visibleUsers = useMemo(() => {
        const base = filters.showAllUsers ? directoryUsers : admins;
        const q = filters.query.trim().toLowerCase();
        return base.filter((u) => {
            if (filters.role !== 'all' && (u.role || 'none') !== filters.role) return false;
            if (filters.permission && !u.permissions.includes(filters.permission)) return false;
            if (filters.userId && String(u.id) !== filters.userId) return false;
            if (q && !`${u.id} ${u.name} ${u.email} ${u.role} ${u.permissions.join(' ')}`.toLowerCase().includes(q)) {
                return false;
            }
            return true;
        });
    }, [admins, directoryUsers, filters]);

    const totalPages = Math.max(1, Math.ceil(visibleUsers.length / perPage));
    const currentPage = Math.min(page, totalPages);
    const startIndex = (currentPage - 1) * perPage;
    const pagedUsers = visibleUsers.slice(startIndex, startIndex + perPage);

    const updateFilters = (next: UserDirectoryFilters) => {
        setFilters(next);
        setPage(1);
    };

    const primaryAction =
        activeTab === 'users' ? (
            <button
                type="button"
                onClick={() => { setEditingUser(null); setUserModalOpen(true); }}
                className="cursor-pointer rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] px-4 py-2.5 text-sm font-bold text-white shadow-sm"
            >
                + Add User
            </button>
        ) : activeTab === 'roles' ? (
            <button
                type="button"
                onClick={() => { setEditingRole(null); setRoleModalOpen(true); }}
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
                        onClick={() => setActiveTab('users')}
                        className={`cursor-pointer rounded-xl px-4 py-2 text-sm font-extrabold transition ${
                            activeTab === 'users'
                                ? 'bg-[#0f2544] text-white shadow-xs'
                                : 'bg-white text-slate-600 ring-1 ring-slate-200 hover:bg-slate-50'
                        }`}
                    >
                        Users ({directoryUsers.length})
                    </button>
                    <button
                        type="button"
                        onClick={() => setActiveTab('roles')}
                        className={`cursor-pointer rounded-xl px-4 py-2 text-sm font-extrabold transition ${
                            activeTab === 'roles'
                                ? 'bg-[#0f2544] text-white shadow-xs'
                                : 'bg-white text-slate-600 ring-1 ring-slate-200 hover:bg-slate-50'
                        }`}
                    >
                        Roles ({roles.length})
                    </button>
                    <button
                        type="button"
                        onClick={() => setActiveTab('permissions')}
                        className={`cursor-pointer rounded-xl px-4 py-2 text-sm font-extrabold transition ${
                            activeTab === 'permissions'
                                ? 'bg-[#0f2544] text-white shadow-xs'
                                : 'bg-white text-slate-600 ring-1 ring-slate-200 hover:bg-slate-50'
                        }`}
                    >
                        Permissions ({filterPermissions.length})
                    </button>
                </div>

                {activeTab === 'users' && (
                    <>
                        <UsersFilterBar
                            filters={filters}
                            panelOpen={filterPanelOpen}
                            onTogglePanel={() => setFilterPanelOpen((prev) => !prev)}
                            onChange={updateFilters}
                            allUsers={directoryUsers}
                            allRoles={allRoles}
                            adminsCount={admins.length}
                            everyPermission={filterPermissions}
                            matchedCount={visibleUsers.length}
                        />

                        {pagedUsers.length === 0 ? (
                            <div className="rounded-2xl border border-dashed border-slate-300 bg-white p-10 text-center">
                                <p className="text-sm font-bold text-[#0f2544]">No users match the selected filters.</p>
                                <p className="mt-1 text-xs text-slate-500">Try clearing the role, permission, or user filter.</p>
                            </div>
                        ) : (
                            <>
                                <div className="space-y-3">
                                    {pagedUsers.map((adm) => (
                                        <UserDirectoryCard
                                            key={adm.id}
                                            account={adm}
                                            currentUserId={currentUserId}
                                            superAdminCount={superAdminCount}
                                            hotelById={hotelById}
                                            onViewPermissions={(acc) => setViewingPerms(acc)}
                                            onEdit={(acc) => { setEditingUser(acc); setUserModalOpen(true); }}
                                            onDelete={(acc) => setDeletingUser(acc)}
                                        />
                                    ))}
                                </div>

                                {visibleUsers.length > 0 && (
                                    <div className="mt-5 flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-slate-200 bg-white px-4 py-3 text-xs shadow-xs">
                                        <div className="flex items-center gap-3 text-slate-600">
                                            <span>
                                                Showing <strong className="text-[#0f2544]">{startIndex + 1}</strong>&ndash;
                                                <strong className="text-[#0f2544]">{Math.min(startIndex + perPage, visibleUsers.length)}</strong> of{' '}
                                                <strong className="text-[#0f2544]">{visibleUsers.length}</strong>
                                            </span>
                                            <select
                                                value={perPage}
                                                onChange={(e) => { setPerPage(Number(e.target.value)); setPage(1); }}
                                                className="rounded-lg border border-slate-200 bg-slate-50 px-2 py-1 text-xs font-semibold text-slate-700"
                                            >
                                                <option value={10}>10 / page</option>
                                                <option value={25}>25 / page</option>
                                                <option value={50}>50 / page</option>
                                            </select>
                                        </div>

                                        <div className="flex items-center gap-1.5">
                                            <button
                                                type="button"
                                                disabled={currentPage <= 1}
                                                onClick={() => setPage((p) => Math.max(1, p - 1))}
                                                className="cursor-pointer rounded-lg border border-slate-200 px-3 py-1.5 font-bold text-slate-700 hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-40"
                                            >
                                                Previous
                                            </button>
                                            <span className="px-2 font-bold text-[#0f2544]">
                                                Page {currentPage} of {totalPages}
                                            </span>
                                            <button
                                                type="button"
                                                disabled={currentPage >= totalPages}
                                                onClick={() => setPage((p) => Math.min(totalPages, p + 1))}
                                                className="cursor-pointer rounded-lg border border-slate-200 px-3 py-1.5 font-bold text-slate-700 hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-40"
                                            >
                                                Next
                                            </button>
                                        </div>
                                    </div>
                                )}
                            </>
                        )}
                    </>
                )}

                {activeTab === 'roles' && (
                    <RolesTabPanel
                        roles={roles}
                        allPermissions={allPermissions}
                        modalOpen={roleModalOpen}
                        editing={editingRole}
                        onOpenEdit={(role) => { setEditingRole(role); setRoleModalOpen(true); }}
                        onCloseModal={() => { setRoleModalOpen(false); setEditingRole(null); }}
                    />
                )}

                {activeTab === 'permissions' && (
                    <PermissionsTabPanel
                        permissions={filterPermissions}
                        modalOpen={permModalOpen}
                        editing={editingPerm}
                        onOpenEdit={(p) => { setEditingPerm(p); setPermModalOpen(true); }}
                        onCloseModal={() => { setPermModalOpen(false); setEditingPerm(null); }}
                    />
                )}

                {viewingPerms && (
                    <UserPermissionsModal
                        account={viewingPerms}
                        everyPermission={filterPermissions}
                        onClose={() => setViewingPerms(null)}
                    />
                )}

                {userModalOpen && (
                    <AdminAccountModal
                        editing={editingUser}
                        currentUserId={currentUserId}
                        allRoles={allRoles}
                        allPermissions={allPermissions}
                        defaultPerms={defaultAdminPerms}
                        roleDefaultPerms={roleDefaultPerms}
                        allHotels={allHotels}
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