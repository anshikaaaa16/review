export function BrandMark({ size = 'md' }: { size?: 'sm' | 'md' | 'lg' }) {
    const dim = size === 'lg' ? 'h-11 w-11 rounded-2xl' : size === 'sm' ? 'h-8 w-8 rounded-xl' : 'h-9 w-9 rounded-xl';
    return (
        <span
            className={`flex shrink-0 items-center justify-center bg-gradient-to-br from-amber-400 via-rose-500 to-indigo-600 text-white shadow-lg shadow-rose-500/30 ${dim}`}
        >
            <svg viewBox="0 0 24 24" className="h-5 w-5" fill="none" stroke="currentColor" strokeWidth="2.2">
                <path strokeLinecap="round" strokeLinejoin="round" d="M3 12l18-8-6.5 17-3.5-6.5L3 12z" />
            </svg>
        </span>
    );
}
