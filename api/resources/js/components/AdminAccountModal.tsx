import { useState, type FormEvent } from 'react';
import { createPortal } from 'react-dom';
import { useForm } from '@inertiajs/react';

import { readXsrfToken } from '../lib/pageCache';
import type { PermissionItem, RoleItem } from '../types/models';
import { FormInput } from './FormInput';
import { HotelScopePicker, type HotelOption } from './HotelScopePicker';
import { PermissionToggleGrid } from './PermissionToggleGrid';

export interface AdminAccountRow {
    id: number;
    name: string;
    email: string;
    role: string;
    role_id?: number | null;
    is_superadmin?: boolean;
    portal_access?: string;
    permissions: string[];
    hotel_scope?: 'all' | 'assigned';
    assigned_hotel_ids?: number[];
}

interface Props {
    editing: AdminAccountRow | null;
    currentUserId: number | null;
    allRoles: RoleItem[];
    allPermissions: PermissionItem[];
    defaultPerms: string[];
    roleDefaultPerms: Record<string, string[]>;
    allHotels: HotelOption[];
    onEnsureHotels?: () => void;
    onCreated?: (user: AdminAccountRow, message: string) => void;
    onClose: () => void;
}

function formatRoleTitle(name: string): string {
    return name ? name.charAt(0).toUpperCase() + name.slice(1) : 'User';
}

export function AdminAccountModal({
    editing, currentUserId, allRoles, allPermissions, defaultPerms, roleDefaultPerms, allHotels, onEnsureHotels, onCreated, onClose,
}: Props) {
    const isEdit = Boolean(editing);
    const isSelf = Boolean(editing && currentUserId && editing.id === currentUserId);
    const [submittingCreate, setSubmittingCreate] = useState(false);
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

    const selectedRoleObj = allRoles.find((r) => r.name === form.data.role);
    const selectedIsSuper = selectedRoleObj ? Boolean(selectedRoleObj.is_superadmin) : form.data.role === 'superadmin';
    const selectedIsAdminPortal = selectedRoleObj ? selectedRoleObj.portal_access === 'admin' : form.data.role === 'admin';

    function selectRole(role: RoleItem) {
        form.setData((prev) => ({
            ...prev,
            role: role.name,
            permissions: role.is_superadmin ? [] : [...(roleDefaultPerms[role.name] ?? [])],
        }));
    }

    async function submit(e: FormEvent) {
        e.preventDefault();
        if (isEdit && editing) {
            form.transform((d) => ({
                name: d.name,
                email: d.email,
                password: d.password.trim() ? d.password.trim() : null,
                role: d.role,
                permissions: selectedIsSuper ? [] : d.permissions,
                hotel_scope: selectedIsAdminPortal && !selectedIsSuper ? d.hotel_scope : 'all',
                assigned_hotel_ids: selectedIsAdminPortal && !selectedIsSuper && d.hotel_scope === 'assigned' ? d.assigned_hotel_ids : [],
            }));
            form.patch(`/admin/users/${editing.id}`, { preserveScroll: true, onSuccess: onClose });
            return;
        }
        // Save directly in PostgreSQL and append the created user record without re-fetching /admin/users.
        form.clearErrors();
        setSubmittingCreate(true);
        try {
            const payload = {
                name: form.data.name,
                email: form.data.email,
                password: form.data.password,
                role: form.data.role,
                permissions: selectedIsSuper ? [] : form.data.permissions,
                hotel_scope: selectedIsAdminPortal && !selectedIsSuper ? form.data.hotel_scope : 'all',
                assigned_hotel_ids: selectedIsAdminPortal && !selectedIsSuper && form.data.hotel_scope === 'assigned' ? form.data.assigned_hotel_ids : [],
            };
            const res = await fetch('/admin/users', {
                method: 'POST',
                credentials: 'same-origin',
                headers: {
                    Accept: 'application/json',
                    'Content-Type': 'application/json',
                    'X-XSRF-TOKEN': readXsrfToken(),
                },
                body: JSON.stringify(payload),
            });
            const body = (await res.json().catch(() => ({}))) as {
                user?: AdminAccountRow;
                message?: string;
                errors?: Record<string, string | string[]>;
            };
            if (!res.ok) {
                if (body.errors) {
                    for (const [field, val] of Object.entries(body.errors)) {
                        const msg = Array.isArray(val) ? val[0] : val;
                        if (msg) form.setError(field as keyof typeof form.data, msg);
                    }
                } else {
                    form.setError('email', body.message || 'Unable to create user.');
                }
                return;
            }
            if (body.user && onCreated) {
                onCreated(body.user, body.message || 'User created.');
            }
            onClose();
        } finally {
            setSubmittingCreate(false);
        }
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

                {!isSelf && allRoles.length > 0 && (
                    <div className="mt-4 border-t border-slate-200 pt-4">
                        <div className="grid gap-2.5 sm:grid-cols-2">
                            {allRoles.map((role) => {
                                const selected = form.data.role === role.name;
                                const isSuper = Boolean(role.is_superadmin);
                                return (
                                    <button
                                        key={role.id}
                                        type="button"
                                        onClick={() => selectRole(role)}
                                        className={`cursor-pointer rounded-xl border p-3 text-left transition ${
                                            selected
                                                ? isSuper
                                                    ? 'border-amber-500 bg-amber-50/80 ring-1 ring-amber-500'
                                                    : 'border-[#1d70d8] bg-blue-50/70 ring-1 ring-[#1d70d8]'
                                                : 'border-slate-200 bg-white hover:bg-slate-50'
                                        }`}
                                    >
                                        <div className="flex items-center justify-between gap-2">
                                            <p className={`text-xs font-extrabold ${isSuper ? 'text-amber-900' : 'text-[#0f2544]'}`}>
                                                {formatRoleTitle(role.name)}
                                            </p>
                                            {isSuper ? (
                                                <span className="rounded bg-amber-100 px-1.5 py-0.5 text-[10px] font-bold text-amber-900 uppercase">
                                                    Full Access
                                                </span>
                                            ) : role.portal_access ? (
                                                <span className="rounded bg-slate-100 px-1.5 py-0.5 text-[10px] font-bold text-slate-600 uppercase">
                                                    {role.portal_access === 'admin'
                                                        ? 'Admin Portal'
                                                        : role.portal_access === 'hotelier'
                                                          ? 'Hotelier Portal'
                                                          : role.portal_access === 'agent'
                                                            ? 'Agent API'
                                                            : role.portal_access}
                                                </span>
                                            ) : null}
                                        </div>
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

                {selectedIsSuper ? (
                    <div className="mt-5 rounded-xl border border-amber-200 bg-amber-50/80 p-4 text-xs font-medium text-amber-900">
                        <strong>Full SuperAdmin Privileges:</strong> Automatically receives all permissions from PostgreSQL and global access across all properties.
                    </div>
                ) : (
                    <>
                        {selectedIsAdminPortal && (
                            <div className="mt-5 border-t border-slate-200 pt-5">
                                <HotelScopePicker
                                    scope={form.data.hotel_scope}
                                    allHotels={allHotels}
                                    assignedIds={form.data.assigned_hotel_ids}
                                    onScopeChange={(scope) => {
                                        form.setData('hotel_scope', scope);
                                        if (scope === 'assigned') onEnsureHotels?.();
                                    }}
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
                    <button type="submit" disabled={form.processing || submittingCreate} className="cursor-pointer rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] px-5 py-2 text-sm font-bold text-white shadow-sm disabled:opacity-60">
                        {form.processing || submittingCreate ? 'Saving...' : isEdit ? 'Save Changes' : `Create ${formatRoleTitle(form.data.role)}`}
                    </button>
                </div>
            </form>
        </div>,
        document.body,
    );
}