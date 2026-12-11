export function StatusBadge({
    active,
    activeLabel = 'Active',
    inactiveLabel = 'Inactive',
}: {
    active: boolean;
    activeLabel?: string;
    inactiveLabel?: string;
}) {
    return (
        <span
            className={
                active
                    ? 'inline-flex items-center gap-1.5 rounded-full bg-emerald-50 px-2.5 py-0.5 text-xs font-medium text-emerald-700 ring-1 ring-emerald-600/20'
                    : 'inline-flex items-center gap-1.5 rounded-full bg-stone-100 px-2.5 py-0.5 text-xs font-medium text-stone-600 ring-1 ring-stone-500/20'
            }
        >
            <span
                className={active ? 'h-1.5 w-1.5 rounded-full bg-emerald-500' : 'h-1.5 w-1.5 rounded-full bg-stone-400'}
            />
            {active ? activeLabel : inactiveLabel}
        </span>
    );
}

export function RoleBadge({ role }: { role: string }) {
    const isAdmin = role === 'admin' || role === 'superadmin';

    return (
        <span
            className={
                isAdmin
                    ? 'inline-flex items-center rounded-md bg-slate-900 px-2 py-0.5 text-xs font-medium text-white capitalize'
                    : 'inline-flex items-center rounded-md bg-teal-50 px-2 py-0.5 text-xs font-medium text-teal-800 ring-1 ring-teal-700/20 capitalize'
            }
        >
            {role || 'No role'}
        </span>
    );
}
