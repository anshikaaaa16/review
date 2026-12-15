import { useState, type FormEvent } from 'react';
import { createPortal } from 'react-dom';
import { useForm } from '@inertiajs/react';

import { readXsrfToken } from '@/lib/pageCache';
import type { PermissionItem, RoleItem } from '@/types/models';
import { FormInput } from './FormInput';
import { PermissionToggleGrid } from './PermissionToggleGrid';

export interface RoleRow extends RoleItem {
    users_count: number;
    permissions: string[];
}

interface Props {
    editing: RoleRow | null;
    allPermissions: PermissionItem[];
    onCreated?: (role: RoleRow, message: string) => void;
    onClose: () => void;
}

export function RoleFormModal({ editing, allPermissions, onCreated, onClose }: Props) {
    const isEdit = Boolean(editing);
    const [submittingCreate, setSubmittingCreate] = useState(false);
    const form = useForm({
        name: editing?.name ?? '',
        description: editing?.description ?? '',
        portal_access: editing?.portal_access ?? 'admin',
        is_superadmin: Boolean(editing?.is_superadmin),
        permissions: editing ? [...editing.permissions] : ([] as string[]),
    });

    async function submit(e: FormEvent) {
        e.preventDefault();
        if (isEdit && editing) {
            form.patch(`/admin/roles/${editing.id}`, { preserveScroll: true, onSuccess: onClose });
            return;
        }
        // Save directly in PostgreSQL and append the created role record without re-fetching /admin/users.
        form.clearErrors();
        setSubmittingCreate(true);
        try {
            const res = await fetch('/admin/roles', {
                method: 'POST',
                credentials: 'same-origin',
                headers: {
                    Accept: 'application/json',
                    'Content-Type': 'application/json',
                    'X-XSRF-TOKEN': readXsrfToken(),
                },
                body: JSON.stringify({
                    name: form.data.name,
                    description: form.data.description.trim() ? form.data.description : null,
                    portal_access: form.data.portal_access,
                    is_superadmin: form.data.is_superadmin,
                    permissions: form.data.is_superadmin ? [] : form.data.permissions,
                }),
            });
            const body = (await res.json().catch(() => ({}))) as {
                role?: RoleRow;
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
                    form.setError('name', body.message || 'Unable to create role.');
                }
                return;
            }
            if (body.role && onCreated) {
                onCreated(body.role, body.message || 'New RBAC role created.');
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
                        <p className="text-xs font-bold text-[#1d70d8] uppercase">Dynamic RBAC Role</p>
                        <h2 className="text-lg font-extrabold text-[#0f2544]">
                            {isEdit ? `Edit Role: ${editing?.name}` : 'Create Custom Role'}
                        </h2>
                    </div>
                    <button type="button" onClick={onClose} className="cursor-pointer rounded-lg p-1.5 text-slate-400 hover:bg-slate-100">✕</button>
                </div>

                <div className="mt-4 grid gap-4 sm:grid-cols-2">
                    <FormInput
                        label="Role Name *"
                        required
                        placeholder="e.g. finance, support, auditor"
                        value={form.data.name}
                        onChange={(e) => form.setData('name', e.target.value)}
                        error={form.errors.name}
                    />
                    <div>
                        <label className="mb-1.5 block text-xs font-bold text-slate-700">Portal Access *</label>
                        {form.data.is_superadmin ? (
                            <div className="rounded-xl border border-amber-200 bg-amber-50/70 px-3.5 py-2.5 text-sm font-bold text-amber-900">
                                Full Platform Access (SuperAdmin)
                            </div>
                        ) : (
                            <select
                                value={form.data.portal_access}
                                onChange={(e) => form.setData('portal_access', e.target.value)}
                                className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm font-medium text-slate-800 focus:border-[#1d70d8] focus:outline-none"
                            >
                                <option value="admin">Admin Operations Portal (/admin/*)</option>
                                <option value="hotelier">Hotelier Partner Portal (/hotelier/*)</option>
                                <option value="agent">B2B Travel Agent Portal (/api/v1/*)</option>
                            </select>
                        )}
                    </div>
                </div>

                <div className="mt-4">
                    <FormInput
                        label="Description"
                        placeholder="Describe what users with this role can manage"
                        value={form.data.description}
                        onChange={(e) => form.setData('description', e.target.value)}
                        error={form.errors.description}
                    />
                </div>

                <label className="mt-4 flex cursor-pointer items-center gap-2.5 rounded-xl border border-amber-200 bg-amber-50/70 px-4 py-3 text-xs font-bold text-amber-900">
                    <input
                        type="checkbox"
                        checked={form.data.is_superadmin}
                        onChange={(e) => form.setData('is_superadmin', e.target.checked)}
                        className="h-4 w-4 accent-amber-600"
                    />
                    Grant Unrestricted SuperAdmin Wildcard Access (bypasses individual permission checks)
                </label>
                {form.errors.is_superadmin && <p className="mt-1 text-xs font-semibold text-rose-600">{form.errors.is_superadmin}</p>}

                {!form.data.is_superadmin && (
                    <div className="mt-5 border-t border-slate-200 pt-5">
                        <PermissionToggleGrid
                            allPermissions={allPermissions}
                            selected={form.data.permissions}
                            onChange={(next) => form.setData('permissions', next)}
                        />
                    </div>
                )}

                <div className="mt-6 flex justify-end gap-2.5 border-t border-slate-200 pt-4">
                    <button type="button" onClick={onClose} className="cursor-pointer rounded-xl border border-slate-300 px-4 py-2 text-sm font-semibold hover:bg-slate-100">Cancel</button>
                    <button type="submit" disabled={form.processing || submittingCreate} className="cursor-pointer rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] px-5 py-2 text-sm font-bold text-white shadow-sm disabled:opacity-60">
                        {form.processing || submittingCreate ? 'Saving...' : isEdit ? 'Save Role' : 'Create Role'}
                    </button>
                </div>
            </form>
        </div>,
        document.body,
    );
}