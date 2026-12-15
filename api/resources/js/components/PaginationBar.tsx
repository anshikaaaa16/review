import { useEffect, useState } from 'react';

import { DEFAULT_PAGE_SIZE, MAX_PAGE_SIZE, MIN_PAGE_SIZE } from '@/store/appStore';

const PRESETS = [10, 25, 50, 100] as const;

export interface PaginationBarProps {
    page: number;
    perPage: number;
    total: number;
    lastPage?: number;
    from?: number;
    to?: number;
    itemLabel?: string;
    onPageChange: (nextPage: number) => void;
    onPerPageChange: (nextPerPage: number) => void;
}

export function PaginationBar({
    page, perPage, total, lastPage: expLast, from: expFrom, to: expTo, itemLabel = 'items', onPageChange, onPerPageChange,
}: PaginationBarProps) {
    const size = Math.max(MIN_PAGE_SIZE, Math.min(MAX_PAGE_SIZE, perPage || DEFAULT_PAGE_SIZE));
    const lastPage = expLast ?? Math.max(1, Math.ceil(total / size));
    const curPage = Math.max(1, Math.min(page, lastPage));
    const from = expFrom ?? (total === 0 ? 0 : (curPage - 1) * size + 1);
    const to = expTo ?? (total === 0 ? 0 : Math.min(curPage * size, total));

    const isPreset = (PRESETS as readonly number[]).includes(size);
    const [customMode, setCustomMode] = useState(!isPreset);
    const [customInput, setCustomInput] = useState(String(size));

    useEffect(() => {
        setCustomInput(String(size));
        setCustomMode(!(PRESETS as readonly number[]).includes(size));
    }, [size]);

    function applyCustom() {
        const parsed = parseInt(customInput.trim(), 10);
        if (Number.isNaN(parsed)) {
            setCustomInput(String(size));
            return;
        }
        const clamped = Math.max(MIN_PAGE_SIZE, Math.min(MAX_PAGE_SIZE, parsed));
        setCustomInput(String(clamped));
        if ((PRESETS as readonly number[]).includes(clamped)) setCustomMode(false);
        if (clamped !== size) onPerPageChange(clamped);
    }

    return (
        <div className="mt-4 flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-slate-200 bg-white px-4 py-3 text-xs shadow-xs">
            <div className="flex flex-wrap items-center gap-2.5 text-slate-600">
                <span>
                    Showing <strong className="text-[#0f2544]">{from}</strong>&ndash;
                    <strong className="text-[#0f2544]">{to}</strong> of{' '}
                    <strong className="text-[#0f2544]">{total}</strong> {itemLabel}
                </span>
                <select
                    aria-label="Rows per page"
                    value={customMode ? 'custom' : String(size)}
                    onChange={(e) => {
                        if (e.target.value === 'custom') {
                            setCustomMode(true);
                            setCustomInput(String(size));
                            return;
                        }
                        setCustomMode(false);
                        onPerPageChange(Number(e.target.value));
                    }}
                    className="cursor-pointer rounded-lg border border-slate-200 bg-slate-50 px-2 py-1 text-xs font-semibold text-slate-700"
                >
                    <option value="10">10 / page (Default)</option>
                    <option value="25">25 / page</option>
                    <option value="50">50 / page</option>
                    <option value="100">100 / page</option>
                    <option value="custom">{!isPreset ? `Custom (${size} / page)` : 'Custom...'}</option>
                </select>

                {customMode && (
                    <div className="inline-flex items-center gap-1.5">
                        <input
                            type="number"
                            min={MIN_PAGE_SIZE}
                            max={MAX_PAGE_SIZE}
                            value={customInput}
                            onChange={(e) => setCustomInput(e.target.value)}
                            onKeyDown={(e) => {
                                if (e.key === 'Enter') {
                                    e.preventDefault();
                                    applyCustom();
                                }
                            }}
                            placeholder="1-100"
                            aria-label="Custom rows per page"
                            className="w-18 rounded-lg border border-slate-300 bg-white px-2 py-1 text-xs font-semibold text-[#0f2544] focus:border-[#1d70d8] focus:outline-none"
                        />
                        <button
                            type="button"
                            onClick={applyCustom}
                            className="cursor-pointer rounded-lg bg-[#1d70d8] px-2.5 py-1 text-xs font-bold text-white hover:bg-[#0f5bb5]"
                        >
                            Apply
                        </button>
                    </div>
                )}

                {size !== DEFAULT_PAGE_SIZE && (
                    <button
                        type="button"
                        onClick={() => {
                            setCustomMode(false);
                            onPerPageChange(DEFAULT_PAGE_SIZE);
                        }}
                        className="cursor-pointer rounded-lg border border-slate-200 px-2 py-1 text-[11px] font-semibold text-slate-500 hover:bg-slate-50 hover:text-slate-800"
                    >
                        Reset (10)
                    </button>
                )}
            </div>

            <div className="flex items-center gap-1.5">
                <button
                    type="button"
                    disabled={curPage <= 1}
                    onClick={() => onPageChange(curPage - 1)}
                    className="cursor-pointer rounded-lg border border-slate-200 px-3 py-1.5 font-bold text-slate-700 hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-40"
                >
                    Previous
                </button>
                <span className="px-2 font-bold text-[#0f2544]">
                    Page {curPage} of {lastPage}
                </span>
                <button
                    type="button"
                    disabled={curPage >= lastPage}
                    onClick={() => onPageChange(curPage + 1)}
                    className="cursor-pointer rounded-lg border border-slate-200 px-3 py-1.5 font-bold text-slate-700 hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-40"
                >
                    Next
                </button>
            </div>
        </div>
    );
}
