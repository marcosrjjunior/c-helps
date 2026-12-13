import { Form, Head, Link, router, usePage } from '@inertiajs/react';
import { Input } from '@ui-sdk/react/input';
import { Menu, MenuContent, MenuItem, MenuSeparator, MenuTrigger } from '@ui-sdk/react/menu';
import { OverlayHost } from '@ui-sdk/react/overlays';
import type { ReactNode } from 'react';

import { Search } from '@/components/Icons';
import UserAvatar from '@/components/UserAvatar';
import type { SharedProps } from '@/types';

export default function AppLayout({ title, children }: { title: string; children: ReactNode }) {
    const { props, flash, url } = usePage<SharedProps>();
    const user = props.auth.user;
    const search = new URLSearchParams(url.split('?')[1] ?? '').get('search') ?? '';

    return (
        <>
            <Head title={`${title} · ${props.name}`} />
            <header className="sticky top-0 z-20 bg-navy">
                <div className="mx-auto flex h-14 max-w-5xl items-center gap-4 px-4 pr-20">
                    <Link
                        href="/questions/create"
                        className="font-display text-sm tracking-[0.08em] text-[#ccccdd] uppercase transition hover:text-white"
                    >
                        Ask question
                    </Link>

                    <Form action="/" method="get" className="relative ml-auto hidden w-full max-w-xs sm:block">
                        <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-stone-400" />
                        <Input
                            type="search"
                            name="search"
                            defaultValue={search}
                            placeholder="Search"
                            aria-label="Search questions"
                            className="w-full rounded-md border-0 bg-white py-1.5 pr-3 pl-9 text-sm outline-none focus:ring-2 focus:ring-brand-100"
                        />
                    </Form>

                    {user && (
                        <Menu
                            onAction={(value) =>
                                value === 'logout' ? router.post('/logout') : router.visit(`/users/${user.id}`)
                            }
                        >
                            <MenuTrigger
                                aria-label="Account"
                                className="ml-auto flex h-auto items-center gap-2 rounded-md border-0 bg-transparent p-1 pr-2 transition hover:bg-navy-deep sm:ml-0"
                            >
                                <UserAvatar user={user} />
                                <span className="text-xs text-[#ccccdd] tabular-nums">{user.points}</span>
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

            <div className="bg-navy-deep">
                <div className="mx-auto grid max-w-5xl items-center gap-6 px-4 py-10 md:grid-cols-[7fr_5fr]">
                    <Link href="/" className="font-display text-6xl leading-none text-[#fefeff] sm:text-7xl">
                        {props.name}
                    </Link>
                    <div className="flex min-h-28 items-center justify-center rounded-md border border-[#000022] bg-navy px-6 py-6 text-center">
                        <p className="font-display text-4xl text-[#efefff]">{props.company || 'Your Company'}</p>
                    </div>
                </div>
            </div>

            <main className="mx-auto max-w-5xl px-4 py-8">
                <FlashMessage flash={flash} />
                {children}
            </main>

            <footer className="mt-10 bg-[#cecece] py-10">
                <div className="mx-auto max-w-5xl px-4 text-xs text-stone-600">
                    <a href="https://github.com/marcosrjjunior/c-helps" className="hover:text-stone-900">
                        c-helps on GitHub
                    </a>
                </div>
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
