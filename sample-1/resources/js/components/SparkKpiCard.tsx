export function SparkKpiCard({
    title,
    value,
    badge,
    leftLabel,
    leftValue,
    rightLabel,
    rightValue,
    bars,
    accent = '#1d70d8',
}: {
    title: string;
    value: string | number;
    badge?: string;
    leftLabel: string;
    leftValue: string | number;
    rightLabel: string;
    rightValue: string | number;
    bars: number[];
    accent?: string;
}) {
    const max = Math.max(...bars, 1);
    return (
        <div className="rounded-2xl border border-slate-200/80 bg-white p-5 shadow-xs transition hover:border-blue-200 hover:shadow-md">
            <div className="flex items-center justify-between gap-2">
                <p className="text-sm font-bold text-[#0f2544]">{title}</p>
                {badge && (
                    <span className="rounded-full bg-blue-50 px-2.5 py-0.5 text-[11px] font-semibold text-[#1d70d8]">
                        {badge}
                    </span>
                )}
            </div>
            <p className="mt-2 text-3xl font-extrabold tracking-tight text-[#0f2544] tabular-nums">{value}</p>
            <div className="mt-4 flex items-end justify-between gap-4">
                <div className="flex gap-5">
                    <div>
                        <p className="text-[10px] font-semibold tracking-wider text-slate-400 uppercase">{leftLabel}</p>
                        <p className="mt-0.5 text-sm font-bold text-slate-800 tabular-nums">{leftValue}</p>
                    </div>
                    <div>
                        <p className="text-[10px] font-semibold tracking-wider text-slate-400 uppercase">{rightLabel}</p>
                        <p className="mt-0.5 text-sm font-bold text-slate-800 tabular-nums">{rightValue}</p>
                    </div>
                </div>
                <div className="flex h-11 items-end gap-1" aria-hidden="true">
                    {bars.map((b, i) => (
                        <span
                            key={i}
                            style={{
                                height: `${Math.max(18, Math.round((b / max) * 100))}%`,
                                backgroundColor: i === bars.length - 1 ? accent : '#dbeafe',
                            }}
                            className="w-2 rounded-t-sm"
                        />
                    ))}
                </div>
            </div>
        </div>
    );
}
