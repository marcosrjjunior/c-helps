import { Link } from '@inertiajs/react';

import Pagination from '@/components/Pagination';
import QuestionRow from '@/components/QuestionRow';
import AppLayout from '@/layouts/AppLayout';
import { cardClass } from '@/lib/ui';
import type { Paginator, Question } from '@/types';

interface Props {
    questions: Paginator<Question>;
    filters?: { search: string };
    tag?: string;
}

export default function Index({ questions, filters, tag }: Props) {
    const search = filters?.search;
    const heading = tag ? `Tagged “${tag}”` : search ? `Results for “${search}”` : 'Latest questions';

    return (
        <AppLayout title={tag ?? search ?? 'Questions'}>
            <div className="mb-4 flex items-baseline justify-between gap-4">
                <h1 className="text-xl font-semibold text-stone-900">{heading}</h1>
                <span className="text-sm text-stone-500 tabular-nums">
                    {questions.total} {questions.total === 1 ? 'question' : 'questions'}
                </span>
            </div>

            {questions.data.length > 0 ? (
                <ul className={`${cardClass} divide-y divide-stone-100`}>
                    {questions.data.map((question) => (
                        <QuestionRow key={question.id} question={question} />
                    ))}
                </ul>
            ) : (
                <div className={`${cardClass} px-6 py-16 text-center`}>
                    <p className="text-stone-600">No questions here yet.</p>
                    <Link
                        href="/questions/create"
                        className="mt-2 inline-block text-sm font-medium text-brand-700 hover:underline"
                    >
                        Ask the first one
                    </Link>
                </div>
            )}

            <div className="mt-6">
                <Pagination paginator={questions} />
            </div>
        </AppLayout>
    );
}
