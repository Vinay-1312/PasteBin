'use client';

import { useState, useEffect } from 'react';
import { useRouter } from 'next/navigation';
import GistEditor from '../../../../components/gist/GistEditor';
import { useGist } from '../../../../hooks/useGist';
import { getGist } from '../../../../lib/api';
import type { GistFileInput } from '../../../../lib/types';

interface Props {
  params: { shortCode: string };
}

export default function EditGistPage({ params }: Props) {
  const router = useRouter();
  const { update, loading, error } = useGist();
  const [title, setTitle] = useState('');
  const [description, setDescription] = useState('');
  const [isPublic, setIsPublic] = useState(true);
  const [files, setFiles] = useState<GistFileInput[]>([]);
  const [fetching, setFetching] = useState(true);

  useEffect(() => {
    getGist(params.shortCode)
      .then((res) => {
        if (res.success) {
          setTitle(res.data.title);
          setDescription(res.data.description ?? '');
          setIsPublic(res.data.is_public);
          setFiles(res.data.files.map((f) => ({ filename: f.filename, language: f.language, content: '' })));
        }
      })
      .finally(() => setFetching(false));
  }, [params.shortCode]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    const res = await update(params.shortCode, { title, description, is_public: isPublic, files });
    if (res?.success) router.push(`/gist/${params.shortCode}`);
  };

  if (fetching) {
    return (
      <div className="flex items-center justify-center py-20">
        <div className="w-6 h-6 border-2 border-slate-200 dark:border-slate-700 border-t-blue-500 rounded-full animate-spin" />
      </div>
    );
  }

  return (
    <div className="max-w-4xl mx-auto">
      <div className="mb-6">
        <h1 className="text-2xl font-bold text-slate-900 dark:text-white">Edit gist</h1>
      </div>

      <form onSubmit={handleSubmit} className="space-y-5">
        {error && (
          <div className="px-4 py-3 text-sm text-red-700 dark:text-red-400 bg-red-50 dark:bg-red-900/20 border border-red-200 dark:border-red-700 rounded-xl">
            {error}
          </div>
        )}

        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div>
            <label className="block text-sm font-semibold text-slate-700 dark:text-slate-200 mb-1.5">
              Title <span className="text-red-500">*</span>
            </label>
            <input
              required
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              className="w-full px-3 py-2.5 text-sm border border-slate-200 dark:border-slate-700 rounded-xl bg-white dark:bg-slate-900 text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-shadow"
            />
          </div>
          <div>
            <label className="block text-sm font-semibold text-slate-700 dark:text-slate-200 mb-1.5">
              Description <span className="text-xs font-normal text-slate-400">optional</span>
            </label>
            <input
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              className="w-full px-3 py-2.5 text-sm border border-slate-200 dark:border-slate-700 rounded-xl bg-white dark:bg-slate-900 text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-shadow"
            />
          </div>
        </div>

        <GistEditor files={files} onChange={setFiles} />

        <div className="flex items-center justify-between pt-2 border-t border-slate-100 dark:border-slate-800">
          <label className="flex items-center gap-3 cursor-pointer select-none">
            <input
              type="checkbox"
              checked={isPublic}
              onChange={(e) => setIsPublic(e.target.checked)}
              className="w-4 h-4 rounded border-slate-300 text-blue-600 focus:ring-blue-500"
            />
            <span className="text-sm font-medium text-slate-700 dark:text-slate-200">
              {isPublic ? 'Public gist' : 'Private gist'}
            </span>
          </label>

          <div className="flex items-center gap-3">
            <button
              type="button"
              onClick={() => router.push(`/gist/${params.shortCode}`)}
              className="px-4 py-2 text-sm font-medium border border-slate-200 dark:border-slate-700 rounded-xl bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors"
            >
              Cancel
            </button>
            <button
              type="submit"
              disabled={loading}
              className="px-5 py-2 text-sm font-semibold bg-blue-600 hover:bg-blue-700 disabled:opacity-60 text-white rounded-xl transition-colors"
            >
              {loading ? 'Saving…' : 'Update gist'}
            </button>
          </div>
        </div>
      </form>
    </div>
  );
}
