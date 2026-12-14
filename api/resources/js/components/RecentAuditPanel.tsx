import { useState } from 'react';
import { Link } from '@inertiajs/react';
import type { AuditLog } from '../types/models';
import { AuditDiffModal } from './AuditDiffModal';

export function RecentAuditPanel({ logs }: { logs: AuditLog[] }) {
    const [inspectLog, setInspectLog] = useState<AuditLog | null>(null);

    return (
        <div className="mt-6 rounded-2xl border border-slate-200/80 bg-white p-5 shadow-xs sm:p-6">
            <div className="flex flex-wrap items-center justify-between gap-2">
                <div>
                    <h2 className="text-base font-bold text-[#0f2544]">Recent Hotel &amp; System Audit Trail</h2>
                    <p className="text-xs text-slate-500">
                        Live database audit log of price updates, room booking mode changes, hotel edits, approvals, and admin actions.
                    </p>
                </div>
                <Link href="/admin/audit-logs" className="text-xs font-bold text-[#1d70d8] hover:underline sm:text-sm">
                    View Full Audit Trail →
                </Link>
            </div>

            {logs.length === 0 ? (
                <p className="mt-4 rounded-xl bg-slate-50 px-4 py-6 text-center text-xs text-slate-500">
                    No audit activity recorded yet. Changes to hotel profiles, prices, allotment, or room modes will appear here immediately.
                </p>
            ) : (
                <div className="mt-4 overflow-x-auto">
                    <table className="w-full text-left text-xs">
                        <thead className="border-b border-slate-200 bg-slate-50 font-bold text-slate-500 uppercase">
                            <tr>
                                <th className="px-3 py-2.5">When</th>
                                <th className="px-3 py-2.5">Actor</th>
                                <th className="px-3 py-2.5">Hotel</th>
                                <th className="px-3 py-2.5">Action</th>
                                <th className="px-3 py-2.5">Change Summary</th>
                                <th className="px-3 py-2.5 text-right">Inspect</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-slate-100">
                            {logs.map((log) => (
                                <tr
                                    key={log.id}
                                    onClick={() => setInspectLog(log)}
                                    className="cursor-pointer hover:bg-slate-50/70"
                                >
                                    <td className="px-3 py-2.5 whitespace-nowrap font-mono text-[11px] text-slate-500">
                                        {new Date(log.created_at).toLocaleString()}
                                    </td>
                                    <td className="px-3 py-2.5">
                                        <p className="font-bold text-slate-800">{log.actor_name}</p>
                                        <p className="text-[11px] text-slate-500 uppercase">{log.actor_role}</p>
                                    </td>
                                    <td className="px-3 py-2.5 font-semibold text-slate-700">{log.hotel_name ?? 'Platform'}</td>
                                    <td className="px-3 py-2.5 whitespace-nowrap">
                                        <span className="rounded-md bg-blue-50 px-2 py-0.5 font-mono text-[11px] font-bold text-[#1d70d8]">
                                            {log.action}
                                        </span>
                                    </td>
                                    <td className="max-w-sm break-words px-3 py-2.5 text-slate-700">{log.summary}</td>
                                    <td className="px-3 py-2.5 text-right whitespace-nowrap">
                                        <button
                                            type="button"
                                            onClick={(e) => {
                                                e.stopPropagation();
                                                setInspectLog(log);
                                            }}
                                            className="cursor-pointer rounded-lg border border-slate-300 px-2.5 py-1 text-[11px] font-bold text-slate-700 hover:bg-slate-100"
                                        >
                                            Inspect
                                        </button>
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}

            <AuditDiffModal log={inspectLog} onClose={() => setInspectLog(null)} />
        </div>
    );
}

