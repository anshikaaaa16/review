import { useMemo } from 'react';

import type { PermissionItem } from '@/types/models';

interface Props {
    items: PermissionItem[];
    emptyText?: string;
}

function formatModuleTitle(mod: string): string {
    return mod
        .split(/[_-]+/)
        .filter(Boolean)
        .map((w) => w.charAt(0).toUpperCase() + w.slice(1))
        .join(' ');
}

function formatFallbackDescription(name: string): string {
    const parts = name.split('.');
    if (parts.length === 2) {
        const action = parts[1].replace(/[_-]+/g, ' ');
        const subject = parts[0].replace(/[_-]+/g, ' ');
        return `${action.charAt(0).toUpperCase() + action.slice(1)} ${subject}`;
    }
    return name.replace(/[._-]+/g, ' ');
}

export function CapabilitiesList({ items, emptyText = 'No capabilities assigned yet.' }: Props) {
    const grouped = useMemo(() => {
        const map = new Map<string, PermissionItem[]>();
        for (const item of items) {
            const mod = item.module || item.name.split('.')[0] || 'general';
            if (!map.has(mod)) map.set(mod, []);
            map.get(mod)!.push(item);
        }
        return Array.from(map.entries());
    }, [items]);

    if (grouped.length === 0) {
        return (
            <div className="rounded-xl border border-dashed border-slate-300 p-5 text-center text-xs text-slate-500">
                {emptyText}
            </div>
        );
    }

    return (
        <div className="space-y-3">
            {grouped.map(([mod, list]) => (
                <div key={mod} className="rounded-xl border border-slate-200/80 bg-slate-50/70 p-3.5">
                    <div className="mb-2 flex items-center justify-between">
                        <h3 className="text-xs font-extrabold tracking-wide text-[#0f2544] uppercase">
                            {formatModuleTitle(mod)}
                        </h3>
                        <span className="rounded-full bg-white px-2 py-0.5 text-[11px] font-bold text-slate-500 shadow-2xs">
                            {list.length}
                        </span>
                    </div>
                    <ul className="space-y-1.5">
                        {list.map((perm) => (
                            <li key={perm.name} className="flex items-start gap-2 text-xs text-slate-700">
                                <span className="mt-0.5 inline-flex h-4 w-4 shrink-0 items-center justify-center rounded-full bg-emerald-100 text-[10px] font-bold text-emerald-700">
                                    ✓
                                </span>
                                <span className="leading-snug font-medium">
                                    {perm.description || formatFallbackDescription(perm.name)}
                                </span>
                            </li>
                        ))}
                    </ul>
                </div>
            ))}
        </div>
    );
}
