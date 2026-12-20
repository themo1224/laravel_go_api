import { utc, type PolicyChange } from '../types/admin';

export default function PolicyAudit({ changes }: { changes: PolicyChange[] }) {
    return (
        <section aria-labelledby="policy-audit" className="rounded-xl border border-[#d9d1c3] bg-white p-5">
            <h2 id="policy-audit" className="mb-3 text-lg font-medium">
                Policy changes
            </h2>
            {changes.length === 0 ? (
                <p className="text-sm text-[#6b645b]">No grant or limit changes have been recorded yet.</p>
            ) : (
                <div className="overflow-x-auto">
                    <table className="w-full min-w-[40rem] text-left text-sm">
                        <caption className="sr-only">Recent grant and limit changes</caption>
                        <thead>
                            <tr className="border-b border-[#d9d1c3]">
                                <th scope="col" className="py-2 pr-3 font-medium">
                                    When (UTC)
                                </th>
                                <th scope="col" className="py-2 pr-3 font-medium">
                                    Actor
                                </th>
                                <th scope="col" className="py-2 pr-3 font-medium">
                                    Change
                                </th>
                                <th scope="col" className="py-2 pr-3 font-medium">
                                    Target
                                </th>
                                <th scope="col" className="py-2 font-medium">
                                    Previous → next
                                </th>
                            </tr>
                        </thead>
                        <tbody>
                            {changes.map((change, index) => (
                                <tr key={`${change.created_at}-${index}`} className="border-b border-[#efe8dc]">
                                    <td className="py-2 pr-3 whitespace-nowrap">{utc(change.created_at)}</td>
                                    <td className="py-2 pr-3">{change.actor}</td>
                                    <td className="py-2 pr-3">{change.kind}</td>
                                    <td className="py-2 pr-3">{change.target}</td>
                                    <td className="py-2">
                                        {change.previous} → {change.next}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
        </section>
    );
}
