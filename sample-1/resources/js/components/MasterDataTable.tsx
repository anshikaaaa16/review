import { router } from '@inertiajs/react';
import { useState } from 'react';

import type { TaxonomyItem } from '../types/models';
import { ConfirmDialog } from './ConfirmDialog';
import { StatusBadge } from './StatusBadge';

interface Props {
    kind: string;
    items: TaxonomyItem[];
    onEdit: (item: TaxonomyItem) => void;
}

export function MasterDataTable({ kind, items, onEdit }: Props) {
    const [deleting, setDeleting] = useState<TaxonomyItem | null>(null);

    function toggleActive(item: TaxonomyItem) {
        router.patch(`/admin/master-data/${kind}/${item.id}`, { is_active: !item.is_active });
    }

    function remove(item: TaxonomyItem) {
        setDeleting(item);
    }

    return (
        <div className="overflow-x-auto rounded-2xl border border-slate-200/80 bg-white shadow-xs">
            <table className="min-w-full divide-y divide-slate-200 text-sm">
                <thead className="bg-slate-50 text-left text-xs font-semibold text-slate-500 uppercase">
                    <tr>
                        <th className="px-5 py-3">Name</th>
                        <th className="px-5 py-3">Slug</th>
                        <th className="px-5 py-3">Status</th>
                        <th className="px-5 py-3 text-right">Actions</th>
                    </tr>
                </thead>
                <tbody className="divide-y divide-slate-100">
                    {items.length === 0 ? (
                        <tr>
                            <td colSpan={4} className="px-5 py-6 text-center text-xs text-slate-500">
                                No options yet.
                            </td>
                        </tr>
                    ) : (
                        items.map((item) => (
                            <tr key={item.id}>
                                <td className="px-5 py-3 font-medium text-slate-900">
                                    {item.name}
                                    {item.description && (
                                        <p className="text-xs font-normal text-slate-500">{item.description}</p>
                                    )}
                                </td>
                                <td className="px-5 py-3 font-mono text-xs text-slate-500">{item.slug}</td>
                                <td className="px-5 py-3">
                                    <StatusBadge active={item.is_active} />
                                </td>
                                <td className="px-5 py-3 text-right">
                                    <div className="inline-flex gap-2">
                                        <button
                                            type="button"
                                            onClick={() => onEdit(item)}
                                            className="cursor-pointer rounded border border-slate-300 px-2 py-1 text-xs font-medium hover:bg-slate-100"
                                        >
                                            Edit
                                        </button>
                                        <button
                                            type="button"
                                            onClick={() => toggleActive(item)}
                                            className="cursor-pointer rounded border border-slate-300 px-2 py-1 text-xs font-medium hover:bg-slate-100"
                                        >
                                            {item.is_active ? 'Deactivate' : 'Activate'}
                                        </button>
                                        <button
                                            type="button"
                                            onClick={() => remove(item)}
                                            className="cursor-pointer rounded border border-rose-200 bg-rose-50 px-2 py-1 text-xs font-medium text-rose-700 hover:bg-rose-100"
                                        >
                                            Delete
                                        </button>
                                    </div>
                                </td>
                            </tr>
                        ))
                    )}
                </tbody>
            </table>

            <ConfirmDialog
                open={Boolean(deleting)}
                title="Delete Option?"
                message={`Are you sure you want to delete "${deleting?.name ?? ''}" from master data?`}
                confirmLabel="Yes, Delete"
                onConfirm={() => {
                    if (deleting) {
                        router.delete(`/admin/master-data/${kind}/${deleting.id}`, { onFinish: () => setDeleting(null) });
                    }
                }}
                onCancel={() => setDeleting(null)}
            />
        </div>
    );
}
