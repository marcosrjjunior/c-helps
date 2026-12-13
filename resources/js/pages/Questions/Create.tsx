import QuestionForm from '@/components/QuestionForm';
import AppLayout from '@/layouts/AppLayout';

export default function Create({ tags }: { tags: string[] }) {
  return (
    <AppLayout title="Ask a question">
      <h1 className="mb-4 text-xl font-semibold text-stone-900">
        Ask a question
      </h1>
      <QuestionForm
        action="/questions"
        method="post"
        tags={tags}
        submitLabel="Post your question"
      />
    </AppLayout>
  );
}
