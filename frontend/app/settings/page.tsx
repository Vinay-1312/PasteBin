'use client';

import { useState } from 'react';
import { useAuth } from '../../hooks/useAuth';

async function createAPIKey(label: string) {
  const res = await fetch('/api/v1/auth/api-keys', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${typeof window !== 'undefined' ? localStorage.getItem('snipshare_access_token') : ''}`,
    },
    body: JSON.stringify({ label }),
  });
  return res.json();
}

export default function SettingsPage() {
  const { user } = useAuth();
  const [newKeyLabel, setNewKeyLabel] = useState('');
  const [createdKey, setCreatedKey] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  if (!user) {
    return (
      <div className="text-center py-20 text-slate-400 dark:text-slate-500">
        <p className="text-sm">Please sign in to access settings.</p>
      </div>
    );
  }

  const handleCreateKey = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setCreatedKey(null);
    const res = await createAPIKey(newKeyLabel);
    setLoading(false);
    if (res.success) {
      setCreatedKey(res.data.key);
      setNewKeyLabel('');
    }
  };

  return (
    <div className="max-w-2xl mx-auto space-y-6">
      <div className="mb-2">
        <h1 className="text-2xl font-bold text-slate-900 dark:text-white">Settings</h1>
      </div>

      {/* Profile section */}
      <div className="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 rounded-2xl shadow-sm overflow-hidden">
        <div className="px-5 py-3 bg-slate-50 dark:bg-slate-800 border-b border-slate-200 dark:border-slate-700">
          <h2 className="text-sm font-semibold text-slate-700 dark:text-slate-200">Profile</h2>
        </div>
        <div className="p-5 flex items-center gap-4">
          <span className="w-12 h-12 shrink-0 rounded-full bg-blue-600 flex items-center justify-center text-white text-xl font-bold uppercase">
            {user.username[0]}
          </span>
          <div className="space-y-0.5">
            <p className="font-semibold text-slate-900 dark:text-white">{user.username}</p>
            <p className="text-sm text-slate-500 dark:text-slate-400">{user.email}</p>
          </div>
        </div>
      </div>

      {/* API Keys section */}
      <div className="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 rounded-2xl shadow-sm overflow-hidden">
        <div className="px-5 py-3 bg-slate-50 dark:bg-slate-800 border-b border-slate-200 dark:border-slate-700">
          <h2 className="text-sm font-semibold text-slate-700 dark:text-slate-200">API Keys</h2>
        </div>
        <div className="p-5 space-y-4">
          {createdKey && (
            <div className="p-4 bg-emerald-50 dark:bg-emerald-900/20 border border-emerald-200 dark:border-emerald-700 rounded-xl">
              <p className="text-sm font-semibold text-emerald-800 dark:text-emerald-300 mb-2">
                ✓ New API key — copy it now, it won&apos;t be shown again
              </p>
              <code className="text-xs font-mono break-all text-emerald-900 dark:text-emerald-200 block p-3 bg-white dark:bg-slate-900 rounded-lg border border-emerald-200 dark:border-emerald-700">
                {createdKey}
              </code>
            </div>
          )}

          <form onSubmit={handleCreateKey} className="flex gap-2">
            <input
              type="text"
              required
              value={newKeyLabel}
              onChange={(e) => setNewKeyLabel(e.target.value)}
              placeholder="Key label (e.g. My App)"
              className="flex-1 px-3 py-2.5 text-sm border border-slate-200 dark:border-slate-700 rounded-xl bg-white dark:bg-slate-800 text-slate-900 dark:text-white placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-shadow"
            />
            <button
              type="submit"
              disabled={loading}
              className="px-4 py-2.5 text-sm font-semibold bg-blue-600 hover:bg-blue-700 disabled:opacity-60 text-white rounded-xl transition-colors"
            >
              {loading ? 'Generating…' : 'Generate key'}
            </button>
          </form>

          <p className="text-xs text-slate-400 dark:text-slate-500">
            API keys allow applications to access the SnipShare API on your behalf.
          </p>
        </div>
      </div>
    </div>
  );
}
