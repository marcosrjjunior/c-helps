import { Form, Head, Link, router, usePage } from '@inertiajs/react';
import { Input } from '@ui-sdk/react/input';
import { Menu, MenuContent, MenuItem, MenuSeparator, MenuTrigger } from '@ui-sdk/react/menu';
import { OverlayHost } from '@ui-sdk/react/overlays';
import type { ReactNode } from 'react';

import { Search } from '@/components/Icons';
import UserAvatar from '@/components/UserAvatar';
import { buttonClass } from '@/lib/ui';
import type { SharedProps } from '@/types';

export default function AppLayout({ title, children }: { title: string; children: ReactNode }) {
    const { props, flash, url } = usePage<SharedProps>();
    const user = props.auth.user;
    const search = new URLSearchParams(url.split('?')[1] ?? '').get('search') ?? '';

    return (
        <>
            <Head title={`${title} · ${props.name}`} />
            <header className="sticky top-0 z-10 border-b border-stone-200 bg-white/90 backdrop-blur">
                <div className="mx-auto flex h-16 max-w-5xl items-center gap-4 px-4">
                    <Link href="/" className="font-serif text-2xl text-brand-900">
                        C-Helps
                    </Link>

                    <Form action="/" method="get" className="relative ml-auto hidden w-full max-w-xs sm:block">
                        <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-stone-400" />
                        <Input
                            type="search"
                            name="search"
                            defaultValue={search}
                            placeholder="Search questions…"
                            aria-label="Search questions"
                            className="w-full rounded-lg border border-stone-200 bg-stone-50 py-2 pr-3 pl-9 text-sm outline-none focus:border-brand-500 focus:bg-white focus:ring-2 focus:ring-brand-100"
                        />
                    </Form>

                    <Link href="/questions/create" className={`${buttonClass} ml-auto sm:ml-0`}>
                        Ask question
                    </Link>

                    {user && (
                        <Menu
                            onAction={(value) =>
                                value === 'logout' ? router.post('/logout') : router.visit(`/users/${user.id}`)
                            }
                        >
                            <MenuTrigger
                                aria-label="Account"
                                className="flex items-center gap-2 rounded-full p-0.5 pr-3 ring-1 ring-stone-200 transition hover:bg-stone-50"
                            >
                                <UserAvatar user={user} />
                                <span className="text-sm font-semibold text-stone-700 tabular-nums">{user.points}</span>
                            </MenuTrigger>
                            <MenuContent className="min-w-44">
                                <div className="px-2 py-1.5 text-xs text-stone-500">
                                    Signed in as <strong className="text-stone-800">{user.nickname}</strong>
                                </div>
                                <MenuSeparator />
                                <MenuItem value="profile">Your profile</MenuItem>
                                <MenuItem value="logout">Log out</MenuItem>
                            </MenuContent>
                        </Menu>
                    )}
                </div>
            </header>

            <main className="mx-auto max-w-5xl px-4 py-8">
                <FlashMessage flash={flash} />
                {children}
            </main>

            <footer className="mx-auto max-w-5xl px-4 pb-10 text-xs text-stone-400">
                <a href="https://github.com/marcosrjjunior/c-helps" className="hover:text-stone-600">
                    c-helps on GitHub
                </a>
            </footer>

            <OverlayHost />
        </>
    );
}

function FlashMessage({ flash }: { flash: Record<string, unknown> }) {
    if (typeof flash.success === 'string') {
        return (
            <div
                role="status"
                className="mb-6 rounded-lg bg-emerald-50 px-4 py-3 text-sm text-emerald-800 ring-1 ring-emerald-200"
            >
                {flash.success}
            </div>
        );
    }

    if (typeof flash.error === 'string') {
        return (
            <div role="alert" className="mb-6 rounded-lg bg-red-50 px-4 py-3 text-sm text-red-800 ring-1 ring-red-200">
                {flash.error}
            </div>
        );
    }

    return null;
}
