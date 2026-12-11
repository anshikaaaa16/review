import { useMemo, useState } from 'react';
import type { SupplyRoomOption } from './PurchaseAllotmentForm';
import { SupplyRoomCard } from './SupplyRoomCard';

interface Props {
    options: SupplyRoomOption[];
    selectedRoomTypeId: number | null;
    onSelect: (opt: SupplyRoomOption) => void;
}

export function SupplyCatalogBrowser({ options, selectedRoomTypeId, onSelect }: Props) {
    const unpurchasedCount = options.filter((o) => !o.is_published).length;
    const liveCount = options.filter((o) => o.is_published).length;
    const [filter, setFilter] = useState<'unpurchased' | 'live' | 'all'>(() =>
        unpurchasedCount > 0 ? 'unpurchased' : 'all',
    );
    const [q, setQ] = useState('');

    const visible = useMemo(() => {
        const needle = q.trim().toLowerCase();
        return options.filter((o) => {
            if (filter === 'unpurchased' && o.is_published) return false;
            if (filter === 'live' && !o.is_published) return false;
            if (needle) {
                const hay = `${o.hotel_name} ${o.hotel_city} ${o.hotel_country ?? ''} ${o.hotel_address ?? ''} ${o.room_type_name}`.toLowerCase();
                if (!hay.includes(needle)) return false;
            }
            return true;
        });
    }, [options, filter, q]);

    return (
        <section className="mb-6 rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
            <div className="flex flex-wrap items-center justify-between gap-3">
                <div>
                    <h2 className="text-base font-extrabold text-[#0f2544]">Available Hotel &amp; Room Supply</h2>
                    <p className="mt-0.5 text-xs text-slate-500">
                        Compare hotel photos, locations, and net rates before buying. Already-live rooms do not need to be bought again unless extending dates or adding extra rooms.
                    </p>
                </div>
                <div className="flex flex-wrap items-center gap-2">
                    <div className="inline-flex rounded-xl border border-slate-200 bg-slate-50 p-1 text-xs">
                        <button type="button" onClick={() => setFilter('unpurchased')} className={`cursor-pointer rounded-lg px-3 py-1.5 font-bold ${filter === 'unpurchased' ? 'bg-[#1d70d8] text-white' : 'text-slate-600'}`}>
                            To Buy ({unpurchasedCount})
                        </button>
                        <button type="button" onClick={() => setFilter('live')} className={`cursor-pointer rounded-lg px-3 py-1.5 font-bold ${filter === 'live' ? 'bg-[#1d70d8] text-white' : 'text-slate-600'}`}>
                            Already Live ({liveCount})
                        </button>
                        <button type="button" onClick={() => setFilter('all')} className={`cursor-pointer rounded-lg px-3 py-1.5 font-bold ${filter === 'all' ? 'bg-[#1d70d8] text-white' : 'text-slate-600'}`}>
                            All ({options.length})
                        </button>
                    </div>
                    <input
                        type="text"
                        value={q}
                        onChange={(e) => setQ(e.target.value)}
                        placeholder="Search hotel, city, room..."
                        className="rounded-xl border border-slate-300 px-3 py-1.5 text-xs focus:border-[#1d70d8] focus:outline-none"
                    />
                </div>
            </div>

            {visible.length === 0 ? (
                <p className="mt-4 rounded-xl bg-slate-50 px-4 py-8 text-center text-xs text-slate-500">
                    {filter === 'unpurchased'
                        ? 'All available room categories in your territory are already purchased and live on the Agent Portal! Switch to "Already Live" to top-up or extend dates.'
                        : 'No matching hotel rooms found.'}
                </p>
            ) : (
                <div className="mt-4 grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
                    {visible.map((opt) => (
                        <SupplyRoomCard
                            key={opt.room_type_id}
                            opt={opt}
                            isSelected={selectedRoomTypeId === opt.room_type_id}
                            onSelect={onSelect}
                        />
                    ))}
                </div>
            )}
        </section>
    );
}
