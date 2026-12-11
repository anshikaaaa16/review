import type { PermissionItem } from '../types/models';

interface Props {
    allPermissions: PermissionItem[];
    selected: string[];
    onChange: (next: string[]) => void;
}

export function PermissionToggleGrid({ allPermissions, selected, onChange }: Props) {
    const grouped = allPermissions.reduce<Record<string, PermissionItem[]>>((acc, p) => {
        const key = p.module || 'general';
        acc[key] = acc[key] ? [...acc[key], p] : [p];
        return acc;
    }, {});

    function toggle(name: string) {
        if (selected.includes(name)) {
            onChange(selected.filter((x) => x !== name));
        } else {
            onChange([...selected, name]);
        }
    }

    return (
        <div className="space-y-4">
            <div className="flex flex-wrap items-center justify-between gap-2">
                <p className="text-xs font-bold tracking-wide text-slate-600 uppercase">
                    Enabled Permissions ({selected.length} / {allPermissions.length})
                </p>
                <div className="flex gap-2">
                    <button
                        type="button"
                        onClick={() => onChange(allPermissions.map((p) => p.name))}
                        className="cursor-pointer rounded-lg border border-blue-200 bg-blue-50 px-2.5 py-1 text-[11px] font-bold text-[#1d70d8] hover:bg-blue-100"
                    >
                        Enable All
                    </button>
                    <button
                        type="button"
                        onClick={() => onChange([])}
                        className="cursor-pointer rounded-lg border border-slate-200 px-2.5 py-1 text-[11px] font-bold text-slate-600 hover:bg-slate-100"
                    >
                        Clear All
                    </button>
                </div>
            </div>

            <div className="grid gap-3 sm:grid-cols-2">
                {Object.entries(grouped).map(([moduleName, perms]) => (
                    <div key={moduleName} className="rounded-xl border border-slate-200 bg-slate-50/70 p-3.5">
                        <p className="mb-2.5 text-xs font-extrabold tracking-wider text-[#0f2544] uppercase">{moduleName}</p>
                        <div className="space-y-2">
                            {perms.map((perm) => {
                                const enabled = selected.includes(perm.name);
                                return (
                                    <label key={perm.id} className="flex cursor-pointer items-center justify-between gap-3 rounded-lg bg-white px-3 py-2 shadow-2xs">
                                        <div className="min-w-0">
                                            <p className="font-mono text-xs font-bold text-slate-800">{perm.name}</p>
                                            {perm.description && <p className="truncate text-[11px] text-slate-500">{perm.description}</p>}
                                        </div>
                                        <button
                                            type="button"
                                            role="switch"
                                            aria-checked={enabled}
                                            onClick={() => toggle(perm.name)}
                                            className={`relative inline-flex h-6 w-11 shrink-0 cursor-pointer items-center rounded-full transition-colors ${
                                                enabled ? 'bg-[#1d70d8]' : 'bg-slate-300'
                                            }`}
                                        >
                                            <span
                                                className={`inline-block h-4 w-4 transform rounded-full bg-white shadow-xs transition-transform ${
                                                    enabled ? 'translate-x-6' : 'translate-x-1'
                                                }`}
                                            />
                                        </button>
                                    </label>
                                );
                            })}
                        </div>
                    </div>
                ))}
            </div>
        </div>
    );
}
