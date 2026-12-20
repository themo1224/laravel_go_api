import { Form, Head } from '@inertiajs/react';

import PolicyAudit from '../../components/PolicyAudit';
import Admin from '../../layouts/Admin';
import { money, type Balance, type PolicyChange } from '../../types/admin';

interface Props {
    balances: Balance[];
    changes: PolicyChange[];
    canEdit: boolean;
}

export default function Balances({ balances, changes, canEdit }: Props) {
    return (
        <Admin title="Balances and limits">
            <Head title="Balances" />
            {balances.length === 0 ? (
                <p className="rounded-xl border border-[#d9d1c3] bg-white p-5 text-sm text-[#6b645b]">
                    No tenants are configured yet. Seed the disposable demo data to review balances.
                </p>
            ) : (
                <div className="overflow-x-auto rounded-xl border border-[#d9d1c3] bg-white">
                    <table className="w-full min-w-[48rem] text-left text-sm">
                        <caption className="sr-only">Tenant period balances</caption>
                        <thead className="bg-[#faf7f1]">
                            <tr>
                                <th scope="col" className="px-4 py-3 font-medium">
                                    Tenant
                                </th>
                                <th scope="col" className="px-4 py-3 font-medium">
                                    Period
                                </th>
                                <th scope="col" className="px-4 py-3 font-medium">
                                    Cap
                                </th>
                                <th scope="col" className="px-4 py-3 font-medium">
                                    Held
                                </th>
                                <th scope="col" className="px-4 py-3 font-medium">
                                    Spent
                                </th>
                                <th scope="col" className="px-4 py-3 font-medium">
                                    Available
                                </th>
                                {canEdit && (
                                    <th scope="col" className="px-4 py-3 font-medium">
                                        Set limit
                                    </th>
                                )}
                            </tr>
                        </thead>
                        <tbody>
                            {balances.map((row) => (
                                <tr key={`${row.tenant_id}-${row.period}`} className="border-t border-[#efe8dc]">
                                    <td className="px-4 py-3">{row.tenant_id}</td>
                                    <td className="px-4 py-3">{row.period}</td>
                                    <td className="px-4 py-3">{money(row.cap)}</td>
                                    <td className="px-4 py-3">{money(row.held)}</td>
                                    <td className="px-4 py-3">{money(row.spent)}</td>
                                    <td className="px-4 py-3">{money(row.available)}</td>
                                    {canEdit && (
                                        <td className="px-4 py-3">
                                            <Form
                                                action={`/admin/tenants/${row.tenant_id}/limit`}
                                                method="put"
                                                className="flex flex-wrap items-end gap-2"
                                            >
                                                {({ errors, processing }) => (
                                                    <>
                                                        <div className="flex flex-col gap-1">
                                                            <label
                                                                htmlFor={`limit-${row.tenant_id}-${row.period}`}
                                                                className="text-xs font-medium"
                                                            >
                                                                Limit for {row.tenant_id} (cents)
                                                            </label>
                                                            <input
                                                                id={`limit-${row.tenant_id}-${row.period}`}
                                                                name="limit_cents"
                                                                type="number"
                                                                min={0}
                                                                defaultValue={row.cap}
                                                                className="w-28 rounded-md border border-[#d9d1c3] px-2 py-1.5 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[#1c1915]"
                                                            />
                                                            {errors.limit_cents && (
                                                                <p role="alert" className="text-xs text-[#9b2c2c]">
                                                                    {errors.limit_cents}
                                                                </p>
                                                            )}
                                                        </div>
                                                        <button
                                                            type="submit"
                                                            disabled={processing}
                                                            className="rounded-md bg-[#1c1915] px-3 py-1.5 text-white focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[#1c1915] disabled:opacity-60"
                                                        >
                                                            Save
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
                <p className="text-sm text-[#6b645b]">
                    Readers can inspect balances. Only an admin can change a limit.
                </p>
            )}
            <PolicyAudit changes={changes} />
        </Admin>
    );
}
