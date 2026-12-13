import QuestionForm from '@/components/QuestionForm';
import AppLayout from '@/layouts/AppLayout';
import type { Question } from '@/types';

export default function Edit({ question, tags }: { question: Question; tags: string[] }) {
    return (
        <AppLayout title="Edit question">
            <h1 className="mb-4 text-xl font-semibold text-stone-900">Edit question</h1>
            <QuestionForm
                action={`/questions/${question.id}`}
                method="put"
                tags={tags}
                question={question}
                submitLabel="Save changes"
            />
        </AppLayout>
    );
}
