import { useState } from 'react';
import { Head, router } from '@inertiajs/react';

import { ConfirmDialog } from '@/components/ConfirmDialog';
import { PurchaseAllotmentForm, type SupplyRoomOption } from '@/components/PurchaseAllotmentForm';
import { PurchasesTable, type PurchaseRow } from '@/components/PurchasesTable';
import { SupplyCatalogBrowser } from '@/components/SupplyCatalogBrowser';
import { AppLayout } from '@/layouts/AppLayout';

export default function AdminPurchasesIndex({
    purchases,
    supplyOptions,
}: {
    purchases: PurchaseRow[];
    supplyOptions: SupplyRoomOption[];
}) {
    const [cancelTarget, setCancelTarget] = useState<PurchaseRow | null>(null);
    const [selectedOption, setSelectedOption] = useState<SupplyRoomOption | null>(() => supplyOptions[0] ?? null);
    const active = purchases.filter((p) => p.status === 'active');
    const totalSpend = active.reduce((s, p) => s + Number(p.total_net_cost), 0);

    function handleSelectSupply(opt: SupplyRoomOption) {
        setSelectedOption(opt);
        document.getElementById('purchase-allotment-form')?.scrollIntoView({ behavior: 'smooth', block: 'start' });
    }

    return (
        <>
            <Head title="Buy Hotel Inventory — TripFactory" />
            <AppLayout
                title="Buy Hotel Inventory (Allotment Purchases)"
                subtitle="Hotels and rooms only become visible in the B2B Travel Agent Portal after TripFactory purchases allotment here."
            >
                <div className="mb-6 grid gap-4 sm:grid-cols-3">
                    <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs">
                        <p className="text-xs font-semibold text-slate-500 uppercase">Active Contracts</p>
                        <p className="mt-1 text-2xl font-extrabold text-slate-900">{active.length}</p>
                    </div>
                    <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs">
                        <p className="text-xs font-semibold text-slate-500 uppercase">Rooms / Night Owned</p>
                        <p className="mt-1 text-2xl font-extrabold text-[#1d70d8]">{active.reduce((s, p) => s + p.rooms_per_night, 0)}</p>
                    </div>
                    <div className="rounded-2xl border border-emerald-200 bg-emerald-50/70 p-4 shadow-xs">
                        <p className="text-xs font-semibold text-emerald-700 uppercase">Total Pre-Purchased Value</p>
                        <p className="mt-1 text-2xl font-extrabold text-emerald-700">₹{totalSpend.toLocaleString('en-IN')}</p>
                    </div>
                </div>

                {supplyOptions.length > 0 && (
                    <>
                        <SupplyCatalogBrowser
                            options={supplyOptions}
                            selectedRoomTypeId={selectedOption?.room_type_id ?? null}
                            onSelect={handleSelectSupply}
                        />
                        <PurchaseAllotmentForm options={supplyOptions} selected={selectedOption} />
                    </>
                )}
                <PurchasesTable purchases={purchases} onRelease={setCancelTarget} />

                <ConfirmDialog
                    open={cancelTarget !== null}
                    title="Release Purchased Allotment?"
                    message={`Cancel ${cancelTarget?.purchase_reference ?? ''} for ${cancelTarget?.hotel_name ?? ''}? Unbooked rooms will be removed from the B2B Travel Agent Portal.`}
                    confirmLabel="Release Allotment"
                    onCancel={() => setCancelTarget(null)}
                    onConfirm={() => {
                        if (cancelTarget) router.post(`/admin/purchases/${cancelTarget.id}/cancel`, {}, { onFinish: () => setCancelTarget(null) });
                    }}
                />
            </AppLayout>
        </>
    );
}
