import { useMemo, useState } from 'react';
import { router } from '@inertiajs/react';

import { CapabilitiesList } from '@/components/CapabilitiesList';
import { ConfirmDialog } from '@/components/ConfirmDialog';
import { RoleFormModal, type RoleRow } from '@/components/RoleFormModal';
import type { PermissionItem } from '@/types/models';

interface Props {
    roles: RoleRow[];
    allPermissions: PermissionItem[];
    modalOpen: boolean;
    editing: RoleRow | null;
    onOpenEdit: (role: RoleRow) => void;
    onCreated?: (role: RoleRow, message: string) => void;
    onCloseModal: () => void;
}

export function RolesTabPanel({ roles, allPermissions, modalOpen, editing, onOpenEdit, onCreated, onCloseModal }: Props) {
    const [deleting, setDeleting] = useState<RoleRow | null>(null);
    const [expandedRoleId, setExpandedRoleId] = useState<number | null>(null);
    const permByName = useMemo(() => new Map(allPermissions.map((p) => [p.name, p])), [allPermissions]);

    return (
        <>
            <div className="space-y-3">
                {roles.map((r) => {
                    const expanded = expandedRoleId === r.id;
                    const items = r.permissions.map(
                        (name, idx) => permByName.get(name) ?? { id: idx + 1, name, module: name.split('.')[0] || 'general', description: null },
                    );
                    return (
                        <div key={r.id} className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs transition hover:border-slate-300">
                            <div className="flex flex-wrap items-start justify-between gap-3">
                                <div>
                                    <div className="flex flex-wrap items-center gap-2">
                                        <h3 className="text-base font-extrabold text-[#0f2544] capitalize">{r.name}</h3>
                                        {r.is_superadmin ? (
                                            <span className="rounded-full bg-amber-100 px-2.5 py-0.5 text-[11px] font-bold text-amber-900 uppercase">
                                                Full Platform Access
                                            </span>
                                        ) : (
                                            <span className="rounded-full bg-blue-50 px-2.5 py-0.5 text-[11px] font-bold text-[#1d70d8] uppercase">
                                                {r.portal_access === 'hotelier'
                                                    ? 'Hotelier Portal'
                                                    : r.portal_access === 'agent'
                                                      ? 'Agent '
                                                      : 'Admin Portal'}
                                            </span>
                                        )}
                                        <span className="rounded-full bg-slate-100 px-2.5 py-0.5 text-[11px] font-bold text-slate-600">
                                            {r.users_count} {r.users_count === 1 ? 'user' : 'users'}
                                        </span>
                                    </div>
                                    {r.description && <p className="mt-1 text-xs text-slate-500">{r.description}</p>}
                                </div>

                                <div className="flex flex-wrap items-center gap-2">
                                    <button
                                        type="button"
                                        onClick={() => setExpandedRoleId(expanded ? null : r.id)}
                                        className="cursor-pointer rounded-xl border border-slate-200 bg-slate-50 px-3 py-1.5 text-xs font-bold text-slate-700 hover:border-blue-300 hover:bg-blue-50 hover:text-[#1d70d8]"
                                    >
                                        {expanded ? 'Hide Capabilities' : `View Capabilities (${items.length})`}
                                    </button>
                                    <button
                                        type="button"
                                        onClick={() => onOpenEdit(r)}
                                        className="cursor-pointer rounded-xl border border-blue-200 bg-blue-50 px-3 py-1.5 text-xs font-bold text-[#1d70d8] hover:bg-blue-100"
                                    >
                                        Edit Role
                                    </button>
                                    <button
                                        type="button"
                                        disabled={r.users_count > 0 || Boolean(r.is_superadmin)}
                                        onClick={() => setDeleting(r)}
                                        title={r.users_count > 0 ? 'Reassign users before deleting' : 'Delete role'}
                                        className="cursor-pointer rounded-xl border border-rose-200 px-3 py-1.5 text-xs font-bold text-rose-600 hover:bg-rose-50 disabled:cursor-not-allowed disabled:opacity-40"
                                    >
                                        Delete
                                    </button>
                                </div>
                            </div>

                            {expanded && (
                                <div className="mt-4 border-t border-slate-100 pt-4">
                                    <CapabilitiesList items={items} emptyText="No default permissions configured for this role." />
                                </div>
                            )}
                        </div>
                    );
                })}
            </div>

            {modalOpen && (
                <RoleFormModal editing={editing} allPermissions={allPermissions} onCreated={onCreated} onClose={onCloseModal} />
            )}

            <ConfirmDialog
                open={deleting !== null}
                title="Delete RBAC Role?"
                message={`Permanently delete role "${deleting?.name ?? ''}"?`}
                confirmLabel="Delete Role"
                onCancel={() => setDeleting(null)}
                onConfirm={() => {
                    if (deleting) router.delete(`/admin/roles/${deleting.id}`, { onFinish: () => setDeleting(null) });
                }}
            />
        </>
    );
}