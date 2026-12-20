import { Form, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import type { SharedProps } from '../types/admin';

const nav = [
    { href: '/admin', label: 'Balances' },
    { href: '/admin/grants', label: 'Grants' },
    { href: '/admin/executions', label: 'Executions' },
];

export default function Admin({ title, children }: { title: string; children: ReactNode }) {
    const page = usePage<SharedProps>();
    const operator = page.props.operator;
    const toast = typeof page.flash.toast === 'string' ? page.flash.toast : null;
    const path = page.url.split('?')[0];

    return (
        <div className="min-h-screen bg-[#f4f1ea] text-[#1c1915]">
            <a
                href="#content"
                className="sr-only focus:not-sr-only focus:absolute focus:top-3 focus:left-3 focus:z-50 focus:rounded-md focus:bg-white focus:px-3 focus:py-2"
            >
                Skip to content
            </a>
            <header className="border-b border-[#d9d1c3] bg-[#1c1915] text-[#f4f1ea]">
                <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-4 px-4 py-4">
                    <div>
                        <p className="font-serif text-2xl tracking-tight">Callcap</p>
                        <p className="text-sm text-[#d9d1c3]">Tenant spend lock</p>
                    </div>
                    <nav aria-label="Admin" className="flex flex-wrap items-center gap-2">
                        {nav.map((item) => {
                            const current =
                                path === item.href || (item.href !== '/admin' && path.startsWith(item.href));
                            return (
                                <Link
                                    key={item.href}
                                    href={item.href}
                                    aria-current={current ? 'page' : undefined}
                                    className={`rounded-md px-3 py-2 text-sm focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[#f4f1ea] ${
                                        current ? 'bg-[#f4f1ea] text-[#1c1915]' : 'text-[#f4f1ea] hover:bg-white/10'
                                    }`}
                                >
                                    {item.label}
                                </Link>
                            );
                        })}
                    </nav>
                    <div className="flex items-center gap-3 text-sm">
                        <p>
                            Signed in as <span className="font-medium">{operator?.id}</span> ({operator?.role})
                        </p>
                        <Form action="/logout" method="post">
                            <button
                                type="submit"
                                className="rounded-md border border-[#f4f1ea] px-3 py-1.5 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[#f4f1ea]"
                            >
                                Sign out
                            </button>
                        </Form>
                    </div>
                </div>
            </header>
            <main id="content" className="mx-auto flex max-w-6xl flex-col gap-6 px-4 py-8">
                <h1 className="font-serif text-3xl">{title}</h1>
                {toast && (
                    <p role="status" className="rounded-md border border-[#b7c7a3] bg-[#eef5e6] px-4 py-3 text-sm">
                        {toast}
                    </p>
                )}
                {children}
            </main>
        </div>
    );
}
