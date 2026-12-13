import { Link } from '@inertiajs/react';

import TagList from '@/components/TagList';
import UserChip from '@/components/UserChip';
import type { Question } from '@/types';

export default function QuestionRow({ question }: { question: Question }) {
    const answers = question.answers_count ?? 0;

    return (
        <li className="flex gap-5 px-5 py-4">
            <dl className="flex w-32 shrink-0 gap-2 self-start text-center">
                <div className="flex-1 px-1 py-1.5">
                    <dd className="text-lg font-semibold text-stone-800 tabular-nums">
                        {question.answers_points ?? 0}
                    </dd>
                    <dt className="text-[11px] tracking-wide text-stone-500 uppercase">votes</dt>
                </div>
                <div
                    className={`flex-1 rounded-lg px-1 py-1.5 ${answers > 0 ? 'bg-brand-50 text-brand-700 ring-1 ring-brand-100' : 'text-stone-800'}`}
                >
                    <dd className="text-lg font-semibold tabular-nums">{answers}</dd>
                    <dt className="text-[11px] tracking-wide uppercase opacity-70">answers</dt>
                </div>
            </dl>

            <div className="flex min-w-0 flex-1 flex-col gap-2">
                <Link
                    href={`/questions/${question.id}`}
                    className="line-clamp-2 text-base font-semibold text-stone-900 hover:text-brand-700"
                >
                    {question.title}
                </Link>
                <div className="flex flex-wrap items-center justify-between gap-2">
                    <TagList tags={question.tags ?? []} />
                    {question.user && <UserChip user={question.user} verb="asked" at={question.created_at} />}
                </div>
            </div>
        </li>
    );
}
