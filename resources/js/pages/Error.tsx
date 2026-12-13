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
            <Head title={`${error.status} · C-Helps`} />
            <div className="flex min-h-screen flex-col items-center justify-center gap-4 px-6 text-center">
                <p className="font-serif text-6xl text-brand-900">{error.status}</p>
                <p className="text-sm text-stone-600">{error.message}</p>
                <Link href="/" className="text-sm font-medium text-brand-700 hover:underline">
                    Back to questions
                </Link>
            </div>
        </>
    );
}
