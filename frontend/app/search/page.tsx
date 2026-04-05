'use client';

import { useState } from 'react';
import { useSearch } from '../../hooks/useSearch';
import GistCard from '../../components/gist/GistCard';
import Pagination from '../../components/ui/Pagination';

const LANGUAGES = ['', 'javascript', 'typescript', 'python', 'go', 'rust', 'java', 'cpp', 'html', 'css', 'sql'];

export default function SearchPage() {
  const [query, setQuery] = useState('');
  const [language, setLanguage] = useState('');
  const [page, setPage] = useState(1);

  const { results, total, loading } = useSearch(query, language, page);

  return (
    <div className="max-w-4xl mx-auto">
      {/* Header */}
      <div className="mb-6">
        <h1 className="text-2xl font-bold text-slate-900 dark:text-white">Explore gists</h1>
        <p className="text-sm text-slate-500 dark:text-slate-400 mt-1">Search across all public code snippets</p>
      </div>

      {/* Search bar */}
      <div className="flex gap-2 mb-6">
        <div className="relative flex-1">
          <svg
            width="16" height="16" viewBox="0 0 16 16" fill="currentColor"
            className="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400 pointer-events-none"
          >
            <path d="M10.68 11.74a6 6 0 0 1-7.922-8.982 6 6 0 0 1 8.982 7.922l3.04 3.04a.749.749 0 0 1-.326 1.275.749.749 0 0 1-.734-.215ZM11.5 7a4.499 4.499 0 1 0-8.997 0A4.499 4.499 0 0 0 11.5 7Z" />
          </svg>
          <input
            type="text"
            value={query}
            onChange={(e) => { setQuery(e.target.value); setPage(1); }}
            placeholder="Search by title, description, or content…"
            className="w-full pl-10 pr-3 py-2.5 text-sm border border-slate-200 dark:border-slate-700 rounded-xl bg-white dark:bg-slate-900 text-slate-900 dark:text-white placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-shadow"
          />
        </div>
        <select
          value={language}
          onChange={(e) => { setLanguage(e.target.value); setPage(1); }}
          className="px-3 py-2.5 text-sm border border-slate-200 dark:border-slate-700 rounded-xl bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-shadow"
        >
          <option value="">All languages</option>
          {LANGUAGES.filter(Boolean).map((l) => (
            <option key={l} value={l}>{l}</option>
          ))}
        </select>
      </div>

      {/* Results */}
      {loading && (
        <div className="flex flex-col items-center py-16 text-slate-400 dark:text-slate-500 gap-3">
          <div className="w-6 h-6 border-2 border-slate-200 dark:border-slate-700 border-t-blue-500 rounded-full animate-spin" />
          <span className="text-sm">Searching…</span>
        </div>
      )}

      {!loading && results.length > 0 && (
        <div className="space-y-4">
          <p className="text-sm text-slate-500 dark:text-slate-400">
            <strong className="text-slate-700 dark:text-slate-300">{total}</strong> result{total !== 1 ? 's' : ''}
          </p>
          <div className="space-y-3">
            {results.map((hit: any) => {
              const source = hit._source ?? hit;
              return (
                <GistCard
                  key={source.gist_id}
                  gist={{
                    id: source.gist_id,
                    title: source.title,
                    description: source.description,
                    short_code: source.gist_id,
                    is_public: source.is_public,
                    view_count: source.view_count ?? 0,
                    fork_count: 0,
                    user_id: '',
                    forked_from: null,
                    created_at: source.created_at,
                    updated_at: source.updated_at,
                    author: source.username ? { username: source.username } as any : null,
                  }}
                />
              );
            })}
          </div>
          <div className="pt-4">
            <Pagination page={page} total={total} limit={20} />
          </div>
        </div>
      )}

      {!loading && query && results.length === 0 && (
        <div className="text-center py-20 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 rounded-xl">
          <div className="text-4xl mb-3">🔍</div>
          <p className="font-semibold text-slate-700 dark:text-slate-300 mb-1">No results found</p>
          <p className="text-sm text-slate-400 dark:text-slate-500">Try a different term or language filter.</p>
        </div>
      )}

      {!loading && !query && (
        <div className="text-center py-16 text-slate-400 dark:text-slate-500">
          <p className="text-sm">Start typing to search gists…</p>
        </div>
      )}
    </div>
  );
}
