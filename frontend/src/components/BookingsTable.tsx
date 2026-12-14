import { Link } from 'react-router-dom';
import type { AgentBooking } from '../types/api';

export function BookingsTable({
    bookings,
    loading,
    onCancel,
}: {
    bookings: AgentBooking[];
    loading: boolean;
    onCancel: (b: AgentBooking) => void;
}) {
    return (
        <div className="tf-surface overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
            <div className="overflow-x-auto">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-slate-200 bg-slate-50 text-xs font-bold text-slate-600 uppercase dark:border-slate-700 dark:bg-slate-900/60 dark:text-slate-300">
                        <tr>
                            <th className="px-4 py-3">Reference</th>
                            <th className="px-4 py-3">Hotel &amp; Room</th>
                            <th className="px-4 py-3">Guest</th>
                            <th className="px-4 py-3">Stay</th>
                            <th className="px-4 py-3">B2B Total</th>
                            <th className="px-4 py-3">Status</th>
                            <th className="px-4 py-3 text-right">Actions</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-100 dark:divide-slate-800">
                        {bookings.map((b) => (
                            <tr key={b.id}>
                                <td className="px-4 py-3 font-mono text-xs font-bold text-[#1d70d8]">
                                    <Link to={`/bookings/${b.id}`} className="hover:underline">{b.booking_reference}</Link>
                                    {b.hotel_confirmation_number && (
                                        <span className="mt-1 block w-fit rounded bg-emerald-50 px-1.5 py-0.5 text-[10px] font-bold text-emerald-800">
                                            HCN: {b.hotel_confirmation_number}
                                        </span>
                                    )}
                                </td>
                                <td className="px-4 py-3">
                                    <p className="font-bold">{b.hotel_name}</p>
                                    <p className="tf-muted text-xs text-slate-500">{b.room_type_name} · {b.hotel_city}</p>
                                </td>
                                <td className="px-4 py-3">
                                    <p className="font-semibold">{b.guest_name}</p>
                                    <p className="tf-muted text-xs text-slate-500">{b.guest_phone}</p>
                                </td>
                                <td className="px-4 py-3 text-xs">
                                    <p className="font-semibold">{b.check_in} → {b.check_out}</p>
                                    <p className="tf-muted text-slate-500">{b.nights}N · {b.rooms_count} rm · {b.guests_count} gst</p>
                                </td>
                                <td className="px-4 py-3 font-extrabold text-[#1d70d8]">₹{Number(b.b2b_total).toLocaleString('en-IN')}</td>
                                <td className="px-4 py-3">
                                    <span className={`inline-flex rounded-full px-2.5 py-0.5 text-xs font-bold capitalize ${
                                        b.status === 'confirmed'
                                            ? 'bg-emerald-100 text-emerald-800'
                                            : b.status === 'pending_approval'
                                              ? 'bg-amber-100 text-amber-900'
                                              : b.status === 'rejected'
                                                ? 'bg-rose-100 text-rose-700'
                                                : 'bg-slate-200 text-slate-700'
                                    }`}>
                                        {b.status.replace('_', ' ')}
                                    </span>
                                </td>
                                <td className="px-4 py-3 text-right">
                                    <div className="inline-flex gap-2">
                                        <Link to={`/bookings/${b.id}`} className="rounded-lg border border-slate-300 px-2.5 py-1 text-xs font-bold hover:bg-slate-100 dark:border-slate-700">Voucher</Link>
                                        {(b.status === 'confirmed' || b.status === 'pending_approval') && (
                                            <button type="button" onClick={() => onCancel(b)} className="cursor-pointer rounded-lg border border-rose-200 px-2.5 py-1 text-xs font-bold text-rose-600 hover:bg-rose-50">
                                                Cancel
                                            </button>
                                        )}
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {!loading && bookings.length === 0 && (
                            <tr><td colSpan={7} className="px-4 py-10 text-center text-slate-500">No bookings found.</td></tr>
                        )}
                    </tbody>
                </table>
            </div>
        </div>
    );
}
