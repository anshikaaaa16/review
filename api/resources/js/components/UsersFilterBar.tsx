import { useMemo } from 'react';

import type { PermissionItem, RoleItem } from '@/types/models';

export interface UserDirectoryFilters {
    role: string;
    permission: string;
    query: string;
}

interface Props {
    filters: UserDirectoryFilters;
    panelOpen: boolean;
    onTogglePanel: () => void;
    onChange: (next: UserDirectoryFilters) => void;
    totalUsers: number;
    roleCounts: Record<string, number>;
    allRoles: RoleItem[];
    everyPermission: PermissionItem[];
    matchedCount: number;
}

function formatRoleLabel(name: string): string {
    if (!name) return 'No Role';
    return name.charAt(0).toUpperCase() + name.slice(1);
}

export function UsersFilterBar({
    filters,
    panelOpen,
    onTogglePanel,
    onChange,
    totalUsers,
    roleCounts,
    allRoles,
    everyPermission,
    matchedCount,
}: Props) {
    const roleOptions = useMemo(() => {
        const opts = [{ value: 'all', label: 'All Roles' }];
        for (const r of allRoles) {
            opts.push({ value: r.name, label: formatRoleLabel(r.name) });
        }
        if ((roleCounts.none ?? 0) > 0) {
            opts.push({ value: 'none', label: 'No Role' });
        }
        return opts;
    }, [allRoles, roleCounts.none]);

    const permsByModule = useMemo(() => {
        const map = new Map<string, PermissionItem[]>();
        for (const p of everyPermission) {
            const mod = p.module || 'general';
            if (!map.has(mod)) map.set(mod, []);
            map.get(mod)!.push(p);
        }
        return Array.from(map.entries());
    }, [everyPermission]);

    const activeCount =
        (filters.role !== 'all' && filters.role !== '' ? 1 : 0) +
        (filters.permission !== '' ? 1 : 0) +
        (filters.query.trim() !== '' ? 1 : 0);

    const reset = () => onChange({ role: 'all', permission: '', query: '' });

    return (
        <div className="mb-5 space-y-3">
            <div className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-slate-200 bg-white px-4 py-3 shadow-xs">
                <div className="flex flex-wrap items-center gap-2">
                    <span className="text-xs font-bold text-[#0f2544]">
                        Directory ({totalUsers} total)
                    </span>
                    <span className="text-xs font-semibold text-slate-500">
                        &middot; Matching <strong className="text-[#0f2544]">{matchedCount}</strong>{' '}
                        {matchedCount === 1 ? 'user' : 'users'}
                    </span>
                </div>

                <div className="flex flex-wrap items-center gap-2">
                    {activeCount > 0 && (
                        <button type="button" onClick={reset} className="cursor-pointer text-xs font-bold text-[#1d70d8] hover:underline">
                            Reset Filters
                        </button>
                    )}
                    <button
                        type="button"
                        onClick={onTogglePanel}
                        className={`inline-flex cursor-pointer items-center gap-1.5 rounded-xl border px-3.5 py-2 text-xs font-bold transition ${
                            panelOpen || activeCount > 0
                                ? 'border-[#1d70d8] bg-blue-50 text-[#1d70d8]'
                                : 'border-slate-200 bg-white text-slate-700 hover:bg-slate-50'
                        }`}
                    >
                        <svg className="h-3.5 w-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2">
                            <path strokeLinecap="round" strokeLinejoin="round" d="M3 4h18l-7 8v6l-4 2v-8L3 4z" />
                        </svg>
                        Filter by Roles
                        {activeCount > 0 && (
                            <span className="inline-flex h-4 min-w-4 items-center justify-center rounded-full bg-[#1d70d8] px-1 text-[10px] font-extrabold text-white">
                                {activeCount}
                            </span>
                        )}
                    </button>
                </div>
            </div>

            {panelOpen && (
                <div className="rounded-2xl border border-blue-200/80 bg-gradient-to-b from-blue-50/40 to-white p-4 shadow-xs">
                    <div className="mb-3.5">
                        <span className="mb-1.5 block text-[11px] font-extrabold tracking-wider text-slate-500 uppercase">
                            Roles
                        </span>
                        <div className="flex flex-wrap gap-1.5">
                            {roleOptions.map((opt) => {
                                const currentRole = filters.role || 'all';
                                const active = currentRole === opt.value;
                                return (
                                    <button
                                        key={opt.value}
                                        type="button"
                                        onClick={() => onChange({ ...filters, role: opt.value })}
                                        className={`cursor-pointer rounded-full px-3 py-1.5 text-xs font-bold transition ${
                                            active
                                                ? 'bg-[#1d70d8] text-white shadow-xs'
                                                : 'border border-slate-200 bg-white text-slate-700 hover:border-blue-300 hover:bg-blue-50/50'
                                        }`}
                                    >
                                        {opt.label}{' '}
                                        <span className={active ? 'text-blue-100' : 'text-slate-400'}>
                                            ({roleCounts[opt.value] ?? 0})
                                        </span>
                                    </button>
                                );
                            })}
                        </div>
                    </div>

                    <div className="grid gap-3 md:grid-cols-2">
                        <div>
                            <label className="mb-1 block text-[11px] font-extrabold tracking-wider text-slate-500 uppercase">
                                Filter by Permission
                            </label>
                            <select
                                value={filters.permission}
                                onChange={(e) => onChange({ ...filters, permission: e.target.value })}
                                className="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-xs font-semibold text-slate-800 focus:border-[#1d70d8] focus:outline-none"
                            >
                                <option value="">All Permissions ({everyPermission.length})</option>
                                {permsByModule.map(([mod, list]) => (
                                    <optgroup key={mod} label={mod.toUpperCase()}>
                                        {list.map((p) => (
                                            <option key={p.id} value={p.name}>
                                                {p.description ? `${p.description} (${p.name})` : p.name}
                                            </option>
                                        ))}
                                    </optgroup>
                                ))}
                            </select>
                        </div>

                        <div>
                            <label className="mb-1 block text-[11px] font-extrabold tracking-wider text-slate-500 uppercase">
                                Search by Name or Email
                            </label>
                            <input
                                type="text"
                                value={filters.query}
                                onChange={(e) => onChange({ ...filters, query: e.target.value })}
                                placeholder="Type user name or email..."
                                className="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-xs font-medium text-slate-800 placeholder:text-slate-400 focus:border-[#1d70d8] focus:outline-none"
                            />
                        </div>
                    </div>
                </div>
            )}
        </div>
    );
}