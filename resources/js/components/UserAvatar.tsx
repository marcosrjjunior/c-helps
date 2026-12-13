import { Avatar, AvatarFallback, AvatarImage } from '@ui-sdk/react/avatar';

import type { User } from '@/types';

const sizes = {
  sm: 'size-6 text-[10px]',
  md: 'size-8 text-xs',
  lg: 'size-24 text-2xl',
};

export default function UserAvatar({
  user,
  size = 'md',
}: {
  user: User;
  size?: keyof typeof sizes;
}) {
  return (
    <Avatar
      className={`inline-flex shrink-0 items-center justify-center overflow-hidden rounded-full bg-brand-100 font-semibold text-brand-700 ${sizes[size]}`}
    >
      {user.avatar && (
        <AvatarImage
          src={user.avatar}
          alt=""
          className="size-full object-cover"
        />
      )}
      <AvatarFallback aria-hidden="true">
        {user.nickname.slice(0, 2).toUpperCase()}
      </AvatarFallback>
    </Avatar>
  );
}
