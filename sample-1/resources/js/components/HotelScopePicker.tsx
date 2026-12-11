export interface HotelOption {
    id: number;
    name: string;
    city: string;
}

interface Props {
    scope: 'all' | 'assigned';
    allHotels: HotelOption[];
    assignedIds: number[];
    onScopeChange: (scope: 'all' | 'assigned') => void;
    onAssignedChange: (ids: number[]) => void;
}

export function HotelScopePicker({ scope, allHotels, assignedIds, onScopeChange, onAssignedChange }: Props) {
    function toggleHotel(id: number) {
        if (assignedIds.includes(id)) {
            onAssignedChange(assignedIds.filter((x) => x !== id));
        } else {
            onAssignedChange([...assignedIds, id]);
        }
    }

    return (
        <div className="space-y-3">
            <div>
                <h3 className="text-sm font-extrabold text-[#0f2544]">Hotel Territory &amp; Sales Scope</h3>
                <p className="text-xs text-slate-500">
                    Restrict this Admin so they can only view and manage assigned hotels, their buyouts, and their B2B sales.
                </p>
            </div>

            <div className="grid gap-2.5 sm:grid-cols-2">
                <button
                    type="button"
                    onClick={() => onScopeChange('all')}
                    className={`cursor-pointer rounded-xl border p-3 text-left transition ${
                        scope === 'all'
                            ? 'border-[#1d70d8] bg-blue-50/70 ring-1 ring-[#1d70d8]'
                            : 'border-slate-200 bg-white hover:bg-slate-50'
                    }`}
                >
                    <p className="text-xs font-extrabold text-[#0f2544]">All Hotels (Global Admin)</p>
                    <p className="mt-0.5 text-[11px] text-slate-500">Can see overall marketplace sales, all hotels, and all buyouts.</p>
                </button>
                <button
                    type="button"
                    onClick={() => onScopeChange('assigned')}
                    className={`cursor-pointer rounded-xl border p-3 text-left transition ${
                        scope === 'assigned'
                            ? 'border-[#1d70d8] bg-blue-50/70 ring-1 ring-[#1d70d8]'
                            : 'border-slate-200 bg-white hover:bg-slate-50'
                    }`}
                >
                    <p className="text-xs font-extrabold text-[#0f2544]">Assigned Hotels Only (Territory)</p>
                    <p className="mt-0.5 text-[11px] text-slate-500">Sees ONLY selected hotels, their purchases, and their sales/margin.</p>
                </button>
            </div>

            {scope === 'assigned' && (
                <div className="rounded-xl border border-slate-200 bg-slate-50/70 p-3">
                    <div className="mb-2 flex items-center justify-between">
                        <span className="text-[11px] font-bold text-slate-600 uppercase">
                            Select Assigned Hotels ({assignedIds.length} selected)
                        </span>
                        <div className="flex gap-2">
                            <button
                                type="button"
                                onClick={() => onAssignedChange(allHotels.map((h) => h.id))}
                                className="cursor-pointer text-[11px] font-bold text-[#1d70d8] hover:underline"
                            >
                                Select all
                            </button>
                            <button
                                type="button"
                                onClick={() => onAssignedChange([])}
                                className="cursor-pointer text-[11px] font-bold text-slate-500 hover:underline"
                            >
                                Clear
                            </button>
                        </div>
                    </div>
                    {allHotels.length === 0 ? (
                        <p className="text-xs text-slate-500">No hotels onboarded yet.</p>
                    ) : (
                        <div className="grid max-h-44 gap-2 overflow-y-auto sm:grid-cols-2">
                            {allHotels.map((h) => {
                                const checked = assignedIds.includes(h.id);
                                return (
                                    <label
                                        key={h.id}
                                        className={`flex cursor-pointer items-center gap-2 rounded-lg border px-2.5 py-2 text-xs transition ${
                                            checked ? 'border-[#1d70d8] bg-white font-semibold text-[#0f2544]' : 'border-slate-200 bg-white/70 text-slate-600'
                                        }`}
                                    >
                                        <input
                                            type="checkbox"
                                            checked={checked}
                                            onChange={() => toggleHotel(h.id)}
                                            className="h-3.5 w-3.5 accent-[#1d70d8]"
                                        />
                                        <span className="min-w-0 flex-1 truncate">
                                            {h.name} <span className="text-[11px] font-normal text-slate-400">· {h.city}</span>
                                        </span>
                                    </label>
                                );
                            })}
                        </div>
                    )}
                </div>
            )}
        </div>
    );
}
