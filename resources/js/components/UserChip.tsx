import { Link } from '@inertiajs/react';

import UserAvatar from '@/components/UserAvatar';
import { timeAgo } from '@/lib/time';
import type { User } from '@/types';

export default function UserChip({ user, verb, at }: { user: User; verb: string; at: string }) {
    return (
        <div className="flex items-center gap-2 text-xs text-stone-500">
            <UserAvatar user={user} size="sm" />
            <Link href={`/users/${user.id}`} className="font-medium text-brand-700 hover:underline">
                {user.nickname}
            </Link>
            <span className="rounded-full bg-stone-100 px-1.5 py-0.5 font-medium text-stone-600 tabular-nums">
                {user.points}
            </span>
            <span>
                {verb} {timeAgo(at)}
            </span>
        </div>
    );
}
