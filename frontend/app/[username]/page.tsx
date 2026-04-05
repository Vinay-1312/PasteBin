import { notFound } from 'next/navigation';
import { getUserProfile, listUserGists } from '../../lib/api';
import GistCard from '../../components/gist/GistCard';
import Pagination from '../../components/ui/Pagination';

interface Props {
  params: { username: string };
  searchParams: { page?: string };
}

const AVATAR_COLORS = [
  'bg-violet-500', 'bg-blue-500', 'bg-emerald-500',
  'bg-orange-500', 'bg-rose-500', 'bg-indigo-500',
];

export default async function UserProfilePage({ params, searchParams }: Props) {
  const page = Number(searchParams.page ?? 1);

  const [profileRes, gistsRes] = await Promise.all([
    getUserProfile(params.username).catch(() => null),
    listUserGists(params.username, page).catch(() => null),
  ]);

  if (!profileRes?.success) notFound();

  const user = profileRes.data;
  const gists = gistsRes?.data ?? [];
  const meta = gistsRes?.meta ?? { page: 1, limit: 20, total: 0 };
  const memberSince = new Date(user.created_at).toLocaleDateString('en-US', { month: 'long', year: 'numeric' });
  const avatarBg = AVATAR_COLORS[user.username.charCodeAt(0) % AVATAR_COLORS.length];

  return (
    <div className="max-w-4xl mx-auto space-y-6">
      {/* Profile card */}
      <div className="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 rounded-2xl shadow-sm overflow-hidden">
        {/* Banner */}
        <div className="h-24 bg-gradient-to-r from-blue-500 to-indigo-600" />
        {/* Profile info */}
        <div className="px-6 pb-6">
          <div className="-mt-10 mb-4">
            <span className={`w-20 h-20 rounded-2xl border-4 border-white dark:border-slate-900 ${avatarBg} flex items-center justify-center text-white text-3xl font-bold uppercase shadow-lg`}>
              {user.username[0]}
            </span>
          </div>
          <h1 className="text-xl font-bold text-slate-900 dark:text-white">{user.username}</h1>
          <p className="text-sm text-slate-500 dark:text-slate-400 mt-1 flex items-center gap-1.5">
            <svg width="13" height="13" viewBox="0 0 16 16" fill="currentColor">
              <path d="M4.75 0a.75.75 0 0 1 .75.75V2h5V.75a.75.75 0 0 1 1.5 0V2h1.25c.966 0 1.75.784 1.75 1.75v10.5A1.75 1.75 0 0 1 13.25 16H2.75A1.75 1.75 0 0 1 1 14.25V3.75C1 2.784 1.784 2 2.75 2H4V.75A.75.75 0 0 1 4.75 0ZM2.5 7.5v6.75c0 .138.112.25.25.25h10.5a.25.25 0 0 0 .25-.25V7.5Zm10.75-4H2.75a.25.25 0 0 0-.25.25V6h11V3.75a.25.25 0 0 0-.25-.25Z" />
            </svg>
            Joined {memberSince}
          </p>
          <div className="flex items-center gap-4 mt-4 pt-4 border-t border-slate-100 dark:border-slate-700 text-sm text-slate-500 dark:text-slate-400">
            <span>
              <strong className="text-slate-900 dark:text-white font-semibold">{meta.total}</strong>
              {' '}public gist{meta.total !== 1 ? 's' : ''}
            </span>
          </div>
        </div>
      </div>

      {/* Gists */}
      <div>
        <h2 className="text-sm font-semibold text-slate-700 dark:text-slate-300 mb-3">Public gists</h2>
        {gists.length > 0 ? (
          <>
            <div className="space-y-3">
              {gists.map((gist: any) => (
                <GistCard key={gist.id} gist={gist} />
              ))}
            </div>
            <div className="mt-6">
              <Pagination page={page} total={meta.total} limit={meta.limit} />
            </div>
          </>
        ) : (
          <div className="text-center py-16 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 rounded-2xl">
            <p className="text-sm text-slate-400 dark:text-slate-500">No public gists yet.</p>
          </div>
        )}
      </div>
    </div>
  );
}
