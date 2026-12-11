export interface AdminBookingRow {
    id: number;
    booking_reference: string;
    agent_name: string;
    agency_name: string;
    hotel_name: string;
    hotel_city: string;
    room_type_name: string;
    check_in: string;
    check_out: string;
    nights: number;
    rooms_count: number;
    guests_count: number;
    guest_name: string;
    currency: string;
    net_total: string;
    b2b_total: string;
    margin_total: string;
    status: string;
    hotel_confirmation_number?: string | null;
}

export function AdminBookingsTable({
    bookings,
    onCancel,
    onApprove,
}: {
    bookings: AdminBookingRow[];
    onCancel: (b: AdminBookingRow) => void;
    onApprove?: (b: AdminBookingRow) => void;
}) {
    return (
        <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
            <div className="overflow-x-auto">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-slate-200 bg-slate-50 text-xs font-bold text-slate-600 uppercase">
                        <tr>
                            <th className="px-4 py-3">Reference</th>
                            <th className="px-4 py-3">Agency &amp; Guest</th>
                            <th className="px-4 py-3">Hotel &amp; Room</th>
                            <th className="px-4 py-3">Stay</th>
                            <th className="px-4 py-3">Net / B2B / Margin</th>
                            <th className="px-4 py-3">Status</th>
                            <th className="px-4 py-3 text-right">Action</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-100">
                        {bookings.map((b) => (
                            <tr key={b.id} className="hover:bg-slate-50/70">
                                <td className="px-4 py-3 font-mono text-xs font-bold text-[#1d70d8]">
                                    <p>{b.booking_reference}</p>
                                    {b.hotel_confirmation_number && (
                                        <span className="mt-0.5 inline-block rounded bg-emerald-50 px-1.5 py-0.5 text-[10px] font-bold text-emerald-800">
                                            HCN: {b.hotel_confirmation_number}
                                        </span>
                                    )}
                                </td>
                                <td className="px-4 py-3">
                                    <p className="font-bold text-slate-900">{b.agency_name}</p>
                                    <p className="text-xs text-slate-500">Guest: {b.guest_name}</p>
                                </td>
                                <td className="px-4 py-3">
                                    <p className="font-semibold text-slate-800">{b.hotel_name}</p>
                                    <p className="text-xs text-slate-500">{b.room_type_name} · {b.hotel_city}</p>
                                </td>
                                <td className="px-4 py-3 text-xs text-slate-700">
                                    <p className="font-semibold">{b.check_in} → {b.check_out}</p>
                                    <p className="text-slate-500">{b.nights}N · {b.rooms_count} rm · {b.guests_count} guests</p>
                                </td>
                                <td className="px-4 py-3 text-xs">
                                    <p className="text-slate-500">Net: ₹{Number(b.net_total).toLocaleString('en-IN')}</p>
                                    <p className="font-bold text-slate-900">B2B: ₹{Number(b.b2b_total).toLocaleString('en-IN')}</p>
                                    <p className="font-semibold text-emerald-700">+₹{Number(b.margin_total).toLocaleString('en-IN')}</p>
                                </td>
                                <td className="px-4 py-3">
                                    <span className={`inline-flex rounded-full px-2.5 py-0.5 text-xs font-bold capitalize ${
                                        b.status === 'confirmed'
                                            ? 'bg-emerald-100 text-emerald-800'
                                            : b.status === 'pending_approval'
                                              ? 'bg-amber-100 text-amber-900'
                                              : 'bg-slate-200 text-slate-700'
                                    }`}>
                                        {b.status.replace('_', ' ')}
                                    </span>
                                </td>
                                <td className="px-4 py-3 text-right">
                                    <div className="inline-flex gap-2">
                                        {b.status === 'pending_approval' && onApprove && (
                                            <button type="button" onClick={() => onApprove(b)} className="cursor-pointer rounded-lg bg-emerald-600 px-2.5 py-1 text-xs font-bold text-white hover:bg-emerald-700">
                                                Approve
                                            </button>
                                        )}
                                        {(b.status === 'confirmed' || b.status === 'pending_approval') && (
                                            <button type="button" onClick={() => onCancel(b)} className="cursor-pointer rounded-lg border border-rose-200 px-2.5 py-1 text-xs font-semibold text-rose-600 hover:bg-rose-50">
                                                Cancel
                                            </button>
                                        )}
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {bookings.length === 0 && <tr><td colSpan={7} className="px-4 py-10 text-center text-slate-500">No B2B agent bookings yet.</td></tr>}
                    </tbody>
                </table>
            </div>
        </div>
    );
}
