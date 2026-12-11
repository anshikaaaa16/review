import { createPortal } from 'react-dom';

interface ConfirmDialogProps {
    open: boolean;
    title: string;
    message: string;
    confirmLabel?: string;
    cancelLabel?: string;
    tone?: 'danger' | 'primary';
    processing?: boolean;
    onConfirm: () => void;
    onCancel: () => void;
}

export function ConfirmDialog({
    open,
    title,
    message,
    confirmLabel = 'Confirm',
    cancelLabel = 'Cancel',
    tone = 'danger',
    processing = false,
    onConfirm,
    onCancel,
}: ConfirmDialogProps) {
    if (!open || typeof document === 'undefined') {
        return null;
    }

    const isDanger = tone === 'danger';

    return createPortal(
        <div
            className="fixed inset-0 z-[100] flex items-center justify-center bg-slate-950/50 p-4 backdrop-blur-xs"
            role="dialog"
            aria-modal="true"
            onClick={onCancel}
        >
            <div
                className="w-full max-w-md overflow-hidden rounded-2xl border border-white/80 bg-white shadow-2xl"
                onClick={(e) => e.stopPropagation()}
            >
                <div
                    className={`h-1.5 ${
                        isDanger
                            ? 'bg-gradient-to-r from-rose-600 to-rose-400'
                            : 'bg-gradient-to-r from-[#0f2544] via-[#1d70d8] to-[#6cb4ff]'
                    }`}
                />
                <div className="p-6">
                    <div className="flex items-start gap-3.5">
                        <span
                            className={`flex h-10 w-10 shrink-0 items-center justify-center rounded-xl ${
                                isDanger ? 'bg-rose-100 text-rose-600' : 'bg-blue-100 text-[#1d70d8]'
                            }`}
                        >
                            <svg viewBox="0 0 24 24" className="h-5 w-5" fill="none" stroke="currentColor" strokeWidth="2">
                                {isDanger ? (
                                    <path
                                        strokeLinecap="round"
                                        strokeLinejoin="round"
                                        d="M12 9v4m0 4h.01M10.3 3.86L1.82 18a2 2 0 001.71 3h16.94a2 2 0 001.71-3L13.71 3.86a2 2 0 00-3.42 0z"
                                    />
                                ) : (
                                    <path
                                        strokeLinecap="round"
                                        strokeLinejoin="round"
                                        d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a2 2 0 01-2 2H6a2 2 0 01-2-2V7a2 2 0 012-2h5a2 2 0 012 2v1"
                                    />
                                )}
                            </svg>
                        </span>
                        <div>
                            <h3 className="text-base font-bold text-slate-900">{title}</h3>
                            <p className="mt-1 text-sm leading-relaxed text-slate-600">{message}</p>
                        </div>
                    </div>

                    <div className="mt-6 flex justify-end gap-2.5">
                        <button
                            type="button"
                            disabled={processing}
                            onClick={onCancel}
                            className="cursor-pointer rounded-xl border border-slate-300 bg-white px-4 py-2 text-sm font-medium text-slate-700 transition hover:bg-slate-50 disabled:opacity-50"
                        >
                            {cancelLabel}
                        </button>
                        <button
                            type="button"
                            disabled={processing}
                            onClick={onConfirm}
                            className={`cursor-pointer rounded-xl px-4 py-2 text-sm font-semibold text-white shadow-md transition hover:brightness-110 disabled:opacity-50 ${
                                isDanger
                                    ? 'bg-gradient-to-r from-rose-600 to-rose-500 shadow-rose-500/25'
                                    : 'bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] shadow-blue-600/25'
                            }`}
                        >
                            {processing ? 'Please wait...' : confirmLabel}
                        </button>
                    </div>
                </div>
            </div>
        </div>,
        document.body,
    );
}
