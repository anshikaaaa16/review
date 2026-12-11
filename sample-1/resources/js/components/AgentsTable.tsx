import { useState } from 'react';

export interface AgentRow {
    id: number;
    name: string;
    email: string;
    agency_name: string;
    contact_phone: string | null;
    city: string | null;
    country: string | null;
    markup_override_percent: string | null;
    is_active: boolean;
    bookings_count: number;
    confirmed_spend: string;
}

export function AgentsTable({
    agents,
    onToggleActive,
    onSaveMarkup,
    onDelete,
}: {
    agents: AgentRow[];
    onToggleActive: (a: AgentRow) => void;
    onSaveMarkup: (a: AgentRow, markup: string | null) => void;
    onDelete: (a: AgentRow) => void;
}) {
    const [drafts, setDrafts] = useState<Record<number, string>>(() =>
        Object.fromEntries(agents.map((a) => [a.id, a.markup_override_percent ?? ''])),
    );
    return (
        <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
            <div className="overflow-x-auto">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-slate-200 bg-slate-50 text-xs font-bold text-slate-600 uppercase">
                        <tr>
                            <th className="px-4 py-3">Agency / Contact</th>
                            <th className="px-4 py-3">Location</th>
                            <th className="px-4 py-3">Agent Markup (+%)</th>
                            <th className="px-4 py-3">Bookings</th>
                            <th className="px-4 py-3">Volume</th>
                            <th className="px-4 py-3">Status</th>
                            <th className="px-4 py-3 text-right">Actions</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-100">
                        {agents.map((a) => (
                            <tr key={a.id} className="hover:bg-slate-50/70">
                                <td className="px-4 py-3">
                                    <p className="font-bold text-slate-900">{a.agency_name}</p>
                                    <p className="text-xs text-slate-500">{a.name} · {a.email}</p>
                                </td>
                                <td className="px-4 py-3 text-slate-600">{[a.city, a.country].filter(Boolean).join(', ') || '—'}</td>
                                <td className="px-4 py-3">
                                    <div className="flex items-center gap-1.5">
                                        <input
                                            type="number"
                                            step="0.5"
                                            min="0"
                                            max="200"
                                            placeholder="0"
                                            value={drafts[a.id] ?? (a.markup_override_percent ?? '')}
                                            onChange={(e) => setDrafts((prev) => ({ ...prev, [a.id]: e.target.value }))}
                                            className="w-20 rounded-lg border border-slate-300 px-2 py-1 font-mono text-xs font-semibold"
                                        />
                                        <span className="text-xs text-slate-400">%</span>
                                        <button
                                            type="button"
                                            onClick={() => {
                                                const v = (drafts[a.id] ?? (a.markup_override_percent ?? '')).trim();
                                                onSaveMarkup(a, v === '' ? null : v);
                                            }}
                                            className="cursor-pointer rounded-lg bg-[#1d70d8] px-2.5 py-1 text-[11px] font-bold text-white hover:brightness-110"
                                        >
                                            Save
                                        </button>
                                    </div>
                                </td>
                                <td className="px-4 py-3 font-semibold">{a.bookings_count}</td>
                                <td className="px-4 py-3 font-bold text-emerald-700">₹{Number(a.confirmed_spend).toLocaleString('en-IN')}</td>
                                <td className="px-4 py-3">
                                    <span className={`inline-flex rounded-full px-2.5 py-0.5 text-xs font-bold ${a.is_active ? 'bg-emerald-100 text-emerald-800' : 'bg-rose-100 text-rose-700'}`}>
                                        {a.is_active ? 'Active' : 'Suspended'}
                                    </span>
                                </td>
                                <td className="px-4 py-3 text-right">
                                    <div className="inline-flex gap-2">
                                        <button type="button" onClick={() => onToggleActive(a)} className="cursor-pointer rounded-lg border border-slate-200 px-2.5 py-1 text-xs font-semibold text-slate-700 hover:bg-slate-100">
                                            {a.is_active ? 'Suspend' : 'Activate'}
                                        </button>
                                        {a.bookings_count === 0 && (
                                            <button type="button" onClick={() => onDelete(a)} className="cursor-pointer rounded-lg border border-rose-200 px-2.5 py-1 text-xs font-semibold text-rose-600 hover:bg-rose-50">
                                                Delete
                                            </button>
                                        )}
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {agents.length === 0 && <tr><td colSpan={7} className="px-4 py-10 text-center text-slate-500">No travel agents onboarded yet.</td></tr>}
                    </tbody>
                </table>
            </div>
        </div>
    );
}
