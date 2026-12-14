import type { FormEvent } from 'react';
import { useForm } from '@inertiajs/react';
import { FormInput } from '@/components/FormInput';

export function AgentCreateForm({ onCreated }: { onCreated: () => void }) {
    const form = useForm({
        name: '',
        email: '',
        password: '',
        agency_name: '',
        contact_phone: '',
        city: '',
        country: 'India',
        markup_override_percent: '',
    });

    function submit(e: FormEvent) {
        e.preventDefault();
        form.transform((d) => ({
            ...d,
            markup_override_percent: d.markup_override_percent.trim() === '' ? null : d.markup_override_percent.trim(),
        }));
        form.post('/admin/agents', {
            preserveScroll: true,
            onSuccess: () => {
                form.reset();
                onCreated();
            },
        });
    }

    return (
        <form onSubmit={submit} className="mb-6 rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
            <h2 className="mb-4 text-sm font-bold tracking-wide text-slate-800 uppercase">New Travel Agent Account</h2>
            <div className="grid gap-4 md:grid-cols-3">
                <FormInput label="Agent Contact Name" value={form.data.name} onChange={(e) => form.setData('name', e.target.value)} error={form.errors.name} required />
                <FormInput label="Agency Name" value={form.data.agency_name} onChange={(e) => form.setData('agency_name', e.target.value)} error={form.errors.agency_name} required />
                <FormInput label="Login Email" type="email" value={form.data.email} onChange={(e) => form.setData('email', e.target.value)} error={form.errors.email} required />
                <FormInput label="Initial Password" type="password" value={form.data.password} onChange={(e) => form.setData('password', e.target.value)} error={form.errors.password} required />
                <FormInput label="Phone" value={form.data.contact_phone} onChange={(e) => form.setData('contact_phone', e.target.value)} />
                <FormInput label="City" value={form.data.city} onChange={(e) => form.setData('city', e.target.value)} />
                <FormInput label="Country" value={form.data.country} onChange={(e) => form.setData('country', e.target.value)} />
                <FormInput label="Custom Markup Override % (Optional)" type="number" value={form.data.markup_override_percent} onChange={(e) => form.setData('markup_override_percent', e.target.value)} placeholder="Default: room markup" />
            </div>
            <div className="mt-4 flex justify-end">
                <button type="submit" disabled={form.processing} className="cursor-pointer rounded-xl bg-[#1d70d8] px-5 py-2 text-sm font-bold text-white hover:bg-[#0f5bb5] disabled:opacity-60">
                    {form.processing ? 'Creating...' : 'Create Agent Account'}
                </button>
            </div>
        </form>
    );
}
