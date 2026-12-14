import type { AdminAccountRow } from '@/components/AdminAccountModal';
import type { HotelOption } from '@/components/HotelScopePicker';

interface Props {
    account: AdminAccountRow;
    currentUserId: number | null;
    superAdminCount: number;
    hotelById: Map<number, HotelOption>;
    onViewPermissions: (acc: AdminAccountRow) => void;
    onEdit: (acc: AdminAccountRow) => void;
    onDelete: (acc: AdminAccountRow) => void;
}

const ROLE_PALETTE = [
    'bg-blue-100 text-[#1d70d8]',
    'bg-indigo-100 text-indigo-800',
    'bg-emerald-100 text-emerald-800',
    'bg-purple-100 text-purple-800',
    'bg-teal-100 text-teal-800',
    'bg-rose-100 text-rose-800',
];

function roleBadgeClass(role: string, isSuper: boolean): string {
    if (!role) return 'bg-slate-100 text-slate-600';
    if (isSuper) return 'bg-amber-100 text-amber-900';
    let hash = 0;
    for (let i = 0; i < role.length; i++) hash = (hash * 31 + role.charCodeAt(i)) >>> 0;
    return ROLE_PALETTE[hash % ROLE_PALETTE.length];
}

export function UserDirectoryCard({
    account: adm, currentUserId, superAdminCount, hotelById, onViewPermissions, onEdit, onDelete,
}: Props) {
    const isSuper = Boolean(adm.is_superadmin || adm.role === 'superadmin');
    const isAdminPortal = adm.portal_access === 'admin' && !isSuper;
    const isSelf = adm.id === currentUserId;
    const canDelete = !isSelf && (!isSuper || superAdminCount > 1);

    return (
        <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs transition hover:border-slate-300">
            <div className="flex flex-wrap items-center justify-between gap-3">
                <div>
                    <div className="flex flex-wrap items-center gap-2">
                        <h3 className="text-base font-extrabold text-[#0f2544]">{adm.name}</h3>
                        <span className={`rounded-full px-2.5 py-0.5 text-[11px] font-bold uppercase ${roleBadgeClass(adm.role, isSuper)}`}>
                            {adm.role || 'no role'}
                        </span>
                        {isAdminPortal && (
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
                    {isAdminPortal && adm.hotel_scope === 'assigned' && (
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

                    {isSelf ? (
                        <span className="rounded-xl bg-amber-50 px-3 py-1.5 text-xs font-bold text-amber-800">
                            Current Account
                        </span>
                    ) : (
                        <>
                            <button
                                type="button"
                                onClick={() => onEdit(adm)}
                                className="cursor-pointer rounded-xl border border-blue-200 bg-blue-50 px-3 py-1.5 text-xs font-bold text-[#1d70d8] hover:bg-blue-100"
                            >
                                Edit / Role
                            </button>
                            {canDelete ? (
                                <button
                                    type="button"
                                    onClick={() => onDelete(adm)}
                                    className="cursor-pointer rounded-xl border border-rose-200 px-3 py-1.5 text-xs font-bold text-rose-600 hover:bg-rose-50"
                                >
                                    Delete
                                </button>
                            ) : (
                                <span className="rounded-xl bg-amber-50 px-3 py-1.5 text-xs font-bold text-amber-800">
                                    Last SuperAdmin
                                </span>
                            )}
                        </>
                    )}
                </div>
            </div>
        </div>
    );
}