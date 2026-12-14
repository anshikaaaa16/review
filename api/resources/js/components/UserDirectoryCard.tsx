import { Link } from '@inertiajs/react';

import type { AdminAccountRow } from '@/components/AdminAccountModal';
import type { HotelOption } from '@/components/HotelScopePicker';

interface Props {
    account: AdminAccountRow;
    currentUserId: number | null;
    hotelById: Map<number, HotelOption>;
    onViewPermissions: (acc: AdminAccountRow) => void;
    onEdit: (acc: AdminAccountRow) => void;
    onDelete: (acc: AdminAccountRow) => void;
}

function roleBadgeClass(role: string): string {
    switch (role) {
        case 'superadmin':
            return 'bg-amber-100 text-amber-900';
        case 'admin':
            return 'bg-blue-100 text-[#1d70d8]';
        case 'agent':
            return 'bg-indigo-100 text-indigo-800';
        case 'hotelier':
            return 'bg-emerald-100 text-emerald-800';
        default:
            return 'bg-slate-100 text-slate-600';
    }
}

export function UserDirectoryCard({
    account: adm, currentUserId, hotelById, onViewPermissions, onEdit, onDelete,
}: Props) {
    const isSuper = adm.role === 'superadmin';
    const isAdmin = adm.role === 'admin';
    const isAgent = adm.role === 'agent';
    const isHotelier = adm.role === 'hotelier';

    return (
        <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs transition hover:border-slate-300">
            <div className="flex flex-wrap items-center justify-between gap-3">
                <div>
                    <div className="flex flex-wrap items-center gap-2">
                        <h3 className="text-base font-extrabold text-[#0f2544]">{adm.name}</h3>
                        <span className={`rounded-full px-2.5 py-0.5 text-[11px] font-bold uppercase ${roleBadgeClass(adm.role)}`}>
                            {adm.role || 'no role'}
                        </span>
                        {isAdmin && (
                            <span className={`rounded-full px-2.5 py-0.5 text-[11px] font-bold ${
                                adm.hotel_scope === 'assigned' ? 'bg-purple-100 text-purple-800' : 'bg-emerald-100 text-emerald-800'
                            }`}>
                                {adm.hotel_scope === 'assigned'
                                    ? `Territory: ${(adm.assigned_hotel_ids ?? []).length} Assigned Hotel(s)`
                                    : 'Global: All Hotels'}
                            </span>
                        )}
                    </div>
                    <p className="mt-0.5 text-xs text-slate-500">{adm.email}</p>
                    {isAdmin && adm.hotel_scope === 'assigned' && (
                        <p className="mt-1 text-xs font-medium text-purple-800">
                            Assigned:{' '}
                            {(adm.assigned_hotel_ids ?? []).length === 0
                                ? 'None (cannot view any hotel sales or buyouts)'
                                : (adm.assigned_hotel_ids ?? []).map((id) => hotelById.get(id)?.name ?? `Hotel #${id}`).join(', ')}
                        </p>
                    )}
                </div>

                <div className="flex flex-wrap items-center gap-2">
                    <button
                        type="button"
                        onClick={() => onViewPermissions(adm)}
                        className="cursor-pointer rounded-xl border border-slate-200 bg-slate-50 px-3 py-1.5 text-xs font-bold text-slate-700 hover:border-blue-300 hover:bg-blue-50 hover:text-[#1d70d8]"
                    >
                        View Permissions ({adm.permissions.length})
                    </button>

                    {isSuper ? (
                        <>
                            <span className="rounded-xl bg-amber-50 px-3 py-1.5 text-xs font-bold text-amber-800">
                                {adm.id === currentUserId ? 'Current SuperAdmin' : 'Protected SuperAdmin'}
                            </span>
                            {adm.id !== currentUserId && (
                                <button type="button" onClick={() => onEdit(adm)} className="cursor-pointer rounded-xl border border-blue-200 bg-blue-50 px-3 py-1.5 text-xs font-bold text-[#1d70d8] hover:bg-blue-100">
                                    Edit Details
                                </button>
                            )}
                        </>
                    ) : isAdmin ? (
                        <>
                            <button type="button" onClick={() => onEdit(adm)} className="cursor-pointer rounded-xl border border-blue-200 bg-blue-50 px-3 py-1.5 text-xs font-bold text-[#1d70d8] hover:bg-blue-100">
                                Edit
                            </button>
                            <button type="button" onClick={() => onDelete(adm)} className="cursor-pointer rounded-xl border border-rose-200 px-3 py-1.5 text-xs font-bold text-rose-600 hover:bg-rose-50">
                                Delete
                            </button>
                        </>
                    ) : isAgent ? (
                        <Link href="/admin/agents" className="rounded-xl border border-indigo-200 bg-indigo-50 px-3 py-1.5 text-xs font-bold text-indigo-700 hover:bg-indigo-100">
                            Manage Agent &rarr;
                        </Link>
                    ) : isHotelier ? (
                        <Link href="/admin/hoteliers" className="rounded-xl border border-emerald-200 bg-emerald-50 px-3 py-1.5 text-xs font-bold text-emerald-700 hover:bg-emerald-100">
                            Manage Hotelier &rarr;
                        </Link>
                    ) : (
                        <span className="rounded-xl bg-slate-100 px-3 py-1.5 text-xs font-semibold text-slate-500">Unassigned</span>
                    )}
                </div>
            </div>
        </div>
    );
}