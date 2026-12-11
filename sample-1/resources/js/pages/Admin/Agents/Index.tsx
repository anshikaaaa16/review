import { useState } from 'react';
import { router } from '@inertiajs/react';
import { AppLayout } from '@/layouts/AppLayout';
import { ConfirmDialog } from '@/components/ConfirmDialog';
import { AgentCreateForm } from '@/components/AgentCreateForm';
import { AgentsTable, type AgentRow } from '@/components/AgentsTable';

export default function AdminAgentsIndex({ agents }: { agents: AgentRow[] }) {
    const [showCreate, setShowCreate] = useState(false);
    const [deleteTarget, setDeleteTarget] = useState<AgentRow | null>(null);

    function toggleActive(a: AgentRow) {
        router.patch(
            `/admin/agents/${a.id}`,
            {
                agency_name: a.agency_name,
                contact_phone: a.contact_phone,
                city: a.city,
                country: a.country,
                markup_override_percent: a.markup_override_percent,
                is_active: !a.is_active,
            },
            { preserveScroll: true },
        );
    }

    function saveMarkup(a: AgentRow, markup: string | null) {
        router.patch(
            `/admin/agents/${a.id}`,
            {
                agency_name: a.agency_name,
                contact_phone: a.contact_phone,
                city: a.city,
                country: a.country,
                markup_override_percent: markup,
                is_active: a.is_active,
            },
            { preserveScroll: true },
        );
    }

    return (
        <AppLayout
            title="B2B Travel Agents"
            subtitle="Approved agencies booking pre-purchased room allotment via API."
            actions={
                <button type="button" onClick={() => setShowCreate((v) => !v)} className="cursor-pointer rounded-xl bg-gradient-to-r from-[#1d70d8] to-[#0f5bb5] px-4 py-2.5 text-sm font-bold text-white shadow-sm">
                    {showCreate ? 'Close Form' : '+ Onboard Travel Agent'}
                </button>
            }
        >
            {showCreate && <AgentCreateForm onCreated={() => setShowCreate(false)} />}

            <AgentsTable agents={agents} onToggleActive={toggleActive} onSaveMarkup={saveMarkup} onDelete={setDeleteTarget} />

            <ConfirmDialog
                open={deleteTarget !== null}
                title="Remove Travel Agent?"
                message={`Permanently delete ${deleteTarget?.agency_name ?? ''}? They will lose API access immediately.`}
                confirmLabel="Delete Agent"
                onCancel={() => setDeleteTarget(null)}
                onConfirm={() => {
                    if (deleteTarget) router.delete(`/admin/agents/${deleteTarget.id}`, { onFinish: () => setDeleteTarget(null) });
                }}
            />
        </AppLayout>
    );
}
