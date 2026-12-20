import { Form, Head, Link } from '@inertiajs/react';

import Pagination from '../../../components/Pagination';
import Admin from '../../../layouts/Admin';
import { money, utc, type ExecutionRow, type Paginator } from '../../../types/admin';

interface Props {
    executions: Paginator<ExecutionRow>;
    filters: {
        tenant: string;
        status: string;
        id: string;
    };
}

export default function Index({ executions, filters }: Props) {
    return (
        <Admin title="Execution history">
            <Head title="Executions" />
            <Form
                action="/admin/executions"
                method="get"
                className="grid gap-3 rounded-xl border border-[#d9d1c3] bg-white p-5 md:grid-cols-4"
            >
                {() => (
                    <>
                        <div className="flex flex-col gap-1">
                            <label htmlFor="tenant" className="text-sm font-medium">
                                Tenant
                            </label>
                            <input
                                id="tenant"
                                name="tenant"
                                defaultValue={filters.tenant}
                                className="rounded-md border border-[#d9d1c3] px-3 py-2 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[#1c1915]"
                            />
                        </div>
                        <div className="flex flex-col gap-1">
                            <label htmlFor="status" className="text-sm font-medium">
                                Outcome
                            </label>
                            <select
                                id="status"
                                name="status"
                                defaultValue={filters.status}
                                className="rounded-md border border-[#d9d1c3] px-3 py-2 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[#1c1915]"
                            >
                                <option value="">Any outcome</option>
                                <option value="held">Held</option>
                                <option value="succeeded">Succeeded</option>
                                <option value="rejected">Rejected</option>
                                <option value="budget_exceeded">Budget exceeded</option>
                            </select>
                        </div>
                        <div className="flex flex-col gap-1">
                            <label htmlFor="id" className="text-sm font-medium">
                                Execution ID
                            </label>
                            <input
                                id="id"
                                name="id"
                                defaultValue={filters.id}
                                className="rounded-md border border-[#d9d1c3] px-3 py-2 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[#1c1915]"
                            />
                        </div>
                        <div className="flex items-end">
                            <button
                                type="submit"
                                className="rounded-md bg-[#1c1915] px-4 py-2 text-white focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[#1c1915]"
                            >
                                Filter ledger
                            </button>
                        </div>
                    </>
                )}
            </Form>
            {executions.data.length === 0 ? (
                <p className="rounded-xl border border-[#d9d1c3] bg-white p-5 text-sm text-[#6b645b]">
                    No executions match these filters.
                </p>
            ) : (
                <div className="overflow-x-auto rounded-xl border border-[#d9d1c3] bg-white">
                    <table className="w-full min-w-[48rem] text-left text-sm">
                        <caption className="sr-only">Paginated execution ledger</caption>
                        <thead className="bg-[#faf7f1]">
                            <tr>
                                <th scope="col" className="px-4 py-3 font-medium">
                                    Execution
                                </th>
                                <th scope="col" className="px-4 py-3 font-medium">
                                    Tenant
                                </th>
                                <th scope="col" className="px-4 py-3 font-medium">
                                    Agent
                                </th>
                                <th scope="col" className="px-4 py-3 font-medium">
                                    Outcome
                                </th>
                                <th scope="col" className="px-4 py-3 font-medium">
                                    Price
                                </th>
                                <th scope="col" className="px-4 py-3 font-medium">
                                    When (UTC)
                                </th>
                            </tr>
                        </thead>
                        <tbody>
                            {executions.data.map((row) => (
                                <tr key={row.id} className="border-t border-[#efe8dc]">
                                    <td className="px-4 py-3">
                                        <Link
                                            href={`/admin/executions/${row.id}`}
                                            className="underline underline-offset-2 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[#1c1915]"
                                        >
                                            {row.id}
                                        </Link>
                                    </td>
                                    <td className="px-4 py-3">{row.tenant_id}</td>
                                    <td className="px-4 py-3">{row.agent_id}</td>
                                    <td className="px-4 py-3">{row.status}</td>
                                    <td className="px-4 py-3">{money(row.price)}</td>
                                    <td className="px-4 py-3 whitespace-nowrap">{utc(row.created_at)}</td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
            <Pagination links={executions.links} label="Execution pages" />
        </Admin>
    );
}
