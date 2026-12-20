import { Head, Link } from '@inertiajs/react';

import Admin from '../../../layouts/Admin';
import { money, utc, type ExecutionDetail } from '../../../types/admin';

interface Props {
    execution: ExecutionDetail;
    receipt: { status: string; charged_cents: number } | null;
    lookupError: string | null;
    nextAction: string | null;
}

export default function Show({ execution, receipt, lookupError, nextAction }: Props) {
    return (
        <Admin title={`Execution ${execution.id}`}>
            <Head title={execution.id} />
            <p>
                <Link
                    href="/admin/executions"
                    className="text-sm underline underline-offset-2 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[#1c1915]"
                >
                    Back to ledger
                </Link>
            </p>
            <section
                aria-labelledby="decision"
                className="grid gap-4 rounded-xl border border-[#d9d1c3] bg-white p-5 md:grid-cols-2"
            >
                <h2 id="decision" className="sr-only">
                    Decision
                </h2>
                <dl className="grid grid-cols-[8rem_1fr] gap-y-2 text-sm">
                    <dt className="text-[#6b645b]">Tenant</dt>
                    <dd>{execution.tenant_id}</dd>
                    <dt className="text-[#6b645b]">Agent</dt>
                    <dd>{execution.agent_id}</dd>
                    <dt className="text-[#6b645b]">Tool</dt>
                    <dd>{execution.tool}</dd>
                    <dt className="text-[#6b645b]">Period</dt>
                    <dd>{execution.period}</dd>
                    <dt className="text-[#6b645b]">When (UTC)</dt>
                    <dd>{utc(execution.created_at)}</dd>
                    <dt className="text-[#6b645b]">Decision</dt>
                    <dd>
                        {execution.status} ({execution.reason})
                    </dd>
                    <dt className="text-[#6b645b]">Original price</dt>
                    <dd>{money(execution.price)}</dd>
                </dl>
            </section>
            <section aria-labelledby="movements" className="rounded-xl border border-[#d9d1c3] bg-white p-5">
                <h2 id="movements" className="mb-3 text-lg font-medium">
                    Hold and settlement
                </h2>
                {execution.ledger.length === 0 ? (
                    <p className="text-sm text-[#6b645b]">No ledger movements were recorded for this execution.</p>
                ) : (
                    <table className="w-full text-left text-sm">
                        <caption className="sr-only">Ledger movements for this execution</caption>
                        <thead>
                            <tr className="border-b border-[#d9d1c3]">
                                <th scope="col" className="py-2 pr-3 font-medium">
                                    Event
                                </th>
                                <th scope="col" className="py-2 pr-3 font-medium">
                                    Held delta
                                </th>
                                <th scope="col" className="py-2 pr-3 font-medium">
                                    Spent delta
                                </th>
                                <th scope="col" className="py-2 font-medium">
                                    When (UTC)
                                </th>
                            </tr>
                        </thead>
                        <tbody>
                            {execution.ledger.map((row) => (
                                <tr key={row.event} className="border-b border-[#efe8dc]">
                                    <td className="py-2 pr-3">{row.event}</td>
                                    <td className="py-2 pr-3">{row.held_delta}</td>
                                    <td className="py-2 pr-3">{row.spent_delta}</td>
                                    <td className="py-2">{utc(row.created_at)}</td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                )}
            </section>
            {execution.status === 'held' && (
                <section aria-labelledby="next-action" className="rounded-xl border border-[#c4a574] bg-[#fff8ea] p-5">
                    <h2 id="next-action" className="text-lg font-medium">
                        Next action
                    </h2>
                    <p className="mt-2 text-sm">{nextAction}</p>
                    {receipt ? (
                        <p className="mt-2 text-sm">
                            Receipt status: {receipt.status}. Charged {money(receipt.charged_cents)}.
                        </p>
                    ) : (
                        <p className="mt-2 text-sm">Receipt lookup: {lookupError ?? 'no receipt yet'}.</p>
                    )}
                    <p className="mt-2 text-sm">Follow the stuck-hold procedure. The browser never releases a hold.</p>
                </section>
            )}
        </Admin>
    );
}
