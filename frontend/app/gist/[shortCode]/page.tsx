import { notFound } from 'next/navigation';
import Link from 'next/link';
import { getGist, getGistVersions } from '../../../lib/api';
import GistViewer from '../../../components/gist/GistViewer';
import VersionHistory from '../../../components/gist/VersionHistory';

interface Props {
  params: { shortCode: string };
}

const AVATAR_COLORS = [
  'bg-violet-500', 'bg-blue-500', 'bg-emerald-500',
  'bg-orange-500', 'bg-rose-500', 'bg-indigo-500',
];

export default async function GistPage({ params }: Props) {
  const [gistRes, versionsRes] = await Promise.all([
    getGist(params.shortCode).catch(() => null),
    getGistVersions(params.shortCode).catch(() => null),
  ]);

  if (!gistRes?.success) notFound();

  const gist = gistRes.data;
  const versions = versionsRes?.data ?? [];
  const username = gist.author?.username;
  const avatarBg = username ? AVATAR_COLORS[username.charCodeAt(0) % AVATAR_COLORS.length] : 'bg-slate-400';

  const createdAt = new Date(gist.created_at).toLocaleDateString('en-US', {
    month: 'short', day: 'numeric', year: 'numeric',
  });

  return (
    <div className="max-w-4xl mx-auto space-y-4">
      {/* Gist header card */}
      <div className="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 rounded-xl shadow-sm overflow-hidden">
        <div className="p-5">
          <div className="flex items-start justify-between gap-4">
            <div className="flex items-start gap-3 min-w-0">
              {username && (
                <span className={`w-10 h-10 shrink-0 rounded-full ${avatarBg} flex items-center justify-center text-white text-base font-bold uppercase mt-0.5`}>
                  {username[0]}
                </span>
              )}
              <div className="min-w-0">
                <h1 className="text-lg font-bold font-mono text-slate-900 dark:text-white truncate">
                  {gist.title}
                </h1>
                <p className="text-sm text-slate-500 dark:text-slate-400 mt-0.5">
                  {username && (
                    <Link href={`/${username}`} className="font-semibold text-blue-600 dark:text-blue-400 hover:underline">
                      {username}
                    </Link>
                  )}
                  {username && ' · '}
                  {createdAt}
                </p>
                {gist.description && (
                  <p className="text-sm text-slate-600 dark:text-slate-400 mt-1.5">{gist.description}</p>
                )}
              </div>
            </div>

            {/* Actions */}
            <div className="flex items-center gap-2 shrink-0">
              <Link
                href={`/gist/${params.shortCode}/fork`}
                className="flex items-center gap-1.5 px-3 py-1.5 text-sm font-medium border border-slate-200 dark:border-slate-700 rounded-lg bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-700 transition-colors"
              >
                <svg width="14" height="14" viewBox="0 0 16 16" fill="currentColor">
                  <path d="M5 5.372v.878c0 .414.336.75.75.75h4.5a.75.75 0 0 0 .75-.75v-.878a2.25 2.25 0 1 1 1.5 0v.878a2.25 2.25 0 0 1-2.25 2.25h-1.5v2.128a2.251 2.251 0 1 1-1.5 0V8.5h-1.5A2.25 2.25 0 0 1 3.5 6.25v-.878a2.25 2.25 0 1 1 1.5 0ZM5 3.25a.75.75 0 1 0-1.5 0 .75.75 0 0 0 1.5 0Zm6.75.75a.75.75 0 1 0 0-1.5.75.75 0 0 0 0 1.5Zm-3 8.75a.75.75 0 1 0-1.5 0 .75.75 0 0 0 1.5 0Z" />
                </svg>
                Fork
              </Link>
              <Link
                href={`/gist/${params.shortCode}/edit`}
                className="px-3 py-1.5 text-sm font-medium border border-slate-200 dark:border-slate-700 rounded-lg bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-700 transition-colors"
              >
                Edit
              </Link>
            </div>
          </div>
        </div>

        {/* Stats bar */}
        <div className="px-5 py-2.5 bg-slate-50 dark:bg-slate-800 border-t border-slate-100 dark:border-slate-700 flex items-center gap-5 text-xs text-slate-500 dark:text-slate-400">
          <span className="flex items-center gap-1.5">
            <svg width="13" height="13" viewBox="0 0 16 16" fill="currentColor">
              <path d="M8 2C4.134 2 1 5.134 1 8s3.134 6 7 6 7-3.134 7-6S11.866 2 8 2ZM0 8a8 8 0 1 1 16 0A8 8 0 0 1 0 8Zm8-1.5a1.5 1.5 0 1 0 0 3 1.5 1.5 0 0 0 0-3ZM5 8a3 3 0 1 1 6 0A3 3 0 0 1 5 8Z" />
            </svg>
            {gist.view_count} views
          </span>
          <span className="flex items-center gap-1.5">
            <svg width="13" height="13" viewBox="0 0 16 16" fill="currentColor">
              <path d="M5 5.372v.878c0 .414.336.75.75.75h4.5a.75.75 0 0 0 .75-.75v-.878a2.25 2.25 0 1 1 1.5 0v.878a2.25 2.25 0 0 1-2.25 2.25h-1.5v2.128a2.251 2.251 0 1 1-1.5 0V8.5h-1.5A2.25 2.25 0 0 1 3.5 6.25v-.878a2.25 2.25 0 1 1 1.5 0ZM5 3.25a.75.75 0 1 0-1.5 0 .75.75 0 0 0 1.5 0Zm6.75.75a.75.75 0 1 0 0-1.5.75.75 0 0 0 0 1.5Zm-3 8.75a.75.75 0 1 0-1.5 0 .75.75 0 0 0 1.5 0Z" />
            </svg>
            {gist.fork_count} forks
          </span>
          <span className="flex items-center gap-1.5">
            <svg width="13" height="13" viewBox="0 0 16 16" fill="currentColor">
              <path d="M2 1.75C2 .784 2.784 0 3.75 0h6.586c.464 0 .909.184 1.237.513l2.914 2.914c.329.328.513.773.513 1.237v9.586A1.75 1.75 0 0 1 13.25 16h-9.5A1.75 1.75 0 0 1 2 14.25Zm1.75-.25a.25.25 0 0 0-.25.25v12.5c0 .138.112.25.25.25h9.5a.25.25 0 0 0 .25-.25V6h-2.75A1.75 1.75 0 0 1 9 4.25V1.5Zm6.75.062V4.25c0 .138.112.25.25.25h2.688l-.011-.013-2.914-2.914-.013-.011Z" />
            </svg>
            {gist.files?.length ?? 0} file{(gist.files?.length ?? 0) !== 1 ? 's' : ''}
          </span>
          {!gist.is_public && (
            <span className="px-2 py-0.5 bg-amber-50 dark:bg-amber-900/30 text-amber-700 dark:text-amber-400 border border-amber-200 dark:border-amber-700 rounded-full text-xs font-medium">
              Private
            </span>
          )}
        </div>
      </div>

      {/* Files */}
      <div className="space-y-4">
        {gist.files.map((file) => (
          <GistViewer key={file.id} file={file} />
        ))}
      </div>

      {/* Version history */}
      {versions.length > 0 && <VersionHistory versions={versions} />}
    </div>
  );
}
