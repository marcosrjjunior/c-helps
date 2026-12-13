import { Link } from '@inertiajs/react';
import { Tabs, TabsList, TabsPanel, TabsTab } from '@ui-sdk/react/tabs';
import type { ReactNode } from 'react';

import UserAvatar from '@/components/UserAvatar';
import AppLayout from '@/layouts/AppLayout';
import { timeAgo } from '@/lib/time';
import { cardClass } from '@/lib/ui';
import type { User } from '@/types';

const tabClass =
    'border-b-2 border-transparent px-1 pb-2 text-sm font-medium text-stone-500 transition hover:text-stone-800 data-selected:border-brand-600 data-selected:text-brand-700';

export default function Show({ user }: { user: User }) {
    const questions = user.questions ?? [];
    const answers = user.answers ?? [];

    return (
        <AppLayout title={user.nickname}>
            <div className="grid gap-8 md:grid-cols-[14rem_1fr]">
                <aside className={`${cardClass} flex flex-col items-center gap-3 self-start p-6 text-center`}>
                    <UserAvatar user={user} size="lg" />
                    <div>
                        <h1 className="text-lg font-semibold text-stone-900">{user.name}</h1>
                        <p className="text-sm text-stone-500">@{user.nickname}</p>
                    </div>
                    <dl className="mt-2 grid w-full grid-cols-3 gap-2 border-t border-stone-100 pt-4">
                        <Stat label="Points" value={user.points} />
                        <Stat label="Questions" value={user.questions_count ?? 0} />
                        <Stat label="Answers" value={user.answers_count ?? 0} />
                    </dl>
                    <p className="text-xs text-stone-400">Joined {timeAgo(user.created_at)}</p>
                </aside>

                <Tabs defaultValue="questions">
                    <TabsList aria-label="Activity" className="mb-4 flex gap-6 border-b border-stone-200">
                        <TabsTab value="questions" className={tabClass}>
                            Questions
                        </TabsTab>
                        <TabsTab value="answers" className={tabClass}>
                            Answers
                        </TabsTab>
                    </TabsList>
                    <TabsPanel value="questions">
                        <ActivityList empty="No questions yet.">
                            {questions.map((question) => (
                                <ActivityRow
                                    key={question.id}
                                    href={`/questions/${question.id}`}
                                    title={question.title}
                                    count={question.answers_count ?? 0}
                                    at={question.created_at}
                                />
                            ))}
                        </ActivityList>
                    </TabsPanel>
                    <TabsPanel value="answers">
                        <ActivityList empty="No answers yet.">
                            {answers.map((answer) => (
                                <ActivityRow
                                    key={answer.id}
                                    href={`/questions/${answer.question_id}`}
                                    title={answer.question?.title ?? 'Question'}
                                    count={answer.points}
                                    at={answer.created_at}
                                />
                            ))}
                        </ActivityList>
                    </TabsPanel>
                </Tabs>
            </div>
        </AppLayout>
    );
}

function Stat({ label, value }: { label: string; value: number }) {
    return (
        <div>
            <dd className="text-lg font-semibold text-stone-900 tabular-nums">{value}</dd>
            <dt className="text-[11px] text-stone-500">{label}</dt>
        </div>
    );
}

function ActivityList({ empty, children }: { empty: string; children: ReactNode[] }) {
    if (children.length === 0) {
        return <p className={`${cardClass} px-6 py-10 text-center text-sm text-stone-500`}>{empty}</p>;
    }

    return <ul className={`${cardClass} divide-y divide-stone-100`}>{children}</ul>;
}

function ActivityRow({ href, title, count, at }: { href: string; title: string; count: number; at: string }) {
    return (
        <li className="flex items-center gap-4 px-5 py-3">
            <span className="w-8 shrink-0 rounded-md bg-stone-100 py-0.5 text-center text-sm font-semibold text-stone-700 tabular-nums">
                {count}
            </span>
            <Link
                href={href}
                className="min-w-0 flex-1 truncate text-sm font-medium text-stone-800 hover:text-brand-700"
            >
                {title}
            </Link>
            <span className="shrink-0 text-xs text-stone-400">{timeAgo(at)}</span>
        </li>
    );
}
