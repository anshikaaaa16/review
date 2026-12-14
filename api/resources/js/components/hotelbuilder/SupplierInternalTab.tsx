import { FieldError } from '../FieldError';
import { FormInput } from '../FormInput';
import type { AdminCurationData, HotelBuilderData } from './types';

interface Props {
    hotelData: HotelBuilderData;
    hotelErrors: Partial<Record<keyof HotelBuilderData, string>>;
    setHotelField: <K extends keyof HotelBuilderData>(key: K, value: HotelBuilderData[K]) => void;
    data: AdminCurationData;
    errors: Partial<Record<keyof AdminCurationData, string>>;
    setField: <K extends keyof AdminCurationData>(key: K, value: AdminCurationData[K]) => void;
    canManage: boolean;
    isAdmin: boolean;
}

export function SupplierInternalTab({
    hotelData,
    hotelErrors,
    setHotelField,
    data,
    errors,
    setField,
    canManage,
    isAdmin,
}: Props) {
    return (
        <div className="space-y-6">
            <div>
                <h3 className="mb-3 text-sm font-semibold text-slate-800">Contact Info (Public)</h3>
                <div className="grid gap-4 sm:grid-cols-2">
                    <FormInput label="Hotel Phone *" required disabled={!canManage} placeholder="+91 98765 43210" value={hotelData.phone} onChange={(e) => setHotelField('phone', e.target.value)} error={hotelErrors.phone} />
                    <FormInput label="Hotel Email *" type="email" required disabled={!canManage} placeholder="reservations@hotel.com" value={hotelData.email} onChange={(e) => setHotelField('email', e.target.value)} error={hotelErrors.email} />
                    <FormInput label="Hotel Website" type="url" disabled={!canManage} placeholder="https://www.hotel.com" value={hotelData.website} onChange={(e) => setHotelField('website', e.target.value)} error={hotelErrors.website} />
                </div>
            </div>

            {isAdmin && (
                <>
                    <div className="border-t border-slate-200 pt-5">
                        <h3 className="mb-3 text-sm font-semibold text-slate-800">Supplier Information (Private)</h3>
                        <div className="grid gap-4 sm:grid-cols-2">
                            <FormInput label="Supplier/Vendor Name" value={data.supplier_name} onChange={(e) => setField('supplier_name', e.target.value)} error={errors.supplier_name} />
                            <FormInput label="Supplier Contact No." value={data.supplier_contact} onChange={(e) => setField('supplier_contact', e.target.value)} error={errors.supplier_contact} />
                            <FormInput label="Supplier Email" type="email" value={data.supplier_email} onChange={(e) => setField('supplier_email', e.target.value)} error={errors.supplier_email} />
                            <FormInput label="Emergency / Booking Contact" value={data.emergency_contact} onChange={(e) => setField('emergency_contact', e.target.value)} error={errors.emergency_contact} />
                            <FormInput label="Contract Start Date" type="date" value={data.contract_start_date} onChange={(e) => setField('contract_start_date', e.target.value)} error={errors.contract_start_date} />
                            <FormInput label="Contract End Date" type="date" value={data.contract_end_date} onChange={(e) => setField('contract_end_date', e.target.value)} error={errors.contract_end_date} />
                        </div>
                    </div>

                    <div className="border-t border-slate-200 pt-5">
                        <h3 className="mb-2 text-sm font-semibold text-slate-800">Internal Notes (Private)</h3>
                        <label className="block text-xs font-medium text-slate-700">Contract Notes / Terms</label>
                        <textarea rows={4} value={data.internal_notes} onChange={(e) => setField('internal_notes', e.target.value)} className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm" />
                        <FieldError message={errors.internal_notes} />
                    </div>
                </>
            )}
        </div>
    );
}
