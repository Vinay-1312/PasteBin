import Link from 'next/link';
import type { Gist } from '../../lib/types';

interface Props {
  gist: Gist & { author?: { username: string } | null };
}

const AVATAR_COLORS = [
  'bg-violet-500',
  'bg-blue-500',
  'bg-emerald-500',
  'bg-orange-500',
  'bg-rose-500',
  'bg-indigo-500',
  'bg-teal-500',
  'bg-amber-500',
];

function timeAgo(dateStr: string): string {
  const diff = Date.now() - new Date(dateStr).getTime();
  const mins = Math.floor(diff / 60000);
  if (mins < 60) return `${mins}m ago`;
  const hours = Math.floor(mins / 60);
  if (hours < 24) return `${hours}h ago`;
  const days = Math.floor(hours / 24);
  if (days < 30) return `${days}d ago`;
  return new Date(dateStr).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' });
}

export default function GistCard({ gist }: Props) {
  const username = gist.author?.username;
  const avatarBg = username ? AVATAR_COLORS[username.charCodeAt(0) % AVATAR_COLORS.length] : 'bg-slate-400';

  return (
    <div className="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 rounded-xl p-4 hover:border-blue-300 dark:hover:border-blue-700 hover:shadow-md transition-all duration-150">
      <div className="flex items-start gap-3">
        {/* Avatar */}
        {username && (
          <span className={`w-8 h-8 shrink-0 rounded-full ${avatarBg} flex items-center justify-center text-white text-sm font-bold uppercase mt-0.5`}>
            {username[0]}
          </span>
        )}

        <div className="flex-1 min-w-0">
          {/* Title row */}
          <div className="flex items-start justify-between gap-2">
            <div className="min-w-0">
              <div className="flex items-center gap-1 flex-wrap">
                {username && (
                  <>
                    <Link href={`/${username}`} className="text-sm font-semibold text-slate-700 dark:text-slate-300 hover:text-blue-600 dark:hover:text-blue-400 transition-colors">
                      {username}
                    </Link>
                    <span className="text-slate-300 dark:text-slate-600">/</span>
                  </>
                )}
              {console.log(gist)}
                <Link
                  href={`/gist/${gist.short_code}`}
                  className="text-sm font-semibold text-blue-600 dark:text-blue-400 hover:underline font-mono truncate"
                >
                  {gist.title}
                </Link>
              </div>
              {gist.description && (
                <p className="text-sm text-slate-500 dark:text-slate-400 mt-0.5 line-clamp-1">
                  {gist.description}
                </p>
              )}
            </div>
            {!gist.is_public && (
              <span className="shrink-0 px-2 py-0.5 text-xs font-medium bg-amber-50 dark:bg-amber-900/30 text-amber-700 dark:text-amber-400 border border-amber-200 dark:border-amber-700 rounded-full">
                Private
              </span>
            )}
          </div>

          {/* Meta row */}
          <div className="flex items-center gap-4 mt-2.5 text-xs text-slate-400 dark:text-slate-500">
            <span>{timeAgo(gist.created_at)}</span>
            <span className="flex items-center gap-1">
              <svg width="12" height="12" viewBox="0 0 16 16" fill="currentColor">
                <path d="M8 2C4.134 2 1 5.134 1 8s3.134 6 7 6 7-3.134 7-6S11.866 2 8 2ZM0 8a8 8 0 1 1 16 0A8 8 0 0 1 0 8Zm8-1.5a1.5 1.5 0 1 0 0 3 1.5 1.5 0 0 0 0-3ZM5 8a3 3 0 1 1 6 0A3 3 0 0 1 5 8Z" />
              </svg>
              {gist.view_count}
            </span>
            <span className="flex items-center gap-1">
              <svg width="12" height="12" viewBox="0 0 16 16" fill="currentColor">
                <path d="M5 5.372v.878c0 .414.336.75.75.75h4.5a.75.75 0 0 0 .75-.75v-.878a2.25 2.25 0 1 1 1.5 0v.878a2.25 2.25 0 0 1-2.25 2.25h-1.5v2.128a2.251 2.251 0 1 1-1.5 0V8.5h-1.5A2.25 2.25 0 0 1 3.5 6.25v-.878a2.25 2.25 0 1 1 1.5 0ZM5 3.25a.75.75 0 1 0-1.5 0 .75.75 0 0 0 1.5 0Zm6.75.75a.75.75 0 1 0 0-1.5.75.75 0 0 0 0 1.5Zm-3 8.75a.75.75 0 1 0-1.5 0 .75.75 0 0 0 1.5 0Z" />
              </svg>
              {gist.fork_count}
            </span>
          </div>
        </div>
      </div>
    </div>
  );
}
