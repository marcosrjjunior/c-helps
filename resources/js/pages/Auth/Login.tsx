import { Head, usePage } from '@inertiajs/react';

import { GitHub } from '@/components/Icons';

export default function Login() {
    const { flash } = usePage();

    return (
        <>
            <Head title="Sign in · C-Helps" />
            <div className="flex min-h-screen items-center justify-center px-4">
                <div className="w-full max-w-sm text-center">
                    <h1 className="font-display text-6xl tracking-wide text-navy">C-Helps</h1>
                    <p className="mt-3 text-sm text-stone-500">Questions and answers for your team.</p>

                    {typeof flash.error === 'string' && (
                        <p
                            role="alert"
                            className="mt-6 rounded-lg bg-red-50 px-4 py-3 text-sm text-red-800 ring-1 ring-red-200"
                        >
                            {flash.error}
                        </p>
                    )}

                    <a
                        href="/auth/github/redirect"
                        className="mt-8 inline-flex w-full items-center justify-center gap-2 rounded-lg bg-stone-900 px-4 py-3 text-sm font-medium text-white shadow-sm transition hover:bg-stone-800"
                    >
                        <GitHub className="size-5" />
                        Sign in with GitHub
                    </a>
                </div>
            </div>
        </>
    );
}
