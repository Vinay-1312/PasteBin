'use client';

import { useState } from 'react';
import type { GistFile } from '../../lib/types';

interface Props {
  file: GistFile;
  rawContent?: string;
}

const LANG_COLORS: Record<string, string> = {
  javascript: 'bg-yellow-400',
  typescript: 'bg-blue-500',
  python: 'bg-blue-700',
  go: 'bg-cyan-500',
  rust: 'bg-orange-400',
  java: 'bg-amber-700',
  cpp: 'bg-pink-500',
  c: 'bg-slate-500',
  html: 'bg-orange-500',
  css: 'bg-purple-500',
  json: 'bg-slate-400',
  markdown: 'bg-blue-800',
  sql: 'bg-amber-500',
  bash: 'bg-green-500',
  yaml: 'bg-red-500',
};

export default function GistViewer({ file, rawContent }: Props) {
  const [showRaw, setShowRaw] = useState(false);
  const [copied, setCopied] = useState(false);

  const handleCopy = async () => {
    const text = rawContent ?? file.rendered_html ?? '';
    await navigator.clipboard.writeText(text);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  const lang = file.language?.toLowerCase() ?? '';
  const langDot = LANG_COLORS[lang] ?? 'bg-slate-400';
  const lines = (rawContent ?? '').split('\n');

  return (
    <div className="border border-slate-200 dark:border-slate-700 rounded-xl overflow-hidden bg-white dark:bg-slate-900 shadow-sm">
      {/* Header */}
      <div className="flex items-center justify-between px-4 py-2.5 bg-slate-50 dark:bg-slate-800 border-b border-slate-200 dark:border-slate-700">
        <div className="flex items-center gap-2.5 min-w-0">
          <svg width="14" height="14" viewBox="0 0 16 16" fill="currentColor" className="text-slate-400 shrink-0">
            <path d="M2 1.75C2 .784 2.784 0 3.75 0h6.586c.464 0 .909.184 1.237.513l2.914 2.914c.329.328.513.773.513 1.237v9.586A1.75 1.75 0 0 1 13.25 16h-9.5A1.75 1.75 0 0 1 2 14.25Zm1.75-.25a.25.25 0 0 0-.25.25v12.5c0 .138.112.25.25.25h9.5a.25.25 0 0 0 .25-.25V6h-2.75A1.75 1.75 0 0 1 9 4.25V1.5Zm6.75.062V4.25c0 .138.112.25.25.25h2.688l-.011-.013-2.914-2.914-.013-.011Z" />
          </svg>
          <span className="font-mono text-sm font-semibold text-slate-800 dark:text-slate-200 truncate">
            {file.filename}
          </span>
          {file.language && (
            <span className="hidden sm:flex items-center gap-1.5 px-2.5 py-0.5 text-xs bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 rounded-full text-slate-600 dark:text-slate-300 font-medium shrink-0">
              <span className={`w-2 h-2 rounded-full ${langDot} shrink-0`} />
              {file.language}
            </span>
          )}
        </div>
        <div className="flex items-center gap-1.5 shrink-0">
          {rawContent && (
            <span className="hidden sm:inline text-xs text-slate-400 dark:text-slate-500 mr-1">
              {lines.length} lines
            </span>
          )}
          <button
            onClick={() => setShowRaw(!showRaw)}
            className="px-2.5 py-1 text-xs font-medium border border-slate-200 dark:border-slate-600 rounded-lg bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors"
          >
            {showRaw ? 'Rendered' : 'Raw'}
          </button>
          <button
            onClick={handleCopy}
            className="px-2.5 py-1 text-xs font-medium border border-slate-200 dark:border-slate-600 rounded-lg bg-white dark:bg-slate-900 hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors"
          >
            {copied
              ? <span className="text-emerald-600 dark:text-emerald-400">Copied!</span>
              : <span className="text-slate-600 dark:text-slate-300">Copy</span>
            }
          </button>
        </div>
      </div>

      {/* Content */}
      <div className="overflow-x-auto">
        {showRaw || !file.rendered_html ? (
          <pre className="p-4 text-sm font-mono leading-relaxed bg-white dark:bg-slate-900 text-slate-800 dark:text-slate-200">
            <code className="gist-code">
              {lines.map((line, i) => (
                <span key={i} className="gist-line">{line || ' '}</span>
              ))}
            </code>
          </pre>
        ) : (
          <div
            className="p-4 text-sm font-mono leading-relaxed bg-white dark:bg-slate-900 text-slate-800 dark:text-slate-200"
            dangerouslySetInnerHTML={{ __html: file.rendered_html }}
          />
        )}
      </div>
    </div>
  );
}
