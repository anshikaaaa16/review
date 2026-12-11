import { createContext, useContext, useEffect, useState, type ReactNode } from 'react';
import { api, getToken, setToken } from '../lib/api';
import type { AgentBookingStats, AgentProfile, User } from '../types/api';

interface AuthState {
    user: User | null;
    agency: AgentProfile | null;
    stats: AgentBookingStats | null;
    loading: boolean;
    login: (email: string, password: string) => Promise<void>;
    logout: () => Promise<void>;
    refreshMe: () => Promise<void>;
}

const AuthContext = createContext<AuthState | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
    const [user, setUser] = useState<User | null>(null);
    const [agency, setAgency] = useState<AgentProfile | null>(null);
    const [stats, setStats] = useState<AgentBookingStats | null>(null);
    const [loading, setLoading] = useState(true);

    async function refreshMe() {
        if (!getToken()) {
            setUser(null);
            setAgency(null);
            setStats(null);
            setLoading(false);
            return;
        }
        try {
            const data = await api.me();
            setUser(data.user);
            setAgency(data.agency);
            setStats(data.stats);
        } catch {
            setToken(null);
            setUser(null);
            setAgency(null);
            setStats(null);
        } finally {
            setLoading(false);
        }
    }

    useEffect(() => {
        void refreshMe();
        const onUnauth = () => {
            setUser(null);
            setAgency(null);
            setStats(null);
        };
        window.addEventListener('tf:unauthorized', onUnauth);
        return () => window.removeEventListener('tf:unauthorized', onUnauth);
    }, []);

    async function login(email: string, password: string) {
        const res = await api.login(email, password);
        setToken(res.token);
        setUser(res.user);
        setAgency(res.agency);
        await refreshMe();
    }

    async function logout() {
        try {
            await api.logout();
        } catch {
            // Ignore network errors on sign out
        } finally {
            setToken(null);
            setUser(null);
            setAgency(null);
            setStats(null);
        }
    }

    return (
        <AuthContext.Provider value={{ user, agency, stats, loading, login, logout, refreshMe }}>
            {children}
        </AuthContext.Provider>
    );
}

export function useAuth() {
    const ctx = useContext(AuthContext);
    if (!ctx) throw new Error('useAuth must be used inside AuthProvider');
    return ctx;
}
