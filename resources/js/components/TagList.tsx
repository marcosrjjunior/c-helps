import { Link } from '@inertiajs/react';

import type { Tag } from '@/types';

export default function TagList({ tags }: { tags: Tag[] }) {
    return (
        <ul className="flex flex-wrap gap-1.5">
            {tags.map((tag) => (
                <li key={tag.id}>
                    <Link
                        href={`/tags/${encodeURIComponent(tag.name)}`}
                        className="inline-block rounded-md bg-brand-50 px-2 py-0.5 text-xs font-medium text-brand-700 ring-1 ring-brand-100 transition hover:bg-brand-100"
                    >
                        {tag.name}
                    </Link>
                </li>
            ))}
        </ul>
    );
}
