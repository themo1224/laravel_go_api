import { Link } from '@inertiajs/react';

import type { PageLink } from '../types/admin';

export default function Pagination({ links, label }: { links: PageLink[]; label: string }) {
    if (links.length <= 3) {
        return null;
    }

    return (
        <nav aria-label={label} className="flex flex-wrap gap-2">
            {links.map((link, index) =>
                link.url ? (
                    <Link
                        key={`${link.label}-${index}`}
                        href={link.url}
                        aria-current={link.active ? 'page' : undefined}
                        className={`rounded-md border px-3 py-1.5 text-sm focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[#1c1915] ${
                            link.active ? 'border-[#1c1915] bg-[#1c1915] text-white' : 'border-[#d9d1c3] bg-white'
                        }`}
                        dangerouslySetInnerHTML={{ __html: link.label }}
                    />
                ) : (
                    <span
                        key={`${link.label}-${index}`}
                        className="px-2 py-1.5 text-sm text-[#6b645b]"
                        dangerouslySetInnerHTML={{ __html: link.label }}
                    />
                ),
            )}
        </nav>
    );
}
