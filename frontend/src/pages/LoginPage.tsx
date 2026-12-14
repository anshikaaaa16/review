import { useState, type FormEvent } from 'react';
import { useNavigate } from 'react-router-dom';
import { BrandLogo } from '../components/BrandLogo';
import { useAuth } from '../context/AuthContext';
import { useBrand } from '../context/BrandContext';
import { ApiError } from '../lib/api';

export function LoginPage() {
    const { login } = useAuth();
    const brand = useBrand();
    const navigate = useNavigate();
    const [email, setEmail] = useState('');
    const [password, setPassword] = useState('');
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState<string | null>(null);

    async function handleSubmit(e: FormEvent) {
        e.preventDefault();
        setError(null);
        setBusy(true);
        try {
            await login(email, password);
            navigate('/', { replace: true });
        } catch (err) {
            setError(err instanceof ApiError ? err.message : 'Unable to reach TripFactory API server.');
        } finally {
            setBusy(false);
        }
    }

    return (
        <div className="flex min-h-screen items-center justify-center bg-gradient-to-br from-[#0b1b34] via-[#0f2544] to-[#143566] p-4">
            <div className="grid w-full max-w-4xl overflow-hidden rounded-3xl bg-white shadow-2xl md:grid-cols-2">
                <div className="flex flex-col justify-between bg-gradient-to-br from-[#0f2544] to-[#1d70d8] p-8 text-white sm:p-10">
                    <div>
                        <BrandLogo size="lg" darkSurface subtitle={brand.tagline} />
                        <h1 className="mt-10 font-serif text-4xl leading-[1.08] font-normal">
                            Curated stays,{' '}
                            <span className="italic text-[#8ac5ff]">confirmed</span> in a heartbeat.
                        </h1>
                        <p className="mt-4 text-sm leading-relaxed text-blue-100/85">
                            Handpicked hotels, exclusive agency rates, and ready-to-share client vouchers—all in one place.
                        </p>
                    </div>
                    <p className="mt-10 text-xs font-medium text-blue-200/80">
                        Trusted by travel partners worldwide.
                    </p>
                </div>

                <div className="p-8 sm:p-10">
                    <h2 className="text-2xl font-extrabold text-slate-900">Agent Sign In</h2>
                    <p className="mt-1 text-sm text-slate-500">Use your approved Travel Agency credentials.</p>
                    {error && <div className="mt-4 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm font-medium text-rose-700">{error}</div>}

                    <form onSubmit={handleSubmit} className="mt-6 space-y-4">
                        <div>
                            <label className="mb-1 block text-xs font-bold text-slate-600 uppercase">Agency Email</label>
                            <input type="email" required autoFocus placeholder="Enter agency email" value={email} onChange={(e) => setEmail(e.target.value)} className="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm text-slate-900 focus:border-[#1d70d8] focus:outline-none" />
                        </div>
                        <div>
                            <label className="mb-1 block text-xs font-bold text-slate-600 uppercase">Password</label>
                            <input type="password" required placeholder="Enter password" value={password} onChange={(e) => setPassword(e.target.value)} className="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm text-slate-900 focus:border-[#1d70d8] focus:outline-none" />
                        </div>
                        <button type="submit" disabled={busy} className="w-full cursor-pointer rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] py-3 text-sm font-bold text-white shadow-md hover:opacity-95 disabled:opacity-60">
                            {busy ? 'Authenticating...' : 'Sign In to B2B Portal'}
                        </button>
                    </form>
                </div>
            </div>
        </div>
    );
}
