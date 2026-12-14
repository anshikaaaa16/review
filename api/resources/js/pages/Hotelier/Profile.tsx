import { Head, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import { CapabilitiesList } from '../../components/CapabilitiesList';
import { FormInput } from '../../components/FormInput';
import { RoleBadge } from '../../components/StatusBadge';
import { AppLayout } from '../../layouts/AppLayout';
import type { PermissionItem, User } from '../../types/models';

interface Props {
    profile: User;
    role: string;
    permissions: string[];
    permissionDetails?: PermissionItem[];
}

export default function HotelierProfile({ profile, role, permissionDetails = [] }: Props) {
    const profileForm = useForm({ name: profile.name, email: profile.email });
    const pwdForm = useForm({ current_password: '', password: '', password_confirmation: '' });
    const btn =
        'cursor-pointer rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] px-4 py-2 text-sm font-bold text-white shadow-md shadow-blue-600/25 transition hover:brightness-110 disabled:opacity-50';

    function saveProfile(e: FormEvent) {
        e.preventDefault();
        profileForm.patch('/hotelier/profile');
    }

    function savePassword(e: FormEvent) {
        e.preventDefault();
        pwdForm.put('/hotelier/profile/password', { onSuccess: () => pwdForm.reset() });
    }

    return (
        <>
            <Head title="Profile — Tripfactory" />
            <AppLayout title="Profile Settings" subtitle="Update your account details and password.">
                <div className="grid gap-6 lg:grid-cols-3">
                    <form
                        onSubmit={saveProfile}
                        className="rounded-2xl border border-stone-200 bg-white p-6 lg:col-span-2"
                    >
                        <h2 className="text-base font-semibold">Account Information</h2>
                        <div className="mt-4 grid gap-4 sm:grid-cols-2">
                            <FormInput
                                label="Full name"
                                required
                                value={profileForm.data.name}
                                onChange={(e) => profileForm.setData('name', e.target.value)}
                                error={profileForm.errors.name}
                            />
                            <FormInput
                                label="Email"
                                type="email"
                                required
                                value={profileForm.data.email}
                                onChange={(e) => profileForm.setData('email', e.target.value)}
                                error={profileForm.errors.email}
                            />
                        </div>
                        <div className="mt-5 flex justify-end">
                            <button type="submit" disabled={profileForm.processing} className={btn}>
                                {profileForm.processing ? 'Saving...' : 'Save Profile'}
                            </button>
                        </div>
                    </form>

                    <div className="rounded-2xl border border-stone-200 bg-white p-6">
                        <div className="flex items-center justify-between gap-2">
                            <h2 className="text-base font-semibold">Your Access &amp; Capabilities</h2>
                            <RoleBadge role={role} />
                        </div>
                        <p className="mt-1 text-xs text-stone-500">
                            Actions enabled for your account:
                        </p>
                        <div className="mt-4 max-h-[28rem] overflow-y-auto pr-1">
                            <CapabilitiesList items={permissionDetails} emptyText="No capabilities enabled for your account." />
                        </div>
                    </div>

                    <form
                        onSubmit={savePassword}
                        className="rounded-2xl border border-stone-200 bg-white p-6 lg:col-span-2"
                    >
                        <h2 className="text-base font-semibold">Change Password</h2>
                        <div className="mt-4 grid gap-4 sm:grid-cols-3">
                            <FormInput
                                label="Current password"
                                type="password"
                                required
                                value={pwdForm.data.current_password}
                                onChange={(e) => pwdForm.setData('current_password', e.target.value)}
                                error={pwdForm.errors.current_password}
                            />
                            <FormInput
                                label="New password"
                                type="password"
                                required
                                minLength={8}
                                value={pwdForm.data.password}
                                onChange={(e) => pwdForm.setData('password', e.target.value)}
                                error={pwdForm.errors.password}
                            />
                            <FormInput
                                label="Confirm password"
                                type="password"
                                required
                                minLength={8}
                                value={pwdForm.data.password_confirmation}
                                onChange={(e) => pwdForm.setData('password_confirmation', e.target.value)}
                                error={pwdForm.errors.password_confirmation}
                            />
                        </div>
                        <div className="mt-5 flex justify-end">
                            <button type="submit" disabled={pwdForm.processing} className={btn}>
                                {pwdForm.processing ? 'Updating...' : 'Update Password'}
                            </button>
                        </div>
                    </form>
                </div>
            </AppLayout>
        </>
    );
}
