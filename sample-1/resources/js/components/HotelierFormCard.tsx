import { useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import type { User } from '../types/models';
import { FormInput } from './FormInput';

interface Props {
    hotelier?: User | null;
    onClose: () => void;
}

export function HotelierFormCard({ hotelier, onClose }: Props) {
    const isEdit = Boolean(hotelier);
    const form = useForm({
        name: hotelier?.name ?? '',
        email: hotelier?.email ?? '',
        password: '',
    });

    function submit(e: FormEvent) {
        e.preventDefault();
        if (isEdit && hotelier) {
            form.transform((data) => {
                const payload: Record<string, string> = { name: data.name, email: data.email };
                if (data.password.trim() !== '') {
                    payload.password = data.password;
                }
                return payload;
            });
            form.patch(`/admin/hoteliers/${hotelier.id}`, { onSuccess: onClose });
            return;
        }
        form.post('/admin/hoteliers', {
            onSuccess: () => {
                form.reset();
                onClose();
            },
        });
    }

    return (
        <form
            onSubmit={submit}
            className={`mb-6 rounded-2xl border bg-white p-6 ${isEdit ? 'border-teal-300' : 'border-stone-200'}`}
        >
            <h2 className="text-base font-semibold">
                {isEdit ? `Edit Hotelier: ${hotelier?.name}` : 'New Hotelier Account'}
            </h2>
            <div className="mt-4 grid gap-4 sm:grid-cols-3">
                <FormInput
                    label="Full name"
                    required
                    value={form.data.name}
                    onChange={(e) => form.setData('name', e.target.value)}
                    error={form.errors.name}
                />
                <FormInput
                    label="Email"
                    type="email"
                    required
                    value={form.data.email}
                    onChange={(e) => form.setData('email', e.target.value)}
                    error={form.errors.email}
                />
                <FormInput
                    label={isEdit ? 'Reset password (optional)' : 'Initial password (min 8 chars)'}
                    type="password"
                    required={!isEdit}
                    minLength={isEdit ? undefined : 8}
                    placeholder={isEdit ? 'Leave blank to keep current' : ''}
                    value={form.data.password}
                    onChange={(e) => form.setData('password', e.target.value)}
                    error={form.errors.password}
                />
            </div>
            <div className="mt-4 flex justify-end gap-2">
                <button
                    type="button"
                    onClick={onClose}
                    className="cursor-pointer rounded-lg border border-stone-300 px-3.5 py-2 text-sm font-medium text-stone-700 hover:bg-stone-100"
                >
                    Cancel
                </button>
                <button
                    type="submit"
                    disabled={form.processing}
                    className="cursor-pointer rounded-lg bg-slate-900 px-4 py-2 text-sm font-medium text-white hover:bg-slate-800 disabled:opacity-50"
                >
                    {form.processing ? 'Saving...' : isEdit ? 'Save Changes' : 'Create Hotelier'}
                </button>
            </div>
        </form>
    );
}
