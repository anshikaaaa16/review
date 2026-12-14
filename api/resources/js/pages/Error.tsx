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
            <Head title={`${error.status} Error`} />
            <div className="flex min-h-screen flex-col items-center justify-center bg-stone-50 px-6 text-stone-900">
                <div className="w-full max-w-md rounded-2xl border border-stone-200 bg-white p-8 text-center shadow-sm">
                    <p className="text-sm font-semibold tracking-wider text-rose-600 uppercase">Error {error.status}</p>
                    <h1 className="mt-2 text-2xl font-semibold text-stone-900">{error.message}</h1>
                    <p className="mt-2 text-sm text-stone-600">
                        You may not have permission for this page, or the resource does not exist.
                    </p>
                    <div className="mt-6 flex items-center justify-center gap-3">
                        <Link
                            href="/"
                            className="rounded-lg border border-stone-300 bg-white px-4 py-2 text-sm font-medium text-stone-700 hover:bg-stone-100"
                        >
                            Home
                        </Link>
                        <Link
                            href="/login"
                            className="rounded-lg bg-slate-900 px-4 py-2 text-sm font-medium text-white hover:bg-slate-800"
                        >
                            Sign in
                        </Link>
                    </div>
                </div>
            </div>
        </>
    );
}
