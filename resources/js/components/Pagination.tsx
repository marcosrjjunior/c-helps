import { Link } from '@inertiajs/react';
import {
    Pagination as PaginationRoot,
    PaginationEllipsis,
    PaginationItem,
    PaginationLink,
    PaginationList,
    PaginationNext,
    PaginationPrevious,
} from '@ui-sdk/react/pagination';

import type { Paginator } from '@/types';

const pageClass =
    'inline-flex h-8 min-w-8 items-center justify-center rounded-md px-2 text-sm text-stone-600 transition hover:bg-stone-100 data-current:bg-brand-600 data-current:font-semibold data-current:text-white data-disabled:pointer-events-none data-disabled:opacity-40';

export default function Pagination<T>({ paginator }: { paginator: Paginator<T> }) {
    if (paginator.last_page <= 1) {
        return null;
    }

    function pageHref(page: number) {
        const url = new URL(paginator.first_page_url);
        url.searchParams.set('page', String(page));

        return url.pathname + url.search;
    }

    return (
        <PaginationRoot
            aria-label="Pagination"
            page={paginator.current_page}
            pageCount={paginator.last_page}
            getHref={pageHref}
        >
            <PaginationList className="flex items-center justify-center gap-1">
                {({ items }) => (
                    <>
                        <PaginationItem>
                            <PaginationPrevious className={pageClass} render={<Link />}>
                                Previous
                            </PaginationPrevious>
                        </PaginationItem>
                        {items.map((item) => (
                            <PaginationItem key={item}>
                                {typeof item === 'number' ? (
                                    <PaginationLink page={item} className={pageClass} render={<Link />} />
                                ) : (
                                    <PaginationEllipsis className="px-1 text-stone-400" />
                                )}
                            </PaginationItem>
                        ))}
                        <PaginationItem>
                            <PaginationNext className={pageClass} render={<Link />}>
                                Next
                            </PaginationNext>
                        </PaginationItem>
                    </>
                )}
            </PaginationList>
        </PaginationRoot>
    );
}
