import { Head, Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { CapabilitiesList } from '../../components/CapabilitiesList';
import { FormInput } from '../../components/FormInput';
import { RoleBadge } from '../../components/StatusBadge';
import { AppLayout } from '../../layouts/AppLayout';
import { useBranding } from '../../lib/branding';
import type { PermissionItem, User } from '../../types/models';

interface Props {
    profile: User;
    role: string;
    permissions: string[];
    permissionDetails?: PermissionItem[];
}

export default function AccountSettings({ profile, role, permissions, permissionDetails = [] }: Props) {
    const branding = useBranding();
    const canManageBranding = role === 'superadmin' || permissions.includes('branding.manage');
    const pf = useForm({ name: profile.name, email: profile.email });
    const pw = useForm({ current_password: '', password: '', password_confirmation: '' });
    const btn = 'cursor-pointer rounded-xl bg-[#1d70d8] px-4 py-2 text-sm font-bold text-white shadow-sm hover:brightness-110 disabled:opacity-50';

    return (
        <>
            <Head title={`Account Settings — ${branding.brand_name}`} />
            <AppLayout
                title="Account & Password Settings"
                subtitle="Update your profile details and change your login password."
                actions={canManageBranding ? <Link href="/admin/branding" className="rounded-xl border border-slate-200 bg-white px-4 py-2 text-xs font-bold text-[#0f2544] shadow-xs hover:bg-slate-50">Brand Settings →</Link> : undefined}
            >
                <div className="grid gap-6 lg:grid-cols-3">
                    <div className="space-y-6 lg:col-span-2">
                        <form onSubmit={(e: FormEvent) => { e.preventDefault(); pf.patch('/account', { preserveScroll: true }); }} className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs">
                            <h2 className="text-base font-bold text-[#0f2544]">Account Information</h2>
                            <div className="mt-4 grid gap-4 sm:grid-cols-2">
                                <FormInput label="Full name" required value={pf.data.name} onChange={(e) => pf.setData('name', e.target.value)} error={pf.errors.name} />
                                <FormInput label="Email address" type="email" required value={pf.data.email} onChange={(e) => pf.setData('email', e.target.value)} error={pf.errors.email} />
                            </div>
                            <div className="mt-5 flex justify-end">
                                <button type="submit" disabled={pf.processing} className={btn}>{pf.processing ? 'Saving...' : 'Save Account'}</button>
                            </div>
                        </form>

                        <form onSubmit={(e: FormEvent) => { e.preventDefault(); pw.put('/account/password', { preserveScroll: true, onSuccess: () => pw.reset() }); }} className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs">
                            <h2 className="text-base font-bold text-[#0f2544]">Change Password</h2>
                            <p className="mt-0.5 text-xs text-slate-500">Enter your current password and choose a new password (min 8 characters).</p>
                            <div className="mt-4 grid gap-4 sm:grid-cols-3">
                                <FormInput label="Current password" type="password" required value={pw.data.current_password} onChange={(e) => pw.setData('current_password', e.target.value)} error={pw.errors.current_password} />
                                <FormInput label="New password" type="password" required minLength={8} value={pw.data.password} onChange={(e) => pw.setData('password', e.target.value)} error={pw.errors.password} />
                                <FormInput label="Confirm password" type="password" required minLength={8} value={pw.data.password_confirmation} onChange={(e) => pw.setData('password_confirmation', e.target.value)} error={pw.errors.password_confirmation} />
                            </div>
                            <div className="mt-5 flex justify-end">
                                <button type="submit" disabled={pw.processing} className={btn}>{pw.processing ? 'Updating...' : 'Update Password'}</button>
                            </div>
                        </form>
                    </div>

                    <div className="space-y-6">
                        <div className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs">
                            <div className="flex items-center justify-between gap-2">
                                <h2 className="text-base font-bold text-[#0f2544]">Your Access &amp; Capabilities</h2>
                                <RoleBadge role={role} />
                            </div>
                            <p className="mt-1 text-xs text-slate-500">
                                Actions currently enabled for your account:
                            </p>
                            <div className="mt-4 max-h-[28rem] overflow-y-auto pr-1">
                                <CapabilitiesList items={permissionDetails} emptyText="No capabilities enabled for your account." />
                            </div>
                        </div>
                        {canManageBranding && (
                            <div className="rounded-2xl border border-blue-200 bg-blue-50/70 p-5 shadow-xs">
                                <h3 className="text-sm font-bold text-[#0f2544]">Logo &amp; Brand Colors</h3>
                                <p className="mt-1 text-xs text-slate-600">Customize platform logo, brand name, and colors across all portals.</p>
                                <Link href="/admin/branding" className="mt-3 inline-block rounded-xl bg-[#1d70d8] px-4 py-2 text-xs font-bold text-white hover:brightness-110">Open Brand Settings →</Link>
                            </div>
                        )}
                    </div>
                </div>
            </AppLayout>
        </>
    );
}
