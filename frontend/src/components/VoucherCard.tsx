import { useBrand } from '../context/BrandContext';
import { resolveMediaUrl } from '../lib/api';
import type { AgentBooking } from '../types/api';

export function VoucherCard({
    booking,
    agencyName,
    guestCopy = false,
}: {
    booking: AgentBooking;
    agencyName: string;
    guestCopy?: boolean;
}) {
    const brand = useBrand();
    const logoSrc = resolveMediaUrl(brand.logo_url);
    return (
        <div className="tf-surface mx-auto max-w-3xl overflow-hidden rounded-3xl border border-slate-200 bg-white shadow-sm">
            <div className="flex flex-wrap items-center justify-between gap-4 bg-gradient-to-r from-[#0f2544] to-[#1d70d8] p-6 text-white">
                <div className="flex items-center gap-3.5">
                    {logoSrc && (
                        <img src={logoSrc} alt={brand.brand_name} className="h-12 w-12 rounded-xl bg-white object-contain p-1 shadow-sm" />
                    )}
                    <div>
                        <p className="text-xs font-bold tracking-widest text-blue-200 uppercase">
                            {guestCopy
                                ? `${brand.brand_name} Confirmed Hotel Voucher (Guest Copy)`
                                : `${brand.brand_name} B2B Hotel Voucher (Agent Copy)`}
                        </p>
                        <h1 className="mt-1 font-mono text-2xl font-extrabold">{booking.booking_reference}</h1>
                        <p className="mt-0.5 text-xs text-blue-100">Issued via {brand.brand_name} · {agencyName}</p>
                    </div>
                </div>
                <div className="text-right">
                    <span className={`inline-block rounded-full px-4 py-1.5 text-xs font-extrabold uppercase ${
                        booking.status === 'confirmed'
                            ? 'bg-emerald-400 text-slate-950'
                            : booking.status === 'pending_approval'
                              ? 'bg-amber-300 text-slate-950'
                              : 'bg-rose-400 text-slate-950'
                    }`}>
                        {booking.status.replace('_', ' ')}
                    </span>
                    <p className="mt-2 font-mono text-xs font-bold text-blue-100">
                        {booking.hotel_confirmation_number ? `Hotel HCN: ${booking.hotel_confirmation_number}` : 'Hotel HCN: Pending front-desk sync'}
                    </p>
                </div>
            </div>

            <div className="space-y-6 p-6">
                <div className="grid gap-6 sm:grid-cols-2">
                    <div>
                        <p className="text-[11px] font-bold text-slate-400 uppercase">Property</p>
                        <h2 className="mt-1 text-lg font-extrabold">{booking.hotel_name}</h2>
                        <p className="tf-muted text-sm text-slate-600">{booking.hotel_address}, {booking.hotel_city}, {booking.hotel_country}</p>
                        {booking.hotel_phone && <p className="mt-1 text-xs font-semibold">Phone: {booking.hotel_phone}</p>}
                    </div>
                    <div>
                        <p className="text-[11px] font-bold text-slate-400 uppercase">Lead Guest</p>
                        <h2 className="mt-1 text-lg font-extrabold">{booking.guest_name}</h2>
                        <p className="tf-muted text-sm text-slate-600">{booking.guest_email}</p>
                        <p className="text-xs font-semibold">{booking.guest_phone}</p>
                    </div>
                </div>

                <div className="grid gap-4 rounded-2xl bg-slate-50 p-4 text-sm sm:grid-cols-4 dark:bg-slate-900/60">
                    <div><p className="text-[11px] font-bold text-slate-400 uppercase">Check-In</p><p className="font-bold">{booking.check_in}</p></div>
                    <div><p className="text-[11px] font-bold text-slate-400 uppercase">Check-Out</p><p className="font-bold">{booking.check_out}</p></div>
                    <div><p className="text-[11px] font-bold text-slate-400 uppercase">Room</p><p className="font-bold">{booking.room_type_name}</p></div>
                    <div><p className="text-[11px] font-bold text-slate-400 uppercase">Units</p><p className="font-bold">{booking.rooms_count} Rm · {booking.guests_count} Gst</p></div>
                </div>

                {booking.special_requests && (
                    <div className="rounded-xl border border-amber-200 bg-amber-50/70 p-3 text-xs text-amber-900">
                        <strong>Special Requests:</strong> {booking.special_requests}
                    </div>
                )}

                {!guestCopy && booking.nightly_breakdown && booking.nightly_breakdown.length > 0 && (
                    <div className="overflow-hidden rounded-xl border border-slate-200 dark:border-slate-700">
                        <table className="w-full text-left text-xs">
                            <thead className="bg-slate-50 font-bold uppercase dark:bg-slate-900">
                                <tr><th className="px-3 py-2">Date</th><th className="px-3 py-2">Rooms</th><th className="px-3 py-2">B2B Rate</th><th className="px-3 py-2 text-right">Subtotal</th></tr>
                            </thead>
                            <tbody className="divide-y divide-slate-100 dark:divide-slate-800">
                                {booking.nightly_breakdown.map((n) => (
                                    <tr key={n.date}>
                                        <td className="px-3 py-2 font-mono">{n.date}</td>
                                        <td className="px-3 py-2">{n.rooms_count}</td>
                                        <td className="px-3 py-2">₹{Number(n.b2b_rate).toLocaleString('en-IN')}</td>
                                        <td className="px-3 py-2 text-right font-bold">₹{Number(n.line_total).toLocaleString('en-IN')}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                )}

                <div className="rounded-xl border border-blue-200 bg-blue-50/70 p-3.5 text-xs text-slate-700 dark:border-blue-800 dark:bg-blue-950/35 dark:text-slate-200">
                    <strong>Billing &amp; Check-In Instructions:</strong> Booked and prepaid via <strong>{brand.brand_name}</strong> pre-purchased allotment. Hotel front desk: please do <strong>not</strong> collect room tariff from the guest (incidentals payable directly by guest).
                </div>

                {!guestCopy && (
                    <div className="flex items-center justify-between border-t border-slate-200 pt-4 dark:border-slate-700">
                        <p className="text-xs text-slate-500">Total B2B Amount Payable to {brand.brand_name}</p>
                        <p className="text-2xl font-extrabold text-[#1d70d8]">₹{Number(booking.b2b_total).toLocaleString('en-IN')}</p>
                    </div>
                )}
            </div>
        </div>
    );
}
