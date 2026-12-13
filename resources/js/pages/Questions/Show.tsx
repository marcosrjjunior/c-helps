import { Form, Link, router } from '@inertiajs/react';
import { confirm } from '@ui-sdk/react/alert-dialog';
import { Textarea } from '@ui-sdk/react/textarea';

import FormField from '@/components/FormField';
import { ChevronDown, ChevronUp } from '@/components/Icons';
import TagList from '@/components/TagList';
import UserChip from '@/components/UserChip';
import AppLayout from '@/layouts/AppLayout';
import { buttonClass, cardClass, inputClass, quietButtonClass } from '@/lib/ui';
import type { Answer, Question } from '@/types';

interface Props {
    question: Question;
    canUpdate: boolean;
    editableAnswerIds: number[];
    votedAnswerIds: number[];
}

export default function Show({ question, canUpdate, editableAnswerIds, votedAnswerIds }: Props) {
    const answers = question.answers ?? [];

    async function deleteQuestion() {
        const yes = await confirm({
            title: 'Delete this question?',
            description: 'Its answers will be deleted too.',
            confirmLabel: 'Delete',
        });

        if (yes) {
            router.delete(`/questions/${question.id}`);
        }
    }

    return (
        <AppLayout title={question.title}>
            <article className={`${cardClass} p-6`}>
                <div className="flex items-start justify-between gap-4">
                    <h1 className="text-2xl font-semibold text-stone-900">{question.title}</h1>
                    {canUpdate && (
                        <div className="flex shrink-0 gap-1">
                            <Link href={`/questions/${question.id}/edit`} className={quietButtonClass}>
                                Edit
                            </Link>
                            <button
                                type="button"
                                onClick={deleteQuestion}
                                className={`${quietButtonClass} hover:text-red-700`}
                            >
                                Delete
                            </button>
                        </div>
                    )}
                </div>

                <p className="mt-4 text-[15px] leading-relaxed whitespace-pre-wrap text-stone-800">{question.text}</p>

                <div className="mt-6 flex flex-wrap items-center justify-between gap-3">
                    <TagList tags={question.tags ?? []} />
                    {question.user && <UserChip user={question.user} verb="asked" at={question.created_at} />}
                </div>
            </article>

            <h2 className="mt-10 mb-4 text-lg font-semibold text-stone-900">
                {answers.length === 0
                    ? 'No answers yet'
                    : `${answers.length} ${answers.length === 1 ? 'answer' : 'answers'}`}
            </h2>

            {answers.length > 0 && (
                <ul className={`${cardClass} divide-y divide-stone-100`}>
                    {answers.map((answer) => (
                        <AnswerItem
                            key={answer.id}
                            answer={answer}
                            editable={editableAnswerIds.includes(answer.id)}
                            voted={votedAnswerIds.includes(answer.id)}
                        />
                    ))}
                </ul>
            )}

            <Form
                action={`/questions/${question.id}/answers`}
                method="post"
                resetOnSuccess
                options={{ preserveScroll: true }}
                className={`${cardClass} mt-8 flex flex-col gap-4 p-6`}
            >
                {({ errors, processing }) => (
                    <>
                        <FormField name="text" label="Your answer" error={errors.text}>
                            <Textarea
                                rows={6}
                                placeholder="Share what you know…"
                                className={`${inputClass} leading-relaxed`}
                            />
                        </FormField>
                        <div>
                            <button type="submit" className={buttonClass} disabled={processing}>
                                Post your answer
                            </button>
                        </div>
                    </>
                )}
            </Form>
        </AppLayout>
    );
}

function AnswerItem({ answer, editable, voted }: { answer: Answer; editable: boolean; voted: boolean }) {
    const canVote = !editable && !voted;
    const voteHint = editable ? "You can't vote on your own answer" : voted ? 'You already voted' : undefined;

    function vote(direction: 'up' | 'down') {
        router.post(`/answers/${answer.id}/votes`, { direction }, { preserveScroll: true });
    }

    async function deleteAnswer() {
        const yes = await confirm({ title: 'Delete this answer?', confirmLabel: 'Delete' });

        if (yes) {
            router.delete(`/answers/${answer.id}`, { preserveScroll: true });
        }
    }

    return (
        <li className="flex gap-5 p-6">
            <div className="flex w-10 shrink-0 flex-col items-center gap-0.5" title={voteHint}>
                <button
                    type="button"
                    aria-label="Vote up"
                    disabled={!canVote}
                    onClick={() => vote('up')}
                    className="rounded-md p-1 text-stone-400 transition enabled:hover:bg-brand-50 enabled:hover:text-brand-700 disabled:opacity-40"
                >
                    <ChevronUp className="size-6" />
                </button>
                <span className="text-lg font-semibold text-stone-800 tabular-nums">{answer.points}</span>
                <button
                    type="button"
                    aria-label="Vote down"
                    disabled={!canVote}
                    onClick={() => vote('down')}
                    className="rounded-md p-1 text-stone-400 transition enabled:hover:bg-brand-50 enabled:hover:text-brand-700 disabled:opacity-40"
                >
                    <ChevronDown className="size-6" />
                </button>
            </div>

            <div className="flex min-w-0 flex-1 flex-col gap-4">
                <p className="text-[15px] leading-relaxed whitespace-pre-wrap text-stone-800">{answer.text}</p>
                <div className="flex flex-wrap items-center justify-between gap-2">
                    {editable ? (
                        <div className="flex gap-1">
                            <Link href={`/answers/${answer.id}/edit`} className={quietButtonClass}>
                                Edit
                            </Link>
                            <button
                                type="button"
                                onClick={deleteAnswer}
                                className={`${quietButtonClass} hover:text-red-700`}
                            >
                                Delete
                            </button>
                        </div>
                    ) : (
                        <span />
                    )}
                    {answer.user && <UserChip user={answer.user} verb="answered" at={answer.created_at} />}
                </div>
            </div>
        </li>
    );
}
