import { Head, Link, router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { ConfirmDialog } from '../../components/ConfirmDialog';
import { ContentTaxonomyTab } from '../../components/hotelbuilder/ContentTaxonomyTab';
import { GalleryMediaTab } from '../../components/hotelbuilder/GalleryMediaTab';
import { LocationDistancesTab } from '../../components/hotelbuilder/LocationDistancesTab';
import { PoliciesContactTab } from '../../components/hotelbuilder/PoliciesContactTab';
import { SummarySidebar } from '../../components/hotelbuilder/SummarySidebar';
import { SupplierInternalTab } from '../../components/hotelbuilder/SupplierInternalTab';
import { useHotelBuilderForms } from '../../components/hotelbuilder/useHotelBuilderForms';
import { InventoryPanel } from '../../components/InventoryPanel';
import { RoomTypesSection } from '../../components/RoomTypesSection';
import { AppLayout } from '../../layouts/AppLayout';
import type {
    Hotel,
    HotelImage,
    HotelNearbyPlace,
    HotelSupplierDetail,
    MasterData,
    RoomInventory,
    RoomType,
    SharedProps,
    User,
} from '../../types/models';

type TabKey = 'content' | 'location' | 'media' | 'policies' | 'supplier' | 'rooms';

interface Props {
    hotel: Hotel;
    owner: User;
    roomTypes: RoomType[];
    inventories: RoomInventory[];
    canManage: boolean;
    canDelete: boolean;
    hotelTypeIds: number[];
    travellerTypeIds: number[];
    amenityIds: number[];
    badgeIds: number[];
    images: HotelImage[];
    nearbyPlaces: HotelNearbyPlace[];
    masterData: MasterData;
    supplierDetail?: HotelSupplierDetail | null;
}

export default function HotelShow(props: Props) {
    const { hotel, owner, roomTypes, inventories, canManage, canDelete, images, masterData } = props;
    const role = usePage<SharedProps>().props.auth?.role ?? '';
    const isAdmin = role === 'admin' || role === 'superadmin';
    const [activeTab, setActiveTab] = useState<TabKey>('content');
    const [confirmDelete, setConfirmDelete] = useState(false);
    const { hotelForm, adminForm, setHotelField, setAdminField, save } = useHotelBuilderForms({ ...props, isAdmin });

    function deleteHotel() {
        router.delete(`/hotels/${hotel.id}`, { onFinish: () => setConfirmDelete(false) });
    }

    const tabs: { key: TabKey; label: string }[] = [
        { key: 'content', label: 'Content & Taxonomy' },
        { key: 'location', label: 'Location & Distances' },
        { key: 'media', label: 'Gallery & Media' },
        { key: 'policies', label: 'Policies' },
        { key: 'supplier', label: isAdmin ? 'Supplier & Internal' : 'Contact Info' },
        { key: 'rooms', label: `Rooms & Rates (${roomTypes.length})` },
    ];

    return (
        <>
            <Head title={`${hotel.name} — Hotel Builder`} />
            <AppLayout title="" subtitle="">
                <div className="mb-3">
                    <Link href="/hotels" className="text-xs font-medium text-slate-500 hover:text-slate-900">
                        ← Back to Hotels
                    </Link>
                </div>

                <div className="grid items-start gap-6 lg:grid-cols-12">
                    <div className="lg:col-span-4">
                        <SummarySidebar
                            hotelId={hotel.id}
                            featuredImageUrl={hotel.featured_image_url}
                            data={hotelForm.data}
                            errors={hotelForm.errors}
                            setField={setHotelField}
                            adminData={adminForm.data}
                            setAdminField={setAdminField}
                            owner={owner}
                            canManage={canManage}
                            isAdmin={isAdmin}
                            saving={isAdmin ? adminForm.processing : hotelForm.processing}
                            onSave={save}
                            onDelete={canDelete ? () => setConfirmDelete(true) : undefined}
                        />
                    </div>

                    <div className="overflow-hidden rounded-2xl border border-slate-200/80 bg-white shadow-sm lg:col-span-8">
                        <div className="h-1.5 bg-gradient-to-r from-[#0f2544] via-[#1d70d8] to-[#6cb4ff]" />
                        <div className="flex flex-wrap border-b border-slate-200 bg-[#f4f7fc] px-2">
                            {tabs.map((t) => (
                                <button
                                    key={t.key}
                                    type="button"
                                    onClick={() => setActiveTab(t.key)}
                                    className={
                                        activeTab === t.key
                                            ? 'cursor-pointer border-b-2 border-[#1d70d8] bg-white px-4 py-3 text-xs font-bold text-[#1d70d8]'
                                            : 'cursor-pointer border-b-2 border-transparent px-4 py-3 text-xs font-medium text-slate-600 hover:text-[#0f2544]'
                                    }
                                >
                                    {t.label}
                                </button>
                            ))}
                        </div>

                        <div className="p-6">
                            {activeTab === 'content' && (
                                <ContentTaxonomyTab
                                    data={hotelForm.data}
                                    errors={hotelForm.errors}
                                    setField={setHotelField}
                                    adminData={adminForm.data}
                                    setAdminField={setAdminField}
                                    masterData={masterData}
                                    canManage={canManage}
                                    isAdmin={isAdmin}
                                />
                            )}
                            {activeTab === 'location' && (
                                <LocationDistancesTab
                                    data={hotelForm.data}
                                    errors={hotelForm.errors}
                                    setField={setHotelField}
                                    canManage={canManage}
                                />
                            )}
                            {activeTab === 'media' && (
                                <GalleryMediaTab
                                    hotelId={hotel.id}
                                    images={images}
                                    data={hotelForm.data}
                                    errors={hotelForm.errors}
                                    setField={setHotelField}
                                    canManage={canManage}
                                />
                            )}
                            {activeTab === 'policies' && (
                                <PoliciesContactTab
                                    data={hotelForm.data}
                                    errors={hotelForm.errors}
                                    setField={setHotelField}
                                    canManage={canManage}
                                />
                            )}
                            {activeTab === 'supplier' && (
                                <SupplierInternalTab
                                    hotelData={hotelForm.data}
                                    hotelErrors={hotelForm.errors}
                                    setHotelField={setHotelField}
                                    data={adminForm.data}
                                    errors={adminForm.errors}
                                    setField={setAdminField}
                                    canManage={canManage}
                                    isAdmin={isAdmin}
                                />
                            )}
                            {activeTab === 'rooms' && (
                                <div className="space-y-6">
                                    <RoomTypesSection hotelId={hotel.id} roomTypes={roomTypes} canManage={canManage} />
                                    <InventoryPanel
                                        hotelId={hotel.id}
                                        roomTypes={roomTypes}
                                        inventories={inventories}
                                        canManage={canManage}
                                    />
                                </div>
                            )}
                        </div>
                    </div>
                </div>

                <ConfirmDialog
                    open={confirmDelete}
                    title="Delete Hotel?"
                    message={`Are you sure you want to permanently delete "${hotel.name}" and all its room types, media, and inventory?`}
                    confirmLabel="Yes, Delete Hotel"
                    onConfirm={deleteHotel}
                    onCancel={() => setConfirmDelete(false)}
                />
            </AppLayout>
        </>
    );
}
