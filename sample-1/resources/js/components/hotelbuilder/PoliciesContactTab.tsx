import { FieldError } from '../FieldError';
import { FormInput } from '../FormInput';
import type { HotelBuilderData } from './types';

interface Props {
    data: HotelBuilderData;
    errors: Partial<Record<keyof HotelBuilderData, string>>;
    setField: <K extends keyof HotelBuilderData>(key: K, value: HotelBuilderData[K]) => void;
    canManage: boolean;
}

export function PoliciesContactTab({ data, errors, setField, canManage }: Props) {
    return (
        <div className="space-y-6">
            <div className="grid gap-4 sm:grid-cols-2">
                <FormInput label="Check-in Time" disabled={!canManage} placeholder="e.g. 14:00" value={data.check_in_time} onChange={(e) => setField('check_in_time', e.target.value)} error={errors.check_in_time} />
                <FormInput label="Check-out Time" disabled={!canManage} placeholder="e.g. 11:00" value={data.check_out_time} onChange={(e) => setField('check_out_time', e.target.value)} error={errors.check_out_time} />
                <FormInput label="Early Check-in Policy" disabled={!canManage} placeholder="e.g. Subject to availability, charges apply" value={data.early_check_in_policy} onChange={(e) => setField('early_check_in_policy', e.target.value)} error={errors.early_check_in_policy} />
                <FormInput label="Late Check-out Policy" disabled={!canManage} placeholder="e.g. Half day charge until 18:00" value={data.late_check_out_policy} onChange={(e) => setField('late_check_out_policy', e.target.value)} error={errors.late_check_out_policy} />
                <FormInput label="Min. Booking Days" type="number" min={1} max={365} disabled={!canManage} value={data.min_booking_days} onChange={(e) => setField('min_booking_days', e.target.value)} error={errors.min_booking_days} />
                <FormInput label="Booking Cut-off (Days before)" type="number" min={0} max={365} disabled={!canManage} value={data.booking_cutoff_days} onChange={(e) => setField('booking_cutoff_days', e.target.value)} error={errors.booking_cutoff_days} />
            </div>

            <div>
                <label className="block text-xs font-semibold text-slate-700">General Policies &amp; Rules</label>
                <div className="mt-1.5 overflow-hidden rounded-lg border border-slate-300 bg-white">
                    <div className="border-b border-slate-200 bg-slate-50 px-3 py-1.5 text-[11px] font-medium text-slate-500">
                        Paragraph · House rules, ID &amp; cancellation notes
                    </div>
                    <textarea
                        rows={5}
                        disabled={!canManage}
                        value={data.general_policies}
                        onChange={(e) => setField('general_policies', e.target.value)}
                        className="w-full resize-y bg-white px-3 py-2 text-sm focus:outline-none disabled:bg-slate-50"
                    />
                </div>
                <FieldError message={errors.general_policies} />
            </div>

            <div>
                <label className="block text-xs font-semibold text-slate-700">Child Policy</label>
                <textarea
                    rows={3}
                    disabled={!canManage}
                    placeholder="Age limits, complimentary stay, extra bed charges..."
                    value={data.child_policy}
                    onChange={(e) => setField('child_policy', e.target.value)}
                    className="mt-1.5 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm disabled:bg-slate-100"
                />
                <FieldError message={errors.child_policy} />
            </div>
        </div>
    );
}
