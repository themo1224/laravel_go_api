import { Form, Head } from '@inertiajs/react';

export default function Login() {
    return (
        <>
            <Head title="Sign in" />
            <div className="flex min-h-screen items-center justify-center bg-[#f4f1ea] px-4 text-[#1c1915]">
                <main className="w-full max-w-md rounded-xl border border-[#d9d1c3] bg-white p-8 shadow-sm">
                    <p className="font-serif text-3xl">Callcap</p>
                    <h1 className="mt-2 text-lg font-medium">Reviewer sign in</h1>
                    <p className="mt-2 text-sm text-[#6b645b]">
                        Paste the operator token issued during local demo setup. The token is stored as a verifier and
                        is not shown again.
                    </p>
                    <Form action="/login" method="post" className="mt-6 flex flex-col gap-4">
                        {({ errors, processing }) => (
                            <>
                                <div className="flex flex-col gap-2">
                                    <label htmlFor="token" className="text-sm font-medium">
                                        Operator token
                                    </label>
                                    <input
                                        id="token"
                                        name="token"
                                        type="password"
                                        autoComplete="off"
                                        required
                                        className="rounded-md border border-[#d9d1c3] px-3 py-2 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[#1c1915]"
                                    />
                                    {errors.token && (
                                        <p role="alert" className="text-sm text-[#9b2c2c]">
                                            {errors.token}
                                        </p>
                                    )}
                                </div>
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-md bg-[#1c1915] px-4 py-2 text-white focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[#1c1915] disabled:opacity-60"
                                >
                                    Sign in
                                </button>
                            </>
                        )}
                    </Form>
                </main>
            </div>
        </>
    );
}
