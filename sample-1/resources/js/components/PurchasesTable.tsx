export interface PurchaseRow {
    id: number;
    purchase_reference: string;
    purchased_by_name: string;
    hotel_id: number;
    hotel_name: string;
    hotel_city: string;
    room_type_name: string;
    start_date: string;
    end_date: string;
    rooms_per_night: number;
    net_rate: string;
    b2b_selling_price: string;
    total_net_cost: string;
    status: string;
    notes: string | null;
}

export function PurchasesTable({ purchases, onRelease }: { purchases: PurchaseRow[]; onRelease: (p: PurchaseRow) => void }) {
    return (
        <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
            <div className="overflow-x-auto">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-slate-200 bg-slate-50 text-xs font-bold text-slate-600 uppercase">
                        <tr>
                            <th className="px-4 py-3">PO Ref</th>
                            <th className="px-4 py-3">Hotel &amp; Room</th>
                            <th className="px-4 py-3">Dates</th>
                            <th className="px-4 py-3">Rms/Night</th>
                            <th className="px-4 py-3">Net vs B2B</th>
                            <th className="px-4 py-3">Total Cost</th>
                            <th className="px-4 py-3">Status</th>
                            <th className="px-4 py-3 text-right">Action</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-100">
                        {purchases.map((p) => (
                            <tr key={p.id} className="hover:bg-slate-50/70">
                                <td className="px-4 py-3 font-mono text-xs font-bold text-[#1d70d8]">{p.purchase_reference}</td>
                                <td className="px-4 py-3">
                                    <p className="font-bold text-slate-900">{p.hotel_name}</p>
                                    <p className="text-xs text-slate-500">{p.room_type_name} · {p.hotel_city}</p>
                                </td>
                                <td className="px-4 py-3 font-mono text-xs">{p.start_date} → {p.end_date}</td>
                                <td className="px-4 py-3 font-bold">{p.rooms_per_night}</td>
                                <td className="px-4 py-3 text-xs">
                                    <p className="text-slate-500">Net: ₹{Number(p.net_rate).toLocaleString('en-IN')}</p>
                                    <p className="font-bold text-[#1d70d8]">B2B: ₹{Number(p.b2b_selling_price).toLocaleString('en-IN')}</p>
                                </td>
                                <td className="px-4 py-3 font-bold">₹{Number(p.total_net_cost).toLocaleString('en-IN')}</td>
                                <td className="px-4 py-3">
                                    <span className={`inline-flex rounded-full px-2.5 py-0.5 text-xs font-bold capitalize ${
                                        p.status === 'active'
                                            ? 'bg-emerald-100 text-emerald-800'
                                            : p.status === 'pending_approval'
                                              ? 'bg-amber-100 text-amber-900'
                                              : p.status === 'rejected'
                                                ? 'bg-rose-100 text-rose-700'
                                                : 'bg-slate-200 text-slate-700'
                                    }`}>
                                        {p.status.replace('_', ' ')}
                                    </span>
                                </td>
                                <td className="px-4 py-3 text-right">
                                    {(p.status === 'active' || p.status === 'pending_approval') && (
                                        <button type="button" onClick={() => onRelease(p)} className="cursor-pointer rounded-lg border border-rose-200 px-2.5 py-1 text-xs font-bold text-rose-600 hover:bg-rose-50">
                                            {p.status === 'pending_approval' ? 'Withdraw' : 'Release'}
                                        </button>
                                    )}
                                </td>
                            </tr>
                        ))}
                        {purchases.length === 0 && <tr><td colSpan={8} className="px-4 py-10 text-center text-slate-500">No hotel allotment purchased yet.</td></tr>}
                    </tbody>
                </table>
            </div>
        </div>
    );
}
