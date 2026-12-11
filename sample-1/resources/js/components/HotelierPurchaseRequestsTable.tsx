export interface HotelierPurchaseRow {
    id: number;
    purchase_reference: string;
    requested_by_name: string;
    hotel_name: string;
    room_type_name: string;
    start_date: string;
    end_date: string;
    rooms_per_night: number;
    net_rate: string;
    total_net_cost: string;
    status: string;
    notes: string | null;
    rejection_reason: string | null;
}

export function HotelierPurchaseRequestsTable({
    requests,
    onApprove,
    onReject,
}: {
    requests: HotelierPurchaseRow[];
    onApprove: (p: HotelierPurchaseRow) => void;
    onReject: (p: HotelierPurchaseRow) => void;
}) {
    if (requests.length === 0) return null;
    return (
        <div className="mb-8 overflow-hidden rounded-2xl border border-blue-200 bg-white shadow-xs">
            <div className="border-b border-blue-100 bg-blue-50/60 px-5 py-3.5">
                <h2 className="text-sm font-extrabold text-[#0f2544]">TripFactory Allotment Purchase Requests</h2>
                <p className="text-xs text-slate-600">
                    When TripFactory requests to buy rooms on an Approval-Required category, approve here to allocate the block and publish to Travel Agents.
                </p>
            </div>
            <div className="overflow-x-auto">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-slate-200 bg-slate-50 text-xs font-bold text-slate-600 uppercase">
                        <tr>
                            <th className="px-4 py-3">PO Ref</th>
                            <th className="px-4 py-3">Property &amp; Room</th>
                            <th className="px-4 py-3">Date Block</th>
                            <th className="px-4 py-3">Rooms / Night</th>
                            <th className="px-4 py-3">Contracted Net</th>
                            <th className="px-4 py-3">Status</th>
                            <th className="px-4 py-3 text-right">Action</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-100">
                        {requests.map((p) => (
                            <tr key={p.id} className="hover:bg-slate-50/70">
                                <td className="px-4 py-3 font-mono text-xs font-bold text-[#1d70d8]">{p.purchase_reference}</td>
                                <td className="px-4 py-3">
                                    <p className="font-bold text-slate-900">{p.hotel_name}</p>
                                    <p className="text-xs text-slate-500">{p.room_type_name} · Requested by {p.requested_by_name}</p>
                                </td>
                                <td className="px-4 py-3 font-mono text-xs">{p.start_date} → {p.end_date}</td>
                                <td className="px-4 py-3 font-bold text-slate-800">{p.rooms_per_night}</td>
                                <td className="px-4 py-3 text-xs">
                                    <p className="text-slate-500">₹{Number(p.net_rate).toLocaleString('en-IN')}/night</p>
                                    <p className="font-bold text-emerald-700">Total ₹{Number(p.total_net_cost).toLocaleString('en-IN')}</p>
                                </td>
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
                                    {p.status === 'pending_approval' && (
                                        <div className="inline-flex gap-2">
                                            <button type="button" onClick={() => onApprove(p)} className="cursor-pointer rounded-lg bg-emerald-600 px-3 py-1.5 text-xs font-bold text-white hover:bg-emerald-700">
                                                Approve Block
                                            </button>
                                            <button type="button" onClick={() => onReject(p)} className="cursor-pointer rounded-lg border border-rose-200 px-2.5 py-1.5 text-xs font-bold text-rose-600 hover:bg-rose-50">
                                                Reject
                                            </button>
                                        </div>
                                    )}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </div>
    );
}
