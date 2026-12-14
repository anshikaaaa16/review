import { useMemo } from 'react';
import { createPortal } from 'react-dom';

import type { AdminAccountRow } from '@/components/AdminAccountModal';
import type { PermissionItem } from '@/types/models';

interface Props {
    account: AdminAccountRow;
    everyPermission: PermissionItem[];
    onClose: () => void;
}

export function UserPermissionsModal({ account, everyPermission, onClose }: Props) {
    const grouped = useMemo(() => {
        const meta = new Map(everyPermission.map((p) => [p.name, p]));
        const map = new Map<string, { name: string; description: string | null }[]>();
        for (const permName of account.permissions) {
            const dbItem = meta.get(permName);
            const mod = dbItem?.module || permName.split('.')[0] || 'general';
            if (!map.has(mod)) map.set(mod, []);
            map.get(mod)!.push({
                name: permName,
                description: dbItem?.description ?? null,
            });
        }
        return Array.from(map.entries());
    }, [account.permissions, everyPermission]);

    return createPortal(
        <div
            className="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/55 p-4 backdrop-blur-xs"
            onClick={onClose}
        >
            <div
                className="flex max-h-[85vh] w-full max-w-2xl flex-col overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-2xl"
                onClick={(e) => e.stopPropagation()}
            >
                <div className="flex items-start justify-between gap-3 border-b border-slate-200 px-5 py-4">
                    <div>
                        <h2 className="text-base font-extrabold text-[#0f2544]">
                            {account.name} &mdash; Permissions ({account.permissions.length})
                        </h2>
                        <p className="mt-0.5 text-xs text-slate-500">
                            {account.email} &middot; Role: <strong className="uppercase">{account.role || 'no role'}</strong>
                        </p>
                    </div>
                    <button
                        type="button"
                        onClick={onClose}
                        className="cursor-pointer rounded-lg px-2 py-1 text-sm font-bold text-slate-500 hover:bg-slate-100 hover:text-slate-800"
                        aria-label="Close"
                    >
                        ✕
                    </button>
                </div>

                <div className="flex-1 space-y-4 overflow-y-auto p-5">
                    {grouped.length === 0 ? (
                        <div className="rounded-xl border border-dashed border-slate-300 p-8 text-center">
                            <p className="text-sm font-semibold text-slate-600">No permissions assigned to this user.</p>
                        </div>
                    ) : (
                        grouped.map(([mod, items]) => (
                            <div key={mod} className="rounded-xl border border-slate-200 bg-slate-50/60 p-3.5">
                                <div className="mb-2 flex items-center justify-between">
                                    <span className="text-[11px] font-extrabold tracking-wider text-[#0f2544] uppercase">
                                        {mod}
                                    </span>
                                    <span className="rounded-full bg-white px-2 py-0.5 text-[11px] font-bold text-slate-500">
                                        {items.length}
                                    </span>
                                </div>
                                <div className="grid gap-2 sm:grid-cols-2">
                                    {items.map((item) => (
                                        <div key={item.name} className="rounded-lg border border-slate-200/80 bg-white px-3 py-2">
                                            <p className="font-mono text-xs font-bold text-[#1d70d8]">{item.name}</p>
                                            {item.description && (
                                                <p className="mt-0.5 text-[11px] text-slate-500">{item.description}</p>
                                            )}
                                        </div>
                                    ))}
                                </div>
                            </div>
                        ))
                    )}
                </div>

                <div className="flex justify-end border-t border-slate-200 bg-slate-50 px-5 py-3">
                    <button
                        type="button"
                        onClick={onClose}
                        className="cursor-pointer rounded-xl bg-[#0f2544] px-4 py-2 text-xs font-bold text-white hover:bg-[#163661]"
                    >
                        Close
                    </button>
                </div>
            </div>
        </div>,
        document.body,
    );
}