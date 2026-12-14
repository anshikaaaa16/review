import { useMemo } from 'react';
import { createPortal } from 'react-dom';

import type { AdminAccountRow } from '@/components/AdminAccountModal';
import { CapabilitiesList } from '@/components/CapabilitiesList';
import type { PermissionItem } from '@/types/models';

interface Props {
    account: AdminAccountRow;
    everyPermission: PermissionItem[];
    onClose: () => void;
}

export function UserPermissionsModal({ account, everyPermission, onClose }: Props) {
    const items = useMemo(() => {
        const meta = new Map(everyPermission.map((p) => [p.name, p]));
        return account.permissions.map((permName, idx) => {
            const dbItem = meta.get(permName);
            return (
                dbItem ?? {
                    id: idx + 1,
                    name: permName,
                    module: permName.split('.')[0] || 'general',
                    description: null,
                }
            );
        });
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
                            {account.name} &mdash; What They Can Do ({items.length})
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

                <div className="flex-1 overflow-y-auto p-5">
                    <CapabilitiesList items={items} emptyText="No permissions assigned to this user." />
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
