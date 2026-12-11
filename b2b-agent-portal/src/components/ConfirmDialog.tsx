import { createPortal } from 'react-dom';

interface ConfirmDialogProps {
    open: boolean;
    title: string;
    message: string;
    confirmLabel?: string;
    tone?: 'danger' | 'primary';
    busy?: boolean;
    onCancel: () => void;
    onConfirm: () => void;
}

export function ConfirmDialog({
    open,
    title,
    message,
    confirmLabel = 'Confirm',
    tone = 'danger',
    busy = false,
    onCancel,
    onConfirm,
}: ConfirmDialogProps) {
    if (!open || typeof document === 'undefined') return null;
    return createPortal(
        <div className="fixed inset-0 z-[100] flex items-center justify-center bg-slate-950/55 p-4 backdrop-blur-xs" onClick={onCancel}>
            <div className="tf-surface w-full max-w-md rounded-2xl border border-slate-200 bg-white p-6 shadow-2xl" onClick={(e) => e.stopPropagation()}>
                <h3 className="text-lg font-extrabold">{title}</h3>
                <p className="tf-muted mt-2 text-sm leading-relaxed text-slate-600">{message}</p>
                <div className="mt-6 flex justify-end gap-2.5">
                    <button
                        type="button"
                        disabled={busy}
                        onClick={onCancel}
                        className="cursor-pointer rounded-xl border border-slate-300 px-4 py-2 text-sm font-semibold hover:bg-slate-100 disabled:opacity-60"
                    >
                        Cancel
                    </button>
                    <button
                        type="button"
                        disabled={busy}
                        onClick={onConfirm}
                        className={`cursor-pointer rounded-xl px-4 py-2 text-sm font-bold text-white shadow-sm disabled:opacity-60 ${
                            tone === 'danger'
                                ? 'bg-rose-600 hover:bg-rose-700'
                                : 'bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] hover:opacity-95'
                        }`}
                    >
                        {busy ? 'Working...' : confirmLabel}
                    </button>
                </div>
            </div>
        </div>,
        document.body,
    );
}
