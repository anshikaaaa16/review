export interface BookingConfirmationLog {
    id: number;
    booking_id: number;
    recipient_type: 'hotel' | 'agent';
    recipient_email: string;
    sent_by_platform: string;
    subject: string;
    payload_summary: string;
    created_at: string;
}

export function ConfirmationLogTable({ logs }: { logs: BookingConfirmationLog[] }) {
    return (
        <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
            <div className="border-b border-slate-200 bg-blue-50/50 px-5 py-3 text-xs text-slate-700">
                All booking confirmations are mediated and dispatched strictly by <strong>TripFactory</strong> — hotels receive net-only allotment notices (no agent identity or B2B markup), and agents receive prepaid B2B vouchers.
            </div>
            <div className="overflow-x-auto">
                <table className="w-full text-left text-xs">
                    <thead className="border-b border-slate-200 bg-slate-50 font-bold text-slate-600 uppercase">
                        <tr>
                            <th className="px-4 py-3">Sent At</th>
                            <th className="px-4 py-3">Recipient</th>
                            <th className="px-4 py-3">Sender</th>
                            <th className="px-4 py-3">Confirmation Details</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-100">
                        {logs.map((l) => (
                            <tr key={l.id} className="hover:bg-slate-50/70">
                                <td className="px-4 py-3 whitespace-nowrap font-mono text-[11px] text-slate-500">{new Date(l.created_at).toLocaleString()}</td>
                                <td className="px-4 py-3">
                                    <span className={`inline-flex rounded-full px-2 py-0.5 text-[10px] font-bold uppercase ${l.recipient_type === 'hotel' ? 'bg-indigo-100 text-indigo-800' : 'bg-emerald-100 text-emerald-800'}`}>
                                        {l.recipient_type}
                                    </span>
                                    <p className="mt-0.5 font-mono text-[11px] text-slate-600">{l.recipient_email}</p>
                                </td>
                                <td className="px-4 py-3 font-bold text-[#1d70d8]">{l.sent_by_platform}</td>
                                <td className="px-4 py-3">
                                    <p className="font-bold text-slate-900">{l.subject}</p>
                                    <p className="mt-0.5 text-slate-600">{l.payload_summary}</p>
                                </td>
                            </tr>
                        ))}
                        {logs.length === 0 && <tr><td colSpan={4} className="px-4 py-10 text-center text-slate-500">No platform confirmations dispatched yet.</td></tr>}
                    </tbody>
                </table>
            </div>
        </div>
    );
}
