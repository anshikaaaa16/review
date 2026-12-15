import { Head, Link, router } from '@inertiajs/react';
import { useMemo, useState } from 'react';

import { ConfirmDialog } from '../../../components/ConfirmDialog';
import { HotelierFormCard } from '../../../components/HotelierFormCard';
import { PaginationBar } from '../../../components/PaginationBar';
import { AppLayout } from '../../../layouts/AppLayout';
import { useTablePageSize } from '../../../store/appStore';
import type { User } from '../../../types/models';

interface Props {
    hoteliers: User[];
    hotelCounts: Record<string, number>;
}

export default function AdminHoteliersIndex({ hoteliers, hotelCounts }: Props) {
    const [showCreate, setShowCreate] = useState(false);
    const [editing, setEditing] = useState<User | null>(null);
    const [deleting, setDeleting] = useState<User | null>(null);
    const [perPage, setPerPage] = useTablePageSize('hoteliers');
    const [page, setPage] = useState(1);

    const lastPage = Math.max(1, Math.ceil(hoteliers.length / perPage));
    const safePage = Math.min(page, lastPage);
    const visibleHoteliers = useMemo(() => {
        const start = (safePage - 1) * perPage;
        return hoteliers.slice(start, start + perPage);
    }, [hoteliers, safePage, perPage]);

    function handleDelete(hotelier: User) {
        setDeleting(hotelier);
    }

    return (
        <>
            <Head title="Hoteliers — Tripfactory" />
            <AppLayout
                title="Hoteliers"
                subtitle="Create, update, and manage hotelier accounts on the marketplace."
                actions={
                    <button
                        type="button"
                        onClick={() => {
                            setEditing(null);
                            setShowCreate((prev) => !prev);
                        }}
                        className="cursor-pointer rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] px-4 py-2 text-sm font-bold text-white shadow-md shadow-blue-600/25 transition hover:brightness-110"
                    >
                        {showCreate ? 'Close Form' : '+ Add Hotelier'}
                    </button>
                }
            >
                {showCreate && <HotelierFormCard onClose={() => setShowCreate(false)} />}
                {editing && <HotelierFormCard key={editing.id} hotelier={editing} onClose={() => setEditing(null)} />}

                <div className="overflow-x-auto rounded-2xl border border-slate-200/80 bg-white shadow-xs">
                    <table className="min-w-full divide-y divide-slate-200 text-sm">
                        <thead className="bg-[#f4f7fc] text-left text-xs font-bold text-[#0f2544] uppercase">
                            <tr>
                                <th className="px-6 py-3">Hotelier</th>
                                <th className="px-6 py-3">Email</th>
                                <th className="px-6 py-3">Hotels</th>
                                <th className="px-6 py-3 text-right">Actions</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-stone-100">
                            {hoteliers.length === 0 ? (
                                <tr>
                                    <td colSpan={4} className="px-6 py-8 text-center text-stone-500">
                                        No hoteliers registered yet.
                                    </td>
                                </tr>
                            ) : (
                                visibleHoteliers.map((h) => (
                                    <tr key={h.id} className="hover:bg-stone-50/70">
                                        <td className="px-6 py-4 font-medium text-stone-900">{h.name}</td>
                                        <td className="px-6 py-4 text-stone-600">{h.email}</td>
                                        <td className="px-6 py-4 tabular-nums">
                                            <Link
                                                href={`/hotels?hotelier_id=${h.id}`}
                                                className="font-medium text-teal-700 hover:underline"
                                            >
                                                {hotelCounts[String(h.id)] ?? 0} properties
                                            </Link>
                                        </td>
                                        <td className="px-6 py-4 text-right">
                                            <div className="inline-flex items-center gap-2">
                                                <button
                                                    type="button"
                                                    onClick={() => {
                                                        setShowCreate(false);
                                                        setEditing(h);
                                                    }}
                                                    className="cursor-pointer rounded-md border border-stone-300 px-2.5 py-1 text-xs font-medium hover:bg-stone-100"
                                                >
                                                    Edit
                                                </button>
                                                <button
                                                    type="button"
                                                    onClick={() => handleDelete(h)}
                                                    className="cursor-pointer rounded-md border border-rose-200 bg-rose-50 px-2.5 py-1 text-xs font-medium text-rose-700 hover:bg-rose-100"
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
                </div>

                {hoteliers.length > 0 && (
                    <PaginationBar
                        page={safePage}
                        perPage={perPage}
                        total={hoteliers.length}
                        itemLabel="hoteliers"
                        onPageChange={setPage}
                        onPerPageChange={(next) => {
                            setPerPage(next);
                            setPage(1);
                        }}
                    />
                )}

                <ConfirmDialog
                    open={Boolean(deleting)}
                    title="Delete Hotelier Account?"
                    message={`Are you sure you want to delete hotelier "${deleting?.name ?? ''}"? All of their hotels will also be removed.`}
                    confirmLabel="Yes, Delete Hotelier"
                    onConfirm={() => {
                        if (deleting) {
                            router.delete(`/admin/hoteliers/${deleting.id}`, { onFinish: () => setDeleting(null) });
                        }
                    }}
                    onCancel={() => setDeleting(null)}
                />
            </AppLayout>
        </>
    );
}
