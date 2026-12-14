import type { User } from '../types/models';

export type SortOption = 'best_selling' | 'relevance' | 'price_asc' | 'price_desc';
export type ViewMode = 'horizontal' | 'vertical';

interface Props {
    totalCount: number;
    sortBy: SortOption;
    onSortChange: (sort: SortOption) => void;
    viewMode: ViewMode;
    onViewChange: (mode: ViewMode) => void;
    isAdmin: boolean;
    hoteliers: User[];
    selectedHotelierId: number | null;
    onFilterHotelier: (id: string) => void;
}

export function HotelListToolbar({
    totalCount,
    sortBy,
    onSortChange,
    viewMode,
    onViewChange,
    isAdmin,
    hoteliers,
    selectedHotelierId,
    onFilterHotelier,
}: Props) {
    const viewBtn = (active: boolean) =>
        `inline-flex cursor-pointer items-center justify-center rounded-lg p-2 transition ${
            active
                ? 'bg-[#1d70d8] text-white shadow-xs'
                : 'text-slate-500 hover:bg-blue-50 hover:text-[#0f2544]'
        }`;

    return (
        <div className="mb-5 flex flex-col justify-between gap-3 rounded-2xl border border-slate-200/80 bg-white p-3.5 shadow-xs sm:flex-row sm:flex-wrap sm:items-center">
            <div className="flex flex-wrap items-center gap-3">
                <span className="rounded-lg bg-blue-50 px-2.5 py-1 text-xs font-bold text-[#0f2544]">
                    {totalCount} {totalCount === 1 ? 'Hotel' : 'Hotels'}
                </span>

                {isAdmin && (
                    <div className="flex items-center gap-2">
                        <label className="text-xs font-semibold text-slate-500">Hotelier:</label>
                        <select
                            value={selectedHotelierId ? String(selectedHotelierId) : ''}
                            onChange={(e) => onFilterHotelier(e.target.value)}
                            className="rounded-lg border border-slate-200 bg-slate-50 px-2.5 py-1.5 text-xs font-medium text-[#0f2544] focus:border-[#1d70d8] focus:outline-none"
                        >
                            <option value="">All hoteliers</option>
                            {hoteliers.map((h) => (
                                <option key={h.id} value={h.id}>
                                    {h.name}
                                </option>
                            ))}
                        </select>
                    </div>
                )}
            </div>

            <div className="flex flex-wrap items-center gap-3">
                <div className="flex items-center gap-2">
                    <label htmlFor="hotel-sort" className="text-xs font-semibold text-slate-500">
                        Sort by:
                    </label>
                    <select
                        id="hotel-sort"
                        value={sortBy}
                        onChange={(e) => onSortChange(e.target.value as SortOption)}
                        className="cursor-pointer rounded-lg border border-slate-200 bg-slate-50 px-3 py-1.5 text-xs font-semibold text-[#0f2544] focus:border-[#1d70d8] focus:outline-none"
                    >
                        <option value="best_selling">Best Selling</option>
                        <option value="relevance">Relevance</option>
                        <option value="price_asc">Price: Low to High</option>
                        <option value="price_desc">Price: High to Low</option>
                    </select>
                </div>

                <div className="inline-flex items-center gap-1" role="group" aria-label="View layout">
                    <button
                        type="button"
                        onClick={() => onViewChange('horizontal')}
                        className={viewBtn(viewMode === 'horizontal')}
                        title="Horizontal grid view"
                        aria-label="Horizontal grid view"
                    >
                        <svg viewBox="0 0 24 24" className="h-4 w-4" fill="none" stroke="currentColor" strokeWidth="2">
                            <rect x="3" y="3" width="7" height="7" rx="1" />
                            <rect x="14" y="3" width="7" height="7" rx="1" />
                            <rect x="3" y="14" width="7" height="7" rx="1" />
                            <rect x="14" y="14" width="7" height="7" rx="1" />
                        </svg>
                    </button>
                    <button
                        type="button"
                        onClick={() => onViewChange('vertical')}
                        className={viewBtn(viewMode === 'vertical')}
                        title="Vertical list view"
                        aria-label="Vertical list view"
                    >
                        <svg viewBox="0 0 24 24" className="h-4 w-4" fill="none" stroke="currentColor" strokeWidth="2">
                            <path strokeLinecap="round" strokeLinejoin="round" d="M4 6h16M4 12h16M4 18h16" />
                        </svg>
                    </button>
                </div>
            </div>
        </div>
    );
}
