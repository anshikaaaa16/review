import { FieldError } from '../FieldError';
import { FormInput } from '../FormInput';
import type { HotelBuilderData, NearbyDraft } from './types';

interface Props {
    data: HotelBuilderData;
    errors: Partial<Record<keyof HotelBuilderData, string>>;
    setField: <K extends keyof HotelBuilderData>(key: K, value: HotelBuilderData[K]) => void;
    canManage: boolean;
}

export function LocationDistancesTab({ data, errors, setField, canManage }: Props) {
    function addNearby() {
        setField('nearby_places', [...data.nearby_places, { name: '', distance_text: '' }]);
    }

    function updateNearby(idx: number, patch: Partial<NearbyDraft>) {
        setField(
            'nearby_places',
            data.nearby_places.map((p, i) => (i === idx ? { ...p, ...patch } : p)),
        );
    }

    function removeNearby(idx: number) {
        setField(
            'nearby_places',
            data.nearby_places.filter((_, i) => i !== idx),
        );
    }

    return (
        <div className="space-y-6">
            <div>
                <label className="block text-xs font-semibold text-slate-700">Address *</label>
                <textarea rows={3} required disabled={!canManage} value={data.address} onChange={(e) => setField('address', e.target.value)} className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm disabled:bg-slate-100" />
                <FieldError message={errors.address} />
            </div>

            <div className="grid gap-4 sm:grid-cols-2">
                <FormInput label="Latitude" disabled={!canManage} placeholder="e.g. 28.704060" value={data.latitude} onChange={(e) => setField('latitude', e.target.value)} error={errors.latitude} />
                <FormInput label="Longitude" disabled={!canManage} placeholder="e.g. 77.102493" value={data.longitude} onChange={(e) => setField('longitude', e.target.value)} error={errors.longitude} />
                <FormInput label="Google Maps Link" type="url" disabled={!canManage} placeholder="https://maps.google.com/..." value={data.google_maps_url} onChange={(e) => setField('google_maps_url', e.target.value)} error={errors.google_maps_url} />
                <FormInput label="Country *" required disabled={!canManage} value={data.country} onChange={(e) => setField('country', e.target.value)} error={errors.country} />
            </div>

            <div className="border-t border-slate-200 pt-5">
                <h3 className="mb-3 text-xs font-semibold text-slate-700">Distances</h3>
                <div className="grid gap-4 sm:grid-cols-2">
                    <FormInput label="Distance from Airport (km/mins)" disabled={!canManage} placeholder="e.g. 15 km (30 mins)" value={data.distance_airport} onChange={(e) => setField('distance_airport', e.target.value)} error={errors.distance_airport} />
                    <FormInput label="Distance from City Center (km/mins)" disabled={!canManage} placeholder="e.g. 2 km (10 mins)" value={data.distance_city_center} onChange={(e) => setField('distance_city_center', e.target.value)} error={errors.distance_city_center} />
                </div>
            </div>

            <div className="rounded-xl border border-stone-200 bg-stone-50/70 p-4">
                <div className="mb-3 flex items-center justify-between">
                    <h3 className="text-sm font-semibold">Nearby Places &amp; Landmarks</h3>
                    {canManage && (
                        <button
                            type="button"
                            onClick={addNearby}
                            className="cursor-pointer rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-medium text-white hover:bg-slate-800"
                        >
                            + Add Nearby Place
                        </button>
                    )}
                </div>

                {data.nearby_places.length === 0 ? (
                    <p className="text-xs text-stone-500">No nearby places added yet.</p>
                ) : (
                    <div className="space-y-2.5">
                        {data.nearby_places.map((place, idx) => (
                            <div key={idx} className="grid items-end gap-2 sm:grid-cols-12">
                                <div className="sm:col-span-6">
                                    <FormInput
                                        label="Place name"
                                        disabled={!canManage}
                                        placeholder="Baga Beach"
                                        value={place.name}
                                        onChange={(e) => updateNearby(idx, { name: e.target.value })}
                                    />
                                </div>
                                <div className="sm:col-span-4">
                                    <FormInput
                                        label="Distance"
                                        disabled={!canManage}
                                        placeholder="1.2 km"
                                        value={place.distance_text}
                                        onChange={(e) => updateNearby(idx, { distance_text: e.target.value })}
                                    />
                                </div>
                                {canManage && (
                                    <div className="sm:col-span-2">
                                        <button
                                            type="button"
                                            onClick={() => removeNearby(idx)}
                                            className="w-full cursor-pointer rounded-lg border border-rose-200 bg-rose-50 px-2.5 py-2 text-xs font-medium text-rose-700 hover:bg-rose-100"
                                        >
                                            Remove
                                        </button>
                                    </div>
                                )}
                            </div>
                        ))}
                    </div>
                )}
            </div>
        </div>
    );
}
