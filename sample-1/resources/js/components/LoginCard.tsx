import { useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { useState } from 'react';
import { FieldError } from './FieldError';
import { useBranding } from '../lib/branding';

const ICON = {
    shield: 'M12 3l7 4v5c0 5-3.5 8.5-7 9-3.5-.5-7-4-7-9V7l7-4z',
    mail: 'M4 6h16a1 1 0 011 1v10a1 1 0 01-1 1H4a1 1 0 01-1-1V7a1 1 0 011-1zm0 2l8 5 8-5',
    lock: 'M7 11V7a5 5 0 0110 0v4M5 11h14a2 2 0 012 2v7a2 2 0 01-2 2H5a2 2 0 01-2-2v-7a2 2 0 012-2z',
    eye: 'M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12zm10-3a3 3 0 100 6 3 3 0 000-6z',
};

function Svg({ d, cls = 'h-4 w-4' }: { d: string; cls?: string }) {
    return (
        <svg viewBox="0 0 24 24" className={cls} fill="none" stroke="currentColor" strokeWidth="1.9">
            <path strokeLinecap="round" strokeLinejoin="round" d={d} />
        </svg>
    );
}

export function LoginCard() {
    const branding = useBranding();
    const [showPwd, setShowPwd] = useState(false);
    const [remember, setRemember] = useState(false);
    const form = useForm({ email: '', password: '' });

    function submit(e: FormEvent) {
        e.preventDefault();
        form.post('/login');
    }

    const inputCls =
        'w-full rounded-xl border border-slate-300 bg-white py-2.5 pr-10 pl-10 text-sm text-slate-900 focus:border-[#1d70d8] focus:ring-2 focus:ring-blue-500/20 focus:outline-none';

    return (
        <div className="mx-auto w-full max-w-[480px] rounded-3xl bg-white p-8 shadow-2xl shadow-slate-950/30 sm:p-9">
            <h2 className="text-2xl font-extrabold tracking-tight text-[#0f2544]">Login to Your Account</h2>
            <p className="mt-1 text-sm text-slate-500">Sign in with your {branding.brand_name} email and password</p>

            <form onSubmit={submit} className="mt-6 space-y-4">
                <div>
                    <div className="relative">
                        <span className="pointer-events-none absolute inset-y-0 left-3.5 flex items-center text-slate-400"><Svg d={ICON.mail} /></span>
                        <input type="email" required autoFocus value={form.data.email} onChange={(e) => form.setData('email', e.target.value)} placeholder="Email Address" className={inputCls} />
                    </div>
                    <FieldError message={form.errors.email} />
                </div>

                <div>
                    <div className="relative">
                        <span className="pointer-events-none absolute inset-y-0 left-3.5 flex items-center text-slate-400"><Svg d={ICON.lock} /></span>
                        <input type={showPwd ? 'text' : 'password'} required value={form.data.password} onChange={(e) => form.setData('password', e.target.value)} placeholder="Password" className={inputCls} />
                        <button type="button" onClick={() => setShowPwd((v) => !v)} className="absolute inset-y-0 right-3 flex cursor-pointer items-center text-slate-400 hover:text-slate-600" aria-label="Toggle password">
                            <Svg d={ICON.eye} />
                        </button>
                    </div>
                    <FieldError message={form.errors.password} />
                </div>

                <div className="flex items-center justify-between text-xs">
                    <label className="flex cursor-pointer items-center gap-2 text-slate-600">
                        <input type="checkbox" checked={remember} onChange={(e) => setRemember(e.target.checked)} className="h-4 w-4 rounded accent-[#1d70d8]" />
                        <span>Remember me</span>
                    </label>
                    
                </div>

                <button type="submit" disabled={form.processing} className="w-full cursor-pointer rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] py-3 text-sm font-bold text-white shadow-lg shadow-blue-600/25 transition hover:brightness-110 disabled:opacity-50">
                    {form.processing ? 'Signing in...' : 'Sign In →'}
                </button>
            </form>

            <div className="mt-6 flex items-center gap-3 rounded-xl border border-slate-200/80 bg-slate-50 px-3.5 py-2.5">
                <Svg d={ICON.shield} cls="h-5 w-5 shrink-0 text-[#1d70d8]" />
                <div>
                    <p className="text-xs font-bold text-[#0f2544]">Your data is safe with us</p>
                    <p className="text-[11px] text-slate-500">Enterprise-grade security for your peace of mind.</p>
                </div>
            </div>
        </div>
    );
}
