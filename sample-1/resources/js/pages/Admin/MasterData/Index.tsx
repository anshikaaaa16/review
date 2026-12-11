import { Head, useForm, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { useEffect, useState } from 'react';

import { FormInput } from '../../../components/FormInput';
import { MasterDataTable } from '../../../components/MasterDataTable';
import { AppLayout } from '../../../layouts/AppLayout';
import type { MasterData, TaxonomyItem } from '../../../types/models';

type Kind = 'hotel-types' | 'traveller-types' | 'amenities' | 'badges';

const TABS: { kind: Kind; label: string; prop: keyof MasterData }[] = [
    { kind: 'hotel-types', label: 'Hotel Types', prop: 'hotelTypes' },
    { kind: 'traveller-types', label: 'Traveller Types', prop: 'travellerTypes' },
    { kind: 'amenities', label: 'Amenities', prop: 'amenities' },
    { kind: 'badges', label: 'Badges (Admin Curation)', prop: 'badges' },
];

function kindFromUrl(url: string): Kind {
    const query = url.split('?')[1] ?? '';
    const tab = new URLSearchParams(query).get('tab');
    const valid = TABS.find((t) => t.kind === tab);
    return valid ? valid.kind : 'hotel-types';
}

export default function MasterDataIndex(props: MasterData) {
    const { url } = usePage();
    const [activeKind, setActiveKind] = useState<Kind>(() => kindFromUrl(url));
    const [editing, setEditing] = useState<TaxonomyItem | null>(null);

    useEffect(() => {
        setActiveKind(kindFromUrl(url));
        setEditing(null);
    }, [url]);
    const createForm = useForm({ name: '', description: '' });
    const editForm = useForm({ name: '', description: '', is_active: true });

    const tab = TABS.find((t) => t.kind === activeKind) ?? TABS[0];
    const items = props[tab.prop];

    function handleCreate(e: FormEvent) {
        e.preventDefault();
        createForm.post(`/admin/master-data/${activeKind}`, { onSuccess: () => createForm.reset() });
    }

    function startEdit(item: TaxonomyItem) {
        setEditing(item);
        editForm.setData({ name: item.name, description: item.description ?? '', is_active: item.is_active });
        editForm.clearErrors();
    }

    function handleUpdate(e: FormEvent) {
        e.preventDefault();
        if (!editing) {
            return;
        }
        editForm.patch(`/admin/master-data/${activeKind}/${editing.id}`, { onSuccess: () => setEditing(null) });
    }

    return (
        <>
            <Head title="Master Data — Tripfactory" />
            <AppLayout
                title="Master Data & Taxonomies"
                subtitle="Manage platform-wide hotel types, traveller types, amenities, and admin-curated badges."
            >
                <div className="mb-6 flex flex-wrap gap-2">
                    {TABS.map((t) => (
                        <button
                            key={t.kind}
                            type="button"
                            onClick={() => {
                                setActiveKind(t.kind);
                                setEditing(null);
                                createForm.clearErrors();
                            }}
                            className={
                                t.kind === activeKind
                                    ? 'cursor-pointer rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] px-4 py-2 text-sm font-bold text-white shadow-md shadow-blue-600/25'
                                    : 'cursor-pointer rounded-xl border border-slate-200 bg-white px-4 py-2 text-sm font-medium text-slate-700 hover:border-blue-300 hover:bg-blue-50/60'
                            }
                        >
                            {t.label} ({props[t.prop].length})
                        </button>
                    ))}
                </div>

                <form onSubmit={handleCreate} className="mb-6 overflow-hidden rounded-2xl border border-slate-200/80 bg-white shadow-xs">
                    <div className="h-1 bg-gradient-to-r from-[#0f2544] via-[#1d70d8] to-[#6cb4ff]" />
                    <div className="p-5">
                    <h2 className="text-sm font-bold text-[#0f2544]">Add {tab.label}</h2>
                    <div className="mt-3 grid gap-3 sm:grid-cols-3">
                        <FormInput
                            label="Name *"
                            required
                            value={createForm.data.name}
                            onChange={(e) => createForm.setData('name', e.target.value)}
                            error={createForm.errors.name}
                        />
                        <FormInput
                            label="Description (optional)"
                            value={createForm.data.description}
                            onChange={(e) => createForm.setData('description', e.target.value)}
                            error={createForm.errors.description}
                        />
                        <div className="flex items-end">
                            <button
                                type="submit"
                                disabled={createForm.processing}
                                className="cursor-pointer rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] px-4 py-2 text-sm font-bold text-white shadow-md shadow-blue-600/20 hover:brightness-110 disabled:opacity-50"
                            >
                                {createForm.processing ? 'Adding...' : '+ Add Option'}
                            </button>
                        </div>
                    </div>
                    </div>
                </form>

                {editing && (
                    <form onSubmit={handleUpdate} className="mb-6 rounded-2xl border border-indigo-300 bg-white p-5">
                        <h2 className="text-sm font-semibold">Edit: {editing.name}</h2>
                        <div className="mt-3 grid gap-3 sm:grid-cols-3">
                            <FormInput
                                label="Name *"
                                required
                                value={editForm.data.name}
                                onChange={(e) => editForm.setData('name', e.target.value)}
                                error={editForm.errors.name}
                            />
                            <FormInput
                                label="Description"
                                value={editForm.data.description}
                                onChange={(e) => editForm.setData('description', e.target.value)}
                            />
                            <div className="flex items-end gap-2">
                                <button
                                    type="submit"
                                    disabled={editForm.processing}
                                    className="cursor-pointer rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-700"
                                >
                                    Save
                                </button>
                                <button
                                    type="button"
                                    onClick={() => setEditing(null)}
                                    className="cursor-pointer rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                >
                                    Cancel
                                </button>
                            </div>
                        </div>
                    </form>
                )}

                <MasterDataTable kind={activeKind} items={items} onEdit={startEdit} />
            </AppLayout>
        </>
    );
}
