import { useEffect } from 'react';
import { createPortal } from 'react-dom';
import type { AuditLog } from '../types/models';

function prettyJSON(raw: string | null): string {
    if (!raw) return '—';
    try {
        return JSON.stringify(JSON.parse(raw), null, 2);
    } catch {
        return raw;
    }
}

export function AuditDiffModal({ log, onClose }: { log: AuditLog | null; onClose: () => void }) {
    useEffect(() => {
        if (!log) return;
        const onKey = (e: KeyboardEvent) => {
            if (e.key === 'Escape') onClose();
        };
        window.addEventListener('keydown', onKey);
        return () => window.removeEventListener('keydown', onKey);
    }, [log, onClose]);

    if (!log || typeof document === 'undefined') return null;

    const hasDiff = Boolean(log.old_values || log.new_values);

    return createPortal(
        <div
            className="fixed inset-0 z-[100] flex items-center justify-center bg-slate-950/60 p-4 backdrop-blur-xs"
            role="dialog"
            aria-modal="true"
            onClick={onClose}
        >
            <div
                className="max-h-[90vh] w-full max-w-3xl overflow-y-auto rounded-2xl border border-slate-200 bg-white p-6 text-slate-900 shadow-2xl dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
                onClick={(e) => e.stopPropagation()}
            >
                <div className="flex items-start justify-between gap-3 border-b border-slate-200 pb-3 dark:border-slate-700">
                    <div className="min-w-0">
                        <div className="flex flex-wrap items-center gap-2">
                            <span className="rounded-md bg-blue-50 px-2 py-0.5 font-mono text-xs font-bold text-[#1d70d8] dark:bg-slate-800 dark:text-[#6cb4ff]">
                                {log.action}
                            </span>
                            <span className="rounded-md bg-slate-100 px-2 py-0.5 text-[11px] font-semibold text-slate-600 uppercase dark:bg-slate-800 dark:text-slate-300">
                                {log.entity_type}
                            </span>
                            {log.hotel_name && (
                                <span className="text-xs font-semibold text-slate-600 dark:text-slate-300">
                                    · {log.hotel_name}
                                </span>
                            )}
                        </div>
                        <h3 className="mt-2 break-words text-base font-extrabold text-[#0f2544] dark:text-white">
                            {log.summary}
                        </h3>
                        <p className="mt-1 text-xs text-slate-500 dark:text-slate-400">
                            By {log.actor_name} ({log.actor_email} · {log.actor_role}) · {new Date(log.created_at).toLocaleString()}
                        </p>
                    </div>
                    <button
                        type="button"
                        onClick={onClose}
                        aria-label="Close modal"
                        className="cursor-pointer rounded-lg px-2 py-1 text-slate-400 hover:bg-slate-100 hover:text-slate-700 dark:hover:bg-slate-800"
                    >
                        ✕
                    </button>
                </div>

                {hasDiff ? (
                    <div className="mt-4 grid gap-4 md:grid-cols-2">
                        <div>
                            <p className="mb-1.5 text-xs font-bold text-rose-600 uppercase dark:text-rose-400">Before (Old Values)</p>
                            <pre className="max-h-72 overflow-auto rounded-xl bg-slate-950 p-3 text-[11px] text-slate-100">
                                {prettyJSON(log.old_values)}
                            </pre>
                        </div>
                        <div>
                            <p className="mb-1.5 text-xs font-bold text-emerald-700 uppercase dark:text-emerald-400">After (New Values)</p>
                            <pre className="max-h-72 overflow-auto rounded-xl bg-slate-950 p-3 text-[11px] text-slate-100">
                                {prettyJSON(log.new_values)}
                            </pre>
                        </div>
                    </div>
                ) : (
                    <div className="mt-4 rounded-xl border border-slate-200 bg-slate-50 p-4 text-xs text-slate-600 dark:border-slate-700 dark:bg-slate-800/70 dark:text-slate-300">
                        This audit event records the action summary above without a separate before/after JSON field diff.
                    </div>
                )}

                <div className="mt-5 flex justify-end border-t border-slate-200 pt-3 dark:border-slate-700">
                    <button
                        type="button"
                        onClick={onClose}
                        className="cursor-pointer rounded-xl bg-[#1d70d8] px-4 py-2 text-xs font-bold text-white hover:brightness-110"
                    >
                        Close
                    </button>
                </div>
            </div>
        </div>,
        document.body,
    );
}

