import type { RoomStayQuote } from '../types/api';

export function RoomQuoteCard({ quote, onBook }: { quote: RoomStayQuote; onBook: (q: RoomStayQuote) => void }) {
    return (
        <div className="tf-surface rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
            <div className="flex flex-wrap items-start justify-between gap-4">
                <div className="max-w-xl">
                    <div className="flex flex-wrap items-center gap-2">
                        <h3 className="text-lg font-extrabold">{quote.name}</h3>
                        <span className="rounded-full bg-blue-100 px-2.5 py-0.5 text-xs font-bold text-[#1d70d8]">
                            ⚡ Instant B2B Confirmation
                        </span>
                        <span className={`rounded-full px-2.5 py-0.5 text-xs font-bold ${quote.is_available ? 'bg-emerald-100 text-emerald-800' : 'bg-rose-100 text-rose-700'}`}>
                            {quote.is_available ? `${quote.remaining_allotment} rooms left in TripFactory allotment` : quote.unavailable_reason || 'Unavailable'}
                        </span>
                    </div>
                    <p className="tf-muted mt-1 text-xs text-slate-500">Max {quote.max_occupancy} guests/room · {quote.description}</p>
                    <div className="mt-3 flex flex-wrap gap-1.5">
                        {quote.nights.map((n) => (
                            <span key={n.date} className={`rounded-lg px-2 py-1 font-mono text-[11px] ${n.is_closed || n.remaining_allotment === 0 ? 'bg-rose-50 text-rose-700 dark:bg-rose-950/40 dark:text-rose-300' : 'bg-slate-100 dark:bg-slate-800'}`}>
                                {n.date.slice(5)}: <strong>₹{Number(n.b2b_rate).toLocaleString('en-IN')}</strong> ({n.is_closed ? 'closed' : `${n.remaining_allotment} left`})
                            </span>
                        ))}
                    </div>
                    {!quote.is_available && (
                        <div className="mt-3 rounded-xl border border-rose-200 bg-rose-50 px-3.5 py-2 text-xs font-semibold text-rose-700 dark:border-rose-900/60 dark:bg-rose-950/40 dark:text-rose-300">
                            ⚠ <strong>Why you can&apos;t book:</strong> {quote.unavailable_reason || 'Selected dates or room count are unavailable.'}
                        </div>
                    )}
                </div>
                <div className="text-right">
                    <p className="text-[11px] font-semibold text-slate-500 uppercase">Total B2B Agent Rate</p>
                    <p className="text-2xl font-extrabold text-[#1d70d8]">
                        ₹{Number(quote.total_b2b_price).toLocaleString('en-IN', { minimumFractionDigits: 2 })}
                    </p>
                    <p className="tf-muted text-xs text-slate-500">Avg ₹{Number(quote.avg_nightly_b2b_rate).toLocaleString('en-IN')} / night</p>
                    <button
                        type="button"
                        disabled={!quote.is_available}
                        onClick={() => onBook(quote)}
                        className="mt-3 cursor-pointer rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] px-5 py-2.5 text-xs font-bold text-white shadow-sm disabled:cursor-not-allowed disabled:opacity-45"
                    >
                        {quote.is_available ? 'Book Room Instantly' : 'Not Available'}
                    </button>
                </div>
            </div>
        </div>
    );
}
