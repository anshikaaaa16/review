import { useMemo, useState } from 'react';
import { Head, router, usePage } from '@inertiajs/react';

import { AdminAccountModal, type AdminAccountRow } from '@/components/AdminAccountModal';
import { ConfirmDialog } from '@/components/ConfirmDialog';
import type { HotelOption } from '@/components/HotelScopePicker';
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
    initialTab?: 'users' | 'roles';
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
    const [activeTab, setActiveTab] = useState<'users' | 'roles'>(initialTab === 'roles' ? 'roles' : 'users');
    const [userModalOpen, setUserModalOpen] = useState(false);
    const [editingUser, setEditingUser] = useState<AdminAccountRow | null>(null);
    const [viewingPerms, setViewingPerms] = useState<AdminAccountRow | null>(null);
    const [deletingUser, setDeletingUser] = useState<AdminAccountRow | null>(null);
    const [roleModalOpen, setRoleModalOpen] = useState(false);
    const [editingRole, setEditingRole] = useState<RoleRow | null>(null);
    const [filterPanelOpen, setFilterPanelOpen] = useState(false);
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

    return (
        <>
            <Head title="Users & Access - TripFactory" />
            <AppLayout
                title="Users & Access Control"
                subtitle="Unified DB-driven RBAC console: manage all users, roles, upgrades/downgrades, and live permissions in one place."
                actions={
                    activeTab === 'users' ? (
                        <button
                            type="button"
                            onClick={() => { setEditingUser(null); setUserModalOpen(true); }}
                            className="cursor-pointer rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] px-4 py-2.5 text-sm font-bold text-white shadow-sm"
                        >
                            + Add User
                        </button>
                    ) : (
                        <button
                            type="button"
                            onClick={() => { setEditingRole(null); setRoleModalOpen(true); }}
                            className="cursor-pointer rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] px-4 py-2.5 text-sm font-bold text-white shadow-sm"
                        >
                            + Create Role
                        </button>
                    )
                }
            >
                {/* Unified Top Switcher: Users | Roles & Permissions */}
                <div className="mb-5 flex flex-wrap items-center justify-between gap-3 border-b border-slate-200 pb-3">
                    <div className="flex items-center gap-2">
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
                            Roles &amp; Permissions ({roles.length})
                        </button>
                    </div>
                    <button
                        type="button"
                        onClick={() => router.reload()}
                        className="cursor-pointer rounded-xl border border-slate-200 bg-white px-3 py-1.5 text-xs font-bold text-slate-600 hover:border-blue-300 hover:text-[#1d70d8]"
                    >
                        Sync from DB
                    </button>
                </div>

                {activeTab === 'users' ? (
                    <>
                        <UsersFilterBar
                            filters={filters}
                            panelOpen={filterPanelOpen}
                            onTogglePanel={() => setFilterPanelOpen((prev) => !prev)}
                            onChange={setFilters}
                            allUsers={directoryUsers}
                            allRoles={allRoles}
                            adminsCount={admins.length}
                            everyPermission={filterPermissions}
                            matchedCount={visibleUsers.length}
                        />

                        {visibleUsers.length === 0 ? (
                            <div className="rounded-2xl border border-dashed border-slate-300 bg-white p-10 text-center">
                                <p className="text-sm font-bold text-[#0f2544]">No users match the selected filters.</p>
                                <p className="mt-1 text-xs text-slate-500">Try clearing the role, permission, or user filter.</p>
                            </div>
                        ) : (
                            <div className="space-y-3">
                                {visibleUsers.map((adm) => (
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
                        )}
                    </>
                ) : (
                    <RolesTabPanel
                        roles={roles}
                        allPermissions={allPermissions}
                        modalOpen={roleModalOpen}
                        editing={editingRole}
                        onOpenEdit={(role) => { setEditingRole(role); setRoleModalOpen(true); }}
                        onCloseModal={() => { setRoleModalOpen(false); setEditingRole(null); }}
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