import type { FormEvent } from 'react';
import { createPortal } from 'react-dom';
import { useForm } from '@inertiajs/react';

import type { PermissionItem } from '../types/models';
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
    allPermissions: PermissionItem[];
    defaultPerms: string[];
    allHotels: HotelOption[];
    onClose: () => void;
}

export function AdminAccountModal({ editing, allPermissions, defaultPerms, allHotels, onClose }: Props) {
    const isEdit = Boolean(editing);
    const form = useForm({
        name: editing?.name ?? '',
        email: editing?.email ?? '',
        password: '',
        role: (editing?.role === 'superadmin' ? 'superadmin' : 'admin') as 'admin' | 'superadmin',
        permissions: editing ? [...editing.permissions] : [...defaultPerms],
        hotel_scope: (editing?.hotel_scope ?? 'all') as 'all' | 'assigned',
        assigned_hotel_ids: editing?.assigned_hotel_ids ? [...editing.assigned_hotel_ids] : ([] as number[]),
    });

    function submit(e: FormEvent) {
        e.preventDefault();
        if (isEdit && editing) {
            form.transform((d) => ({
                name: d.name,
                email: d.email,
                password: d.password.trim() ? d.password.trim() : null,
                role: d.role,
                permissions: d.role === 'admin' ? d.permissions : [],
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
                        <p className="text-xs font-bold text-[#1d70d8] uppercase">SuperAdmin Access Control</p>
                        <h2 className="text-lg font-extrabold text-[#0f2544]">
                            {isEdit ? `Edit Admin & Permissions: ${editing?.name}` : 'Create New Admin Account'}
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

                {editing?.role !== 'superadmin' && (
                    <div className="mt-4 border-t border-slate-200 pt-4">
                        <p className="mb-2 text-xs font-bold text-slate-600 uppercase">Account Role</p>
                        <div className="grid gap-2.5 sm:grid-cols-2">
                            <button
                                type="button"
                                onClick={() => form.setData('role', 'admin')}
                                className={`cursor-pointer rounded-xl border p-3 text-left transition ${
                                    form.data.role === 'admin'
                                        ? 'border-[#1d70d8] bg-blue-50/70 ring-1 ring-[#1d70d8]'
                                        : 'border-slate-200 bg-white hover:bg-slate-50'
                                }`}
                            >
                                <p className="text-xs font-extrabold text-[#0f2544]">Admin</p>
                                <p className="mt-0.5 text-[11px] text-slate-500">Configurable permissions &amp; optional hotel territory scope.</p>
                            </button>
                            <button
                                type="button"
                                onClick={() => form.setData('role', 'superadmin')}
                                className={`cursor-pointer rounded-xl border p-3 text-left transition ${
                                    form.data.role === 'superadmin'
                                        ? 'border-amber-500 bg-amber-50/80 ring-1 ring-amber-500'
                                        : 'border-slate-200 bg-white hover:bg-slate-50'
                                }`}
                            >
                                <p className="text-xs font-extrabold text-amber-900">SuperAdmin</p>
                                <p className="mt-0.5 text-[11px] text-amber-800/80">Unrestricted global access — can also create &amp; manage Admins and SuperAdmins.</p>
                            </button>
                        </div>
                        {form.errors.role && <p className="mt-1.5 text-xs font-semibold text-rose-600">{form.errors.role}</p>}
                    </div>
                )}

                {form.data.role === 'superadmin' ? (
                    <div className="mt-5 rounded-xl border border-amber-200 bg-amber-50/80 p-4 text-xs font-medium text-amber-900">
                        <strong>Full SuperAdmin Privileges:</strong> This account automatically receives all permissions, global access to every hotel, buyout, and sale, plus the ability to create and manage other Admins and SuperAdmins.
                    </div>
                ) : (
                    <>
                        <div className="mt-5 border-t border-slate-200 pt-5">
                            <HotelScopePicker
                                scope={form.data.hotel_scope}
                                allHotels={allHotels}
                                assignedIds={form.data.assigned_hotel_ids}
                                onScopeChange={(scope) => form.setData('hotel_scope', scope)}
                                onAssignedChange={(ids) => form.setData('assigned_hotel_ids', ids)}
                            />
                        </div>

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
                        {form.processing ? 'Saving...' : isEdit ? 'Save Changes' : form.data.role === 'superadmin' ? 'Create SuperAdmin' : 'Create Admin'}
                    </button>
                </div>
            </form>
        </div>,
        document.body,
    );
}
