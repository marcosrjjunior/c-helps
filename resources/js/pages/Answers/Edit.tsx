import { Form, Link } from '@inertiajs/react';
import { Textarea } from '@ui-sdk/react/textarea';

import FormField from '@/components/FormField';
import AppLayout from '@/layouts/AppLayout';
import { buttonClass, cardClass, inputClass, secondaryButtonClass } from '@/lib/ui';
import type { Answer } from '@/types';

export default function Edit({ answer }: { answer: Answer }) {
    return (
        <AppLayout title="Edit answer">
            <h1 className="mb-1 text-xl font-semibold text-stone-900">Edit answer</h1>
            {answer.question && (
                <p className="mb-4 text-sm text-stone-500">
                    On{' '}
                    <Link
                        href={`/questions/${answer.question_id}`}
                        className="font-medium text-brand-700 hover:underline"
                    >
                        {answer.question.title}
                    </Link>
                </p>
            )}

            <Form action={`/answers/${answer.id}`} method="put" className={`${cardClass} flex flex-col gap-4 p-6`}>
                {({ errors, processing }) => (
                    <>
                        <FormField name="text" label="Answer" error={errors.text}>
                            <Textarea
                                defaultValue={answer.text}
                                rows={10}
                                className={`${inputClass} leading-relaxed`}
                                autoFocus
                            />
                        </FormField>
                        <div className="flex items-center gap-3">
                            <button type="submit" className={buttonClass} disabled={processing}>
                                Save changes
                            </button>
                            <Link href={`/questions/${answer.question_id}`} className={secondaryButtonClass}>
                                Cancel
                            </Link>
                        </div>
                    </>
                )}
            </Form>
        </AppLayout>
    );
}
