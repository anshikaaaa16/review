import { useState } from 'react';
import { Head, router, usePage } from '@inertiajs/react';

import { AdminAccountModal, type AdminAccountRow } from '@/components/AdminAccountModal';
import { ConfirmDialog } from '@/components/ConfirmDialog';
import type { HotelOption } from '@/components/HotelScopePicker';
import { AppLayout } from '@/layouts/AppLayout';
import type { PermissionItem, SharedProps } from '@/types/models';

interface Props {
    admins: AdminAccountRow[];
    allPermissions: PermissionItem[];
    defaultAdminPerms: string[];
    allHotels?: HotelOption[];
}

export default function SuperAdminAdminsIndex({ admins, allPermissions, defaultAdminPerms, allHotels = [] }: Props) {
    const currentUserId = usePage<SharedProps>().props.auth?.user?.id ?? null;
    const [modalOpen, setModalOpen] = useState(false);
    const [editing, setEditing] = useState<AdminAccountRow | null>(null);
    const [deleting, setDeleting] = useState<AdminAccountRow | null>(null);
    const hotelById = new Map(allHotels.map((h) => [h.id, h]));

    return (
        <>
            <Head title="Admins & Permissions — TripFactory" />
            <AppLayout
                title="Admins & Permission Toggles"
                subtitle="SuperAdmin console: create platform admins and toggle individual permissions on or off in real time."
                actions={
                    <button
                        type="button"
                        onClick={() => { setEditing(null); setModalOpen(true); }}
                        className="cursor-pointer rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] px-4 py-2.5 text-sm font-bold text-white shadow-sm"
                    >
                        + Add Admin / SuperAdmin
                    </button>
                }
            >
                <div className="space-y-4">
                    {admins.map((adm) => {
                        const isSuper = adm.role === 'superadmin';
                        return (
                            <div key={adm.id} className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                                <div className="flex flex-wrap items-start justify-between gap-3">
                                    <div>
                                        <div className="flex flex-wrap items-center gap-2">
                                            <h3 className="text-base font-extrabold text-[#0f2544]">{adm.name}</h3>
                                            <span className={`rounded-full px-2.5 py-0.5 text-[11px] font-bold uppercase ${isSuper ? 'bg-amber-100 text-amber-900' : 'bg-blue-100 text-[#1d70d8]'}`}>
                                                {adm.role}
                                            </span>
                                            {!isSuper && (
                                                <span className={`rounded-full px-2.5 py-0.5 text-[11px] font-bold ${
                                                    adm.hotel_scope === 'assigned'
                                                        ? 'bg-purple-100 text-purple-800'
                                                        : 'bg-emerald-100 text-emerald-800'
                                                }`}>
                                                    {adm.hotel_scope === 'assigned'
                                                        ? `Territory: ${(adm.assigned_hotel_ids ?? []).length} Assigned Hotel(s)`
                                                        : 'Global: All Hotels'}
                                                </span>
                                            )}
                                        </div>
                                        <p className="text-xs text-slate-500">{adm.email}</p>
                                        {!isSuper && adm.hotel_scope === 'assigned' && (
                                            <p className="mt-1 text-xs font-medium text-purple-800">
                                                Assigned:{' '}
                                                {(adm.assigned_hotel_ids ?? []).length === 0
                                                    ? 'None (cannot view any hotel sales or buyouts)'
                                                    : (adm.assigned_hotel_ids ?? [])
                                                          .map((id) => hotelById.get(id)?.name ?? `Hotel #${id}`)
                                                          .join(', ')}
                                            </p>
                                        )}
                                    </div>
                                    {isSuper ? (
                                        <div className="flex flex-wrap items-center gap-2">
                                            <span className="rounded-xl bg-amber-50 px-3 py-1.5 text-xs font-bold text-amber-800">
                                                {adm.id === currentUserId ? 'Current SuperAdmin' : 'Protected SuperAdmin'}
                                            </span>
                                            {adm.id !== currentUserId && (
                                                <button type="button" onClick={() => { setEditing(adm); setModalOpen(true); }} className="cursor-pointer rounded-xl border border-blue-200 bg-blue-50 px-3 py-1.5 text-xs font-bold text-[#1d70d8] hover:bg-blue-100">
                                                    Edit Details
                                                </button>
                                            )}
                                        </div>
                                    ) : (
                                        <div className="flex gap-2">
                                            <button type="button" onClick={() => { setEditing(adm); setModalOpen(true); }} className="cursor-pointer rounded-xl border border-blue-200 bg-blue-50 px-3.5 py-1.5 text-xs font-bold text-[#1d70d8] hover:bg-blue-100">
                                                Edit &amp; Toggle Permissions ({adm.permissions.length})
                                            </button>
                                            <button type="button" onClick={() => setDeleting(adm)} className="cursor-pointer rounded-xl border border-rose-200 px-3 py-1.5 text-xs font-bold text-rose-600 hover:bg-rose-50">
                                                Delete
                                            </button>
                                        </div>
                                    )}
                                </div>
                                <div className="mt-3 flex flex-wrap gap-1.5 border-t border-slate-100 pt-3">
                                    {adm.permissions.length === 0 ? (
                                        <span className="text-xs text-slate-400">No permissions enabled.</span>
                                    ) : (
                                        adm.permissions.map((p) => (
                                            <span key={p} className="rounded-md bg-slate-100 px-2 py-0.5 font-mono text-[11px] font-semibold text-slate-700">{p}</span>
                                        ))
                                    )}
                                </div>
                            </div>
                        );
                    })}
                </div>

                {modalOpen && (
                    <AdminAccountModal
                        editing={editing}
                        allPermissions={allPermissions}
                        defaultPerms={defaultAdminPerms}
                        allHotels={allHotels}
                        onClose={() => { setModalOpen(false); setEditing(null); }}
                    />
                )}

                <ConfirmDialog
                    open={deleting !== null}
                    title="Delete Admin Account?"
                    message={`Permanently delete Admin "${deleting?.name ?? ''}" (${deleting?.email ?? ''})?`}
                    confirmLabel="Delete Admin"
                    onCancel={() => setDeleting(null)}
                    onConfirm={() => {
                        if (deleting) router.delete(`/admin/admins/${deleting.id}`, { onFinish: () => setDeleting(null) });
                    }}
                />
            </AppLayout>
        </>
    );
}
