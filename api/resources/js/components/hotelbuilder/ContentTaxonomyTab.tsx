import type { MasterData, TaxonomyItem } from '../../types/models';
import { FieldError } from '../FieldError';
import type { AdminCurationData, HotelBuilderData } from './types';

interface Props {
    data: HotelBuilderData;
    errors: Partial<Record<keyof HotelBuilderData, string>>;
    setField: <K extends keyof HotelBuilderData>(key: K, value: HotelBuilderData[K]) => void;
    adminData: AdminCurationData;
    setAdminField: <K extends keyof AdminCurationData>(key: K, value: AdminCurationData[K]) => void;
    masterData: MasterData;
    canManage: boolean;
    isAdmin: boolean;
}

function toggleId(list: number[], id: number): number[] {
    return list.includes(id) ? list.filter((x) => x !== id) : [...list, id];
}

function TaxonomyBox({
    title,
    hint,
    items,
    selectedIds,
    editable,
    onToggle,
}: {
    title: string;
    hint?: string;
    items: TaxonomyItem[];
    selectedIds: number[];
    editable: boolean;
    onToggle: (id: number) => void;
}) {
    return (
        <div>
            <div className="mb-1.5 flex items-center justify-between">
                <p className="text-xs font-semibold text-slate-700">{title}</p>
                {hint && <span className="text-[11px] text-slate-400">{hint}</span>}
            </div>
            <div className="grid max-h-48 grid-cols-2 gap-x-4 gap-y-2 overflow-y-auto rounded-lg border border-slate-200 bg-slate-50/70 p-3">
                {items.length === 0 ? (
                    <p className="col-span-2 text-xs text-slate-400">No options available.</p>
                ) : (
                    items.map((item) => (
                        <label
                            key={item.id}
                            className={`flex items-start gap-2 text-xs text-slate-700 ${editable ? 'cursor-pointer' : 'opacity-70'}`}
                        >
                            <input
                                type="checkbox"
                                disabled={!editable}
                                checked={selectedIds.includes(item.id)}
                                onChange={() => onToggle(item.id)}
                                className="mt-0.5 h-3.5 w-3.5 rounded accent-[#2271b1]"
                            />
                            <span>{item.name}</span>
                        </label>
                    ))
                )}
            </div>
        </div>
    );
}

export function ContentTaxonomyTab({
    data,
    errors,
    setField,
    adminData,
    setAdminField,
    masterData,
    canManage,
    isAdmin,
}: Props) {
    return (
        <div className="space-y-6">
            <div>
                <label className="block text-xs font-semibold text-slate-700">Hotel Detail / Description</label>
                <div className="mt-1.5 overflow-hidden rounded-lg border border-slate-300 bg-white">
                    <div className="border-b border-slate-200 bg-slate-50 px-3 py-1.5 text-[11px] font-medium text-slate-500">
                        Paragraph · Property overview &amp; highlights
                    </div>
                    <textarea
                        rows={6}
                        disabled={!canManage}
                        placeholder="Write a detailed overview of the hotel, architecture, dining, and guest experience..."
                        value={data.description}
                        onChange={(e) => setField('description', e.target.value)}
                        className="w-full resize-y bg-white px-3.5 py-2.5 text-sm text-slate-900 focus:outline-none disabled:bg-slate-50"
                    />
                </div>
                <FieldError message={errors.description} />
            </div>

            <div className="grid gap-5 md:grid-cols-2">
                <TaxonomyBox
                    title="Hotel Type"
                    items={masterData.hotelTypes}
                    selectedIds={data.hotel_type_ids}
                    editable={canManage}
                    onToggle={(id) => setField('hotel_type_ids', toggleId(data.hotel_type_ids, id))}
                />

                <TaxonomyBox
                    title="Recommended For (Traveller Type)"
                    items={masterData.travellerTypes}
                    selectedIds={data.traveller_type_ids}
                    editable={canManage}
                    onToggle={(id) => setField('traveller_type_ids', toggleId(data.traveller_type_ids, id))}
                />

                <TaxonomyBox
                    title="Amenities"
                    items={masterData.amenities}
                    selectedIds={data.amenity_ids}
                    editable={canManage}
                    onToggle={(id) => setField('amenity_ids', toggleId(data.amenity_ids, id))}
                />

                <TaxonomyBox
                    title="Badges"
                    hint={isAdmin ? 'Admin editable' : 'Admin only'}
                    items={masterData.badges}
                    selectedIds={adminData.badge_ids}
                    editable={isAdmin}
                    onToggle={(id) => setAdminField('badge_ids', toggleId(adminData.badge_ids, id))}
                />
            </div>
        </div>
    );
}

