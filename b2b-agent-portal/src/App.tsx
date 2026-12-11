import type { ReactNode } from 'react';
import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom';
import { AuthProvider, useAuth } from './context/AuthContext';
import { BrandProvider, useBrand } from './context/BrandContext';
import { LandingPage } from './pages/LandingPage';
import { LoginPage } from './pages/LoginPage';
import { SearchPage } from './pages/SearchPage';
import { HotelDetailPage } from './pages/HotelDetailPage';
import { BookingsPage } from './pages/BookingsPage';
import { BookingVoucherPage } from './pages/BookingVoucherPage';
import { AccountSettingsPage } from './pages/AccountSettingsPage';

function BrandSplashLoader() {
    const brand = useBrand();
    return (
        <div className="radiant-canvas flex min-h-screen flex-col items-center justify-center gap-4 p-6">
            <div className="relative flex h-14 w-14 items-center justify-center">
                <span className="absolute inset-0 animate-ping rounded-2xl bg-[#1d70d8]/25" />
                <span className="relative flex h-12 w-12 items-center justify-center rounded-2xl bg-gradient-to-br from-[#0f2544] to-[#1d70d8] text-white shadow-lg">
                    <span className="h-6 w-6 animate-spin rounded-full border-2 border-white/30 border-t-white" />
                </span>
            </div>
            <div className="text-center">
                <p className="text-sm font-extrabold text-[#0f2544]">{brand.brand_name}</p>
                <p className="mt-0.5 text-xs font-medium text-slate-500">Connecting to B2B Hotel Marketplace...</p>
            </div>
        </div>
    );
}

function HomeRoute() {
    const { user, loading } = useAuth();
    if (loading) return <BrandSplashLoader />;
    return user ? <SearchPage /> : <LandingPage />;
}

function Protected({ children }: { children: ReactNode }) {
    const { user, loading } = useAuth();
    if (loading) return <BrandSplashLoader />;
    return user ? <>{children}</> : <Navigate to="/login" replace />;
}

function GuestOnly({ children }: { children: ReactNode }) {
    const { user, loading } = useAuth();
    if (loading) return null;
    return user ? <Navigate to="/" replace /> : <>{children}</>;
}

export function App() {
    return (
        <BrandProvider>
            <AuthProvider>
                <BrowserRouter>
                    <Routes>
                        <Route path="/" element={<HomeRoute />} />
                        <Route path="/login" element={<GuestOnly><LoginPage /></GuestOnly>} />
                        <Route path="/hotels/:id" element={<Protected><HotelDetailPage /></Protected>} />
                        <Route path="/bookings" element={<Protected><BookingsPage /></Protected>} />
                        <Route path="/bookings/:id" element={<Protected><BookingVoucherPage /></Protected>} />
                        <Route path="/account" element={<Protected><AccountSettingsPage /></Protected>} />
                        <Route path="*" element={<Navigate to="/" replace />} />
                    </Routes>
                </BrowserRouter>
            </AuthProvider>
        </BrandProvider>
    );
}
