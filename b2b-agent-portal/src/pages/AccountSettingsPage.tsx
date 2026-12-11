import { useState, type FormEvent } from 'react';
import { AgentPasswordForm } from '../components/AgentPasswordForm';
import { PortalLayout } from '../components/PortalLayout';
import { useAuth } from '../context/AuthContext';
import { api, ApiError } from '../lib/api';

export function AccountSettingsPage() {
    const { user, agency, refreshMe } = useAuth();
    const [name, setName] = useState(user?.name ?? '');
    const [agencyName, setAgencyName] = useState(agency?.agency_name ?? '');
    const [phone, setPhone] = useState(agency?.contact_phone ?? '');
    const [city, setCity] = useState(agency?.city ?? '');
    const [country, setCountry] = useState(agency?.country ?? '');
    const [busy, setBusy] = useState(false);
    const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);

    async function saveProfile(e: FormEvent) {
        e.preventDefault();
        setMsg(null);
        setBusy(true);
        try {
            const res = await api.updateProfile({
                name,
                agency_name: agencyName,
                contact_phone: phone || undefined,
                city: city || undefined,
                country: country || undefined,
            });
            await refreshMe();
            setMsg({ ok: true, text: res.message });
        } catch (err) {
            setMsg({ ok: false, text: err instanceof ApiError ? err.message : 'Unable to update profile.' });
        } finally {
            setBusy(false);
        }
    }

    const inputCls = 'tf-input w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2 text-sm text-slate-900 focus:border-[#1d70d8] focus:outline-none';

    return (
        <PortalLayout>
            <div className="mx-auto max-w-4xl space-y-6">
                <div>
                    <h1 className="text-2xl font-extrabold tracking-tight text-[#0f2544]">Account &amp; Password Settings</h1>
                    <p className="mt-1 text-sm text-slate-500">Update your travel agency details and change your B2B portal password.</p>
                </div>

                <form onSubmit={saveProfile} className="tf-surface space-y-4 rounded-2xl border border-slate-200 bg-white p-6 shadow-xs">
                    <h2 className="text-base font-bold text-[#0f2544]">Agency Profile</h2>
                    {msg && (
                        <div className={`rounded-xl border px-4 py-2.5 text-sm font-semibold ${msg.ok ? 'border-emerald-200 bg-emerald-50 text-emerald-800' : 'border-rose-200 bg-rose-50 text-rose-700'}`}>
                            {msg.text}
                        </div>
                    )}
                    <div className="grid gap-4 sm:grid-cols-2">
                        <div>
                            <label className="mb-1 block text-xs font-bold text-slate-500 uppercase">Contact Person Name</label>
                            <input type="text" required value={name} onChange={(e) => setName(e.target.value)} className={inputCls} />
                        </div>
                        <div>
                            <label className="mb-1 block text-xs font-bold text-slate-500 uppercase">Agency Name</label>
                            <input type="text" required value={agencyName} onChange={(e) => setAgencyName(e.target.value)} className={inputCls} />
                        </div>
                        <div>
                            <label className="mb-1 block text-xs font-bold text-slate-500 uppercase">Login Email (Read-only)</label>
                            <input type="email" disabled value={user?.email ?? ''} className={`${inputCls} opacity-70`} />
                        </div>
                        <div>
                            <label className="mb-1 block text-xs font-bold text-slate-500 uppercase">Contact Phone</label>
                            <input type="text" value={phone} onChange={(e) => setPhone(e.target.value)} className={inputCls} />
                        </div>
                        <div>
                            <label className="mb-1 block text-xs font-bold text-slate-500 uppercase">City</label>
                            <input type="text" value={city} onChange={(e) => setCity(e.target.value)} className={inputCls} />
                        </div>
                        <div>
                            <label className="mb-1 block text-xs font-bold text-slate-500 uppercase">Country</label>
                            <input type="text" value={country} onChange={(e) => setCountry(e.target.value)} className={inputCls} />
                        </div>
                    </div>
                    <div className="flex justify-end pt-2">
                        <button type="submit" disabled={busy} className="cursor-pointer rounded-xl bg-[#1d70d8] px-5 py-2.5 text-sm font-bold text-white shadow-sm hover:brightness-110 disabled:opacity-50">
                            {busy ? 'Saving...' : 'Save Agency Profile'}
                        </button>
                    </div>
                </form>

                <AgentPasswordForm />
            </div>
        </PortalLayout>
    );
}
