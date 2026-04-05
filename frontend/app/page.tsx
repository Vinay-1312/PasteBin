import Link from 'next/link';
import { listPublicGists } from '../lib/api';
import GistCard from '../components/gist/GistCard';
import Pagination from '../components/ui/Pagination';

interface Props {
  searchParams: { page?: string };
}

export default async function HomePage({ searchParams }: Props) {
  const page = Number(searchParams.page ?? 1);
  const res = await listPublicGists(page, 20).catch(() => ({ success: false, data: [], meta: { page: 1, limit: 20, total: 0 } }));

  return (
    <div>
      {/* Hero */}
      <div className="mb-8 rounded-2xl bg-gradient-to-br from-blue-600 to-indigo-700 dark:from-blue-700 dark:to-indigo-800 p-8 text-white">
        <h1 className="text-3xl font-bold mb-2">Share code snippets</h1>
        <p className="text-blue-100 mb-5 text-sm">
          A fast, searchable home for your code — inspired by GitHub Gists.
        </p>
        <div className="flex gap-3 flex-wrap">
          <Link
            href="/gist/new"
            className="px-4 py-2 text-sm font-semibold bg-white text-blue-700 rounded-lg hover:bg-blue-50 transition-colors"
          >
            Create a gist
          </Link>
          <Link
            href="/search"
            className="px-4 py-2 text-sm font-semibold bg-blue-500/40 hover:bg-blue-500/60 text-white border border-white/20 rounded-lg transition-colors"
          >
            Explore gists
          </Link>
        </div>
      </div>

      {/* List */}
      <div className="flex items-center justify-between mb-4">
        <h2 className="text-sm font-semibold text-slate-700 dark:text-slate-300">Recent public gists</h2>
        {res.success && res.meta?.total > 0 && (
          <span className="text-xs text-slate-400 dark:text-slate-500">{res.meta.total} total</span>
        )}
      </div>

      {res.success && res.data.length > 0 ? (
        <>
          <div className="space-y-3">
            {res.data.map((gist: any) => (
              <GistCard key={gist.id} gist={gist} />
            ))}
          </div>
          <div className="mt-8">
            <Pagination page={page} total={res.meta.total} limit={res.meta.limit} />
          </div>
        </>
      ) : (
        <div className="text-center py-20 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 rounded-xl">
          <div className="text-4xl mb-3">📄</div>
          <p className="font-semibold text-slate-700 dark:text-slate-300 mb-1">No snippets yet</p>
          <p className="text-sm text-slate-400 dark:text-slate-500 mb-4">Be the first to share a code snippet!</p>
          <Link href="/gist/new" className="inline-flex px-4 py-2 text-sm font-medium bg-blue-600 hover:bg-blue-700 text-white rounded-lg transition-colors">
            Create a gist
          </Link>
        </div>
      )}
    </div>
  );
}
