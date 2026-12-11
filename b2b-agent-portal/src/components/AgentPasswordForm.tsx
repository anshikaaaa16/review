import { useState, type FormEvent } from 'react';
import { api, ApiError } from '../lib/api';

export function AgentPasswordForm() {
    const [currentPassword, setCurrentPassword] = useState('');
    const [password, setPassword] = useState('');
    const [passwordConfirmation, setPasswordConfirmation] = useState('');
    const [busy, setBusy] = useState(false);
    const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);

    async function handleSubmit(e: FormEvent) {
        e.preventDefault();
        setMsg(null);
        setBusy(true);
        try {
            const res = await api.updatePassword({
                current_password: currentPassword,
                password,
                password_confirmation: passwordConfirmation,
            });
            setCurrentPassword('');
            setPassword('');
            setPasswordConfirmation('');
            setMsg({ ok: true, text: res.message });
        } catch (err) {
            setMsg({ ok: false, text: err instanceof ApiError ? err.message : 'Unable to update password.' });
        } finally {
            setBusy(false);
        }
    }

    const inputCls = 'tf-input w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2 text-sm text-slate-900 focus:border-[#1d70d8] focus:outline-none';

    return (
        <form onSubmit={handleSubmit} className="tf-surface space-y-4 rounded-2xl border border-slate-200 bg-white p-6 shadow-xs">
            <div>
                <h2 className="text-base font-bold text-[#0f2544]">Change Password</h2>
                <p className="mt-0.5 text-xs text-slate-500">Enter your current password and choose a new password (minimum 8 characters).</p>
            </div>
            {msg && (
                <div className={`rounded-xl border px-4 py-2.5 text-sm font-semibold ${msg.ok ? 'border-emerald-200 bg-emerald-50 text-emerald-800' : 'border-rose-200 bg-rose-50 text-rose-700'}`}>
                    {msg.text}
                </div>
            )}
            <div className="grid gap-4 sm:grid-cols-3">
                <div>
                    <label className="mb-1 block text-xs font-bold text-slate-500 uppercase">Current Password</label>
                    <input type="password" required value={currentPassword} onChange={(e) => setCurrentPassword(e.target.value)} className={inputCls} />
                </div>
                <div>
                    <label className="mb-1 block text-xs font-bold text-slate-500 uppercase">New Password</label>
                    <input type="password" required minLength={8} value={password} onChange={(e) => setPassword(e.target.value)} className={inputCls} />
                </div>
                <div>
                    <label className="mb-1 block text-xs font-bold text-slate-500 uppercase">Confirm New Password</label>
                    <input type="password" required minLength={8} value={passwordConfirmation} onChange={(e) => setPasswordConfirmation(e.target.value)} className={inputCls} />
                </div>
            </div>
            <div className="flex justify-end pt-2">
                <button type="submit" disabled={busy} className="cursor-pointer rounded-xl bg-[#1d70d8] px-5 py-2.5 text-sm font-bold text-white shadow-sm hover:brightness-110 disabled:opacity-50">
                    {busy ? 'Updating...' : 'Update Password'}
                </button>
            </div>
        </form>
    );
}
