import { Form, Head } from '@inertiajs/react';

import PolicyAudit from '../../components/PolicyAudit';
import Admin from '../../layouts/Admin';
import type { Agent, PolicyChange } from '../../types/admin';

interface Props {
    agents: Agent[];
    changes: PolicyChange[];
    canEdit: boolean;
}

export default function Grants({ agents, changes, canEdit }: Props) {
    return (
        <Admin title="Agent grants">
            <Head title="Grants" />
            {agents.length === 0 ? (
                <p className="rounded-xl border border-[#d9d1c3] bg-white p-5 text-sm text-[#6b645b]">
                    No agents are registered yet.
                </p>
            ) : (
                <div className="overflow-x-auto rounded-xl border border-[#d9d1c3] bg-white">
                    <table className="w-full min-w-[36rem] text-left text-sm">
                        <caption className="sr-only">Agent tool grants</caption>
                        <thead className="bg-[#faf7f1]">
                            <tr>
                                <th scope="col" className="px-4 py-3 font-medium">
                                    Agent
                                </th>
                                <th scope="col" className="px-4 py-3 font-medium">
                                    Tenant
                                </th>
                                <th scope="col" className="px-4 py-3 font-medium">
                                    enrich_contact
                                </th>
                                {canEdit && (
                                    <th scope="col" className="px-4 py-3 font-medium">
                                        Change grant
                                    </th>
                                )}
                            </tr>
                        </thead>
                        <tbody>
                            {agents.map((agent) => (
                                <tr key={agent.agent_id} className="border-t border-[#efe8dc]">
                                    <td className="px-4 py-3">{agent.agent_id}</td>
                                    <td className="px-4 py-3">{agent.tenant_id}</td>
                                    <td className="px-4 py-3">{agent.granted ? 'Granted' : 'Revoked'}</td>
                                    {canEdit && (
                                        <td className="px-4 py-3">
                                            <Form action="/admin/grants" method="put">
                                                {({ processing }) => (
                                                    <>
                                                        <input type="hidden" name="agent_id" value={agent.agent_id} />
                                                        <input type="hidden" name="tool" value="enrich_contact" />
                                                        <input
                                                            type="hidden"
                                                            name="granted"
                                                            value={agent.granted ? 'false' : 'true'}
                                                        />
                                                        <button
                                                            type="submit"
                                                            disabled={processing}
                                                            className="rounded-md border border-[#1c1915] px-3 py-1.5 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[#1c1915] disabled:opacity-60"
                                                        >
                                                            {agent.granted ? 'Revoke grant' : 'Restore grant'}
                                                        </button>
                                                    </>
                                                )}
                                            </Form>
                                        </td>
                                    )}
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
            {!canEdit && (
                <p className="text-sm text-[#6b645b]">Readers can inspect grants. Only an admin can change them.</p>
            )}
            <PolicyAudit changes={changes} />
        </Admin>
    );
}
