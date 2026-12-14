import { useMemo, useState } from 'react';
import { Head, Link, router, usePage } from '@inertiajs/react';

import { AdminAccountModal, type AdminAccountRow } from '@/components/AdminAccountModal';
import { ConfirmDialog } from '@/components/ConfirmDialog';
import type { HotelOption } from '@/components/HotelScopePicker';
import { UserDirectoryCard } from '@/components/UserDirectoryCard';
import { UserPermissionsModal } from '@/components/UserPermissionsModal';
import { UsersFilterBar, type UserDirectoryFilters } from '@/components/UsersFilterBar';
import { AppLayout } from '@/layouts/AppLayout';
import type { PermissionItem, RoleItem, SharedProps } from '@/types/models';

interface Props {
    admins: AdminAccountRow[];
    allUsers?: AdminAccountRow[];
    allRoles?: RoleItem[];
    allPermissions: PermissionItem[];
    everyPermission?: PermissionItem[];
    defaultAdminPerms: string[];
    roleDefaultPerms?: Record<string, string[]>;
    allHotels?: HotelOption[];
}

export default function SuperAdminUsersIndex({
    admins, allUsers, allRoles = [], allPermissions, everyPermission, defaultAdminPerms, roleDefaultPerms = {}, allHotels = [],
}: Props) {
    const currentUserId = usePage<SharedProps>().props.auth?.user?.id ?? null;
    const [modalOpen, setModalOpen] = useState(false);
    const [editing, setEditing] = useState<AdminAccountRow | null>(null);
    const [viewingPerms, setViewingPerms] = useState<AdminAccountRow | null>(null);
    const [deleting, setDeleting] = useState<AdminAccountRow | null>(null);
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
            <Head title="Users - TripFactory" />
            <AppLayout
                title="Users"
                subtitle="DB-driven RBAC directory: manage all users, roles, upgrades/downgrades, and permissions."
                actions={
                    <div className="flex flex-wrap items-center gap-2">
                        <Link
                            href="/admin/roles"
                            className="rounded-xl border border-slate-200 bg-white px-4 py-2.5 text-sm font-bold text-[#0f2544] shadow-xs hover:bg-slate-50"
                        >
                            Manage Roles &rarr;
                        </Link>
                        <button
                            type="button"
                            onClick={() => { setEditing(null); setModalOpen(true); }}
                            className="cursor-pointer rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] px-4 py-2.5 text-sm font-bold text-white shadow-sm"
                        >
                            + Add User
                        </button>
                    </div>
                }
            >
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
                                onEdit={(acc) => { setEditing(acc); setModalOpen(true); }}
                                onDelete={(acc) => setDeleting(acc)}
                            />
                        ))}
                    </div>
                )}

                {viewingPerms && (
                    <UserPermissionsModal
                        account={viewingPerms}
                        everyPermission={filterPermissions}
                        onClose={() => setViewingPerms(null)}
                    />
                )}

                {modalOpen && (
                    <AdminAccountModal
                        editing={editing}
                        currentUserId={currentUserId}
                        allRoles={allRoles}
                        allPermissions={allPermissions}
                        defaultPerms={defaultAdminPerms}
                        roleDefaultPerms={roleDefaultPerms}
                        allHotels={allHotels}
                        onClose={() => { setModalOpen(false); setEditing(null); }}
                    />
                )}

                <ConfirmDialog
                    open={deleting !== null}
                    title="Delete User Account?"
                    message={`Permanently delete user "${deleting?.name ?? ''}" (${deleting?.email ?? ''})?`}
                    confirmLabel="Delete User"
                    onCancel={() => setDeleting(null)}
                    onConfirm={() => {
                        if (deleting) router.delete(`/admin/users/${deleting.id}`, { onFinish: () => setDeleting(null) });
                    }}
                />
            </AppLayout>
        </>
    );
}