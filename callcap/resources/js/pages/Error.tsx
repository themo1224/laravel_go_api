import { Head, Link } from '@inertiajs/react';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

export default function Error({ error }: Props) {
    return (
        <>
            <Head title={`${error.status}`} />
            <div className="flex min-h-screen items-center justify-center bg-[#f4f1ea] px-6 text-[#1c1915]">
                <main className="flex max-w-lg flex-col gap-4 rounded-xl border border-[#d9d1c3] bg-white p-8">
                    <p className="font-serif text-3xl">{error.status}</p>
                    <p>{error.message}</p>
                    <Link
                        href="/admin"
                        className="w-fit rounded-md bg-[#1c1915] px-4 py-2 text-sm text-white focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[#1c1915]"
                    >
                        Back to admin
                    </Link>
                </main>
            </div>
        </>
    );
}
