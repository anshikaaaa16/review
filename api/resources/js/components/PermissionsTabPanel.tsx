import type { FormEvent } from 'react';
import { useMemo, useState } from 'react';
import { createPortal } from 'react-dom';
import { router, useForm } from '@inertiajs/react';

import { ConfirmDialog } from '@/components/ConfirmDialog';
import { FormInput } from '@/components/FormInput';
import type { PermissionItem } from '@/types/models';

interface Props {
    permissions: PermissionItem[];
    modalOpen: boolean;
    editing: PermissionItem | null;
    onOpenEdit: (p: PermissionItem) => void;
    onCloseModal: () => void;
}

function PermissionModal({ editing, onClose }: { editing: PermissionItem | null; onClose: () => void }) {
    const isEdit = Boolean(editing);
    const form = useForm({
        name: editing?.name ?? '',
        module: editing?.module ?? '',
        description: editing?.description ?? '',
    });

    function submit(e: FormEvent) {
        e.preventDefault();
        if (isEdit && editing) {
            form.patch(`/admin/permissions/${editing.id}`, { preserveScroll: true, onSuccess: onClose });
            return;
        }
        form.post('/admin/permissions', { preserveScroll: true, onSuccess: onClose });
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
                className="w-full max-w-lg rounded-2xl border border-slate-200 bg-white p-6 shadow-2xl"
            >
                <div className="flex items-start justify-between gap-3 border-b border-slate-200 pb-4">
                    <div>
                        <p className="text-xs font-bold text-[#1d70d8] uppercase">Dynamic RBAC Permission</p>
                        <h2 className="text-lg font-extrabold text-[#0f2544]">
                            {isEdit ? `Edit Permission: ${editing?.name}` : 'Add New Permission'}
                        </h2>
                    </div>
                    <button type="button" onClick={onClose} className="cursor-pointer rounded-lg p-1.5 text-slate-400 hover:bg-slate-100">✕</button>
                </div>

                <div className="mt-4 space-y-4">
                    <FormInput
                        label="Permission Key *"
                        required
                        placeholder="e.g. reports.export or invoice.approve"
                        value={form.data.name}
                        onChange={(e) => form.setData('name', e.target.value)}
                        error={form.errors.name}
                    />
                    <FormInput
                        label="Module / Category"
                        placeholder="e.g. reports (auto-detected from prefix if blank)"
                        value={form.data.module}
                        onChange={(e) => form.setData('module', e.target.value)}
                        error={form.errors.module}
                    />
                    <FormInput
                        label="Human-Readable Description *"
                        required
                        placeholder="e.g. Export revenue & booking margin reports"
                        value={form.data.description}
                        onChange={(e) => form.setData('description', e.target.value)}
                        error={form.errors.description}
                    />
                </div>

                <div className="mt-6 flex justify-end gap-2.5 border-t border-slate-200 pt-4">
                    <button type="button" onClick={onClose} className="cursor-pointer rounded-xl border border-slate-300 px-4 py-2 text-sm font-semibold hover:bg-slate-100">
                        Cancel
                    </button>
                    <button type="submit" disabled={form.processing} className="cursor-pointer rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] px-5 py-2 text-sm font-bold text-white shadow-sm disabled:opacity-60">
                        {form.processing ? 'Saving...' : isEdit ? 'Save Permission' : 'Create Permission'}
                    </button>
                </div>
            </form>
        </div>,
        document.body,
    );
}

export function PermissionsTabPanel({ permissions, modalOpen, editing, onOpenEdit, onCloseModal }: Props) {
    const [deleting, setDeleting] = useState<PermissionItem | null>(null);

    const grouped = useMemo(() => {
        const map = new Map<string, PermissionItem[]>();
        for (const p of permissions) {
            const mod = p.module || 'general';
            if (!map.has(mod)) map.set(mod, []);
            map.get(mod)!.push(p);
        }
        return Array.from(map.entries());
    }, [permissions]);

    return (
        <>
            <div className="grid gap-4 md:grid-cols-2">
                {grouped.map(([mod, items]) => (
                    <div key={mod} className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                        <div className="mb-3 flex items-center justify-between border-b border-slate-100 pb-2.5">
                            <h3 className="text-sm font-extrabold tracking-wide text-[#0f2544] uppercase">{mod}</h3>
                            <span className="rounded-full bg-slate-100 px-2.5 py-0.5 text-[11px] font-bold text-slate-600">
                                {items.length}
                            </span>
                        </div>
                        <div className="divide-y divide-slate-100">
                            {items.map((p) => (
                                <div key={p.id} className="flex items-center justify-between gap-2 py-2.5">
                                    <div className="min-w-0">
                                        <p className="text-xs font-bold text-[#0f2544]">
                                            {p.description || p.name}
                                        </p>
                                        <p className="font-mono text-[11px] text-slate-400">{p.name}</p>
                                    </div>
                                    <div className="flex shrink-0 items-center gap-1.5">
                                        <button
                                            type="button"
                                            onClick={() => onOpenEdit(p)}
                                            className="cursor-pointer rounded-lg border border-blue-200 bg-blue-50 px-2.5 py-1 text-[11px] font-bold text-[#1d70d8] hover:bg-blue-100"
                                        >
                                            Edit
                                        </button>
                                        <button
                                            type="button"
                                            onClick={() => setDeleting(p)}
                                            className="cursor-pointer rounded-lg border border-rose-200 px-2.5 py-1 text-[11px] font-bold text-rose-600 hover:bg-rose-50"
                                        >
                                            Delete
                                        </button>
                                    </div>
                                </div>
                            ))}
                        </div>
                    </div>
                ))}
            </div>

            {modalOpen && <PermissionModal editing={editing} onClose={onCloseModal} />}

            <ConfirmDialog
                open={deleting !== null}
                title="Delete Permission?"
                message={`Permanently delete permission "${deleting?.description || deleting?.name || ''}" (${deleting?.name ?? ''})?`}
                confirmLabel="Delete Permission"
                onCancel={() => setDeleting(null)}
                onConfirm={() => {
                    if (deleting) router.delete(`/admin/permissions/${deleting.id}`, { onFinish: () => setDeleting(null) });
                }}
            />
        </>
    );
}