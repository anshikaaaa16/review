import type { FormEvent } from 'react';
import { createPortal } from 'react-dom';
import { useForm } from '@inertiajs/react';

import type { PermissionItem, RoleItem } from '../types/models';
import { FormInput } from './FormInput';
import { HotelScopePicker, type HotelOption } from './HotelScopePicker';
import { PermissionToggleGrid } from './PermissionToggleGrid';

export interface AdminAccountRow {
    id: number;
    name: string;
    email: string;
    role: string;
    permissions: string[];
    hotel_scope?: 'all' | 'assigned';
    assigned_hotel_ids?: number[];
}

interface Props {
    editing: AdminAccountRow | null;
    allRoles: RoleItem[];
    allPermissions: PermissionItem[];
    defaultPerms: string[];
    roleDefaultPerms: Record<string, string[]>;
    allHotels: HotelOption[];
    onClose: () => void;
}

function formatRoleTitle(name: string): string {
    return name ? name.charAt(0).toUpperCase() + name.slice(1) : 'User';
}

export function AdminAccountModal({
    editing, allRoles, allPermissions, defaultPerms, roleDefaultPerms, allHotels, onClose,
}: Props) {
    const isEdit = Boolean(editing);
    const initialRole = editing?.role || allRoles.find((r) => r.name === 'admin')?.name || allRoles[0]?.name || 'admin';
    const initialPerms = editing
        ? [...editing.permissions]
        : [...(roleDefaultPerms[initialRole] ?? defaultPerms)];

    const form = useForm({
        name: editing?.name ?? '',
        email: editing?.email ?? '',
        password: '',
        role: initialRole,
        permissions: initialPerms,
        hotel_scope: (editing?.hotel_scope ?? 'all') as 'all' | 'assigned',
        assigned_hotel_ids: editing?.assigned_hotel_ids ? [...editing.assigned_hotel_ids] : ([] as number[]),
    });

    function selectRole(roleName: string) {
        form.setData((prev) => ({
            ...prev,
            role: roleName,
            permissions: roleName === 'superadmin' ? [] : [...(roleDefaultPerms[roleName] ?? [])],
        }));
    }

    function submit(e: FormEvent) {
        e.preventDefault();
        if (isEdit && editing) {
            form.transform((d) => ({
                name: d.name,
                email: d.email,
                password: d.password.trim() ? d.password.trim() : null,
                role: d.role,
                permissions: d.role === 'superadmin' ? [] : d.permissions,
                hotel_scope: d.role === 'admin' ? d.hotel_scope : 'all',
                assigned_hotel_ids: d.role === 'admin' && d.hotel_scope === 'assigned' ? d.assigned_hotel_ids : [],
            }));
            form.patch(`/admin/admins/${editing.id}`, { preserveScroll: true, onSuccess: onClose });
            return;
        }
        form.post('/admin/admins', { preserveScroll: true, onSuccess: onClose });
    }

    if (typeof document === 'undefined') return null;

    return createPortal(
        <div
            className="fixed inset-0 z-[100] flex items-center justify-center bg-slate-950/60 p-4 backdrop-blur-xs"
            role="dialog"
            aria-modal="true"
            onClick={onClose}
        >
            <form
                onSubmit={submit}
                onClick={(e) => e.stopPropagation()}
                className="max-h-[92vh] w-full max-w-3xl overflow-y-auto rounded-2xl border border-slate-200 bg-white p-6 shadow-2xl"
            >
                <div className="flex items-start justify-between gap-3 border-b border-slate-200 pb-4">
                    <div>
                        <p className="text-xs font-bold text-[#1d70d8] uppercase">User Access Control</p>
                        <h2 className="text-lg font-extrabold text-[#0f2544]">
                            {isEdit ? `Edit User: ${editing?.name}` : 'Create New User'}
                        </h2>
                    </div>
                    <button type="button" onClick={onClose} className="cursor-pointer rounded-lg p-1.5 text-slate-400 hover:bg-slate-100">✕</button>
                </div>

                <div className="mt-4 grid gap-4 sm:grid-cols-3">
                    <FormInput label="Full Name *" required value={form.data.name} onChange={(e) => form.setData('name', e.target.value)} error={form.errors.name} />
                    <FormInput label="Email Address *" type="email" required value={form.data.email} onChange={(e) => form.setData('email', e.target.value)} error={form.errors.email} />
                    <FormInput
                        label={isEdit ? 'New Password (optional)' : 'Password *'}
                        type="password"
                        required={!isEdit}
                        placeholder={isEdit ? 'Leave blank to keep current' : 'Min 8 characters'}
                        value={form.data.password}
                        onChange={(e) => form.setData('password', e.target.value)}
                        error={form.errors.password}
                    />
                </div>

                {editing?.role !== 'superadmin' && allRoles.length > 0 && (
                    <div className="mt-4 border-t border-slate-200 pt-4">
                        <p className="mb-2 text-xs font-bold text-slate-600 uppercase">Role (loaded from DB)</p>
                        <div className="grid gap-2.5 sm:grid-cols-2">
                            {allRoles.map((role) => {
                                const selected = form.data.role === role.name;
                                const isSuper = role.name === 'superadmin';
                                return (
                                    <button
                                        key={role.id}
                                        type="button"
                                        onClick={() => selectRole(role.name)}
                                        className={`cursor-pointer rounded-xl border p-3 text-left transition ${
                                            selected
                                                ? isSuper
                                                    ? 'border-amber-500 bg-amber-50/80 ring-1 ring-amber-500'
                                                    : 'border-[#1d70d8] bg-blue-50/70 ring-1 ring-[#1d70d8]'
                                                : 'border-slate-200 bg-white hover:bg-slate-50'
                                        }`}
                                    >
                                        <p className={`text-xs font-extrabold ${isSuper ? 'text-amber-900' : 'text-[#0f2544]'}`}>
                                            {formatRoleTitle(role.name)}
                                        </p>
                                        {role.description && (
                                            <p className="mt-0.5 text-[11px] text-slate-500">{role.description}</p>
                                        )}
                                    </button>
                                );
                            })}
                        </div>
                        {form.errors.role && <p className="mt-1.5 text-xs font-semibold text-rose-600">{form.errors.role}</p>}
                    </div>
                )}

                {form.data.role === 'superadmin' ? (
                    <div className="mt-5 rounded-xl border border-amber-200 bg-amber-50/80 p-4 text-xs font-medium text-amber-900">
                        <strong>Full SuperAdmin Privileges:</strong> Automatically receives all permissions from the database and global access across all properties.
                    </div>
                ) : (
                    <>
                        {form.data.role === 'admin' && (
                            <div className="mt-5 border-t border-slate-200 pt-5">
                                <HotelScopePicker
                                    scope={form.data.hotel_scope}
                                    allHotels={allHotels}
                                    assignedIds={form.data.assigned_hotel_ids}
                                    onScopeChange={(scope) => form.setData('hotel_scope', scope)}
                                    onAssignedChange={(ids) => form.setData('assigned_hotel_ids', ids)}
                                />
                            </div>
                        )}

                        <div className="mt-5 border-t border-slate-200 pt-5">
                            <PermissionToggleGrid
                                allPermissions={allPermissions}
                                selected={form.data.permissions}
                                onChange={(next) => form.setData('permissions', next)}
                            />
                        </div>
                    </>
                )}

                <div className="mt-6 flex justify-end gap-2.5 border-t border-slate-200 pt-4">
                    <button type="button" onClick={onClose} className="cursor-pointer rounded-xl border border-slate-300 px-4 py-2 text-sm font-semibold hover:bg-slate-100">Cancel</button>
                    <button type="submit" disabled={form.processing} className="cursor-pointer rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] px-5 py-2 text-sm font-bold text-white shadow-sm disabled:opacity-60">
                        {form.processing ? 'Saving...' : isEdit ? 'Save Changes' : `Create ${formatRoleTitle(form.data.role)}`}
                    </button>
                </div>
            </form>
        </div>,
        document.body,
    );
}