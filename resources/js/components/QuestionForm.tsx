import { Form, Link } from '@inertiajs/react';
import { Input } from '@ui-sdk/react/input';
import { Textarea } from '@ui-sdk/react/textarea';

import FormField from '@/components/FormField';
import TagPicker from '@/components/TagPicker';
import { buttonClass, cardClass, inputClass, secondaryButtonClass } from '@/lib/ui';
import type { Question } from '@/types';

export default function QuestionForm({
    action,
    method,
    tags,
    question,
    submitLabel,
}: {
    action: string;
    method: 'post' | 'put';
    tags: string[];
    question?: Question;
    submitLabel: string;
}) {
    return (
        <Form action={action} method={method} className={`${cardClass} flex flex-col gap-6 p-6`}>
            {({ errors, processing }) => (
                <>
                    <FormField
                        name="title"
                        label="Title"
                        description="Be specific, as if you were asking a teammate."
                        error={errors.title}
                    >
                        <Input
                            defaultValue={question?.title}
                            placeholder="How do I…?"
                            className={inputClass}
                            autoFocus
                        />
                    </FormField>

                    <FormField name="text" label="Details" error={errors.text}>
                        <Textarea
                            defaultValue={question?.text}
                            rows={10}
                            placeholder="What did you try? What happened?"
                            className={`${inputClass} font-mono leading-relaxed`}
                        />
                    </FormField>

                    <FormField
                        name="tags[]"
                        label="Tags"
                        description="Up to 5 tags. Pick existing ones or create new."
                        error={tagError(errors)}
                    >
                        <TagPicker available={tags} initial={question?.tags?.map((tag) => tag.name)} />
                    </FormField>

                    <div className="flex items-center gap-3">
                        <button type="submit" className={buttonClass} disabled={processing}>
                            {submitLabel}
                        </button>
                        <Link href={question ? `/questions/${question.id}` : '/'} className={secondaryButtonClass}>
                            Cancel
                        </Link>
                    </div>
                </>
            )}
        </Form>
    );
}

function tagError(errors: Record<string, string>) {
    return errors.tags ?? Object.entries(errors).find(([key]) => key.startsWith('tags.'))?.[1];
}
