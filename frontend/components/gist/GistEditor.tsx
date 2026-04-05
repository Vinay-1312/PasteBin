'use client';

import { useState } from 'react';
import dynamic from 'next/dynamic';
import { useTheme } from 'next-themes';
import type { GistFileInput } from '../../lib/types';

const CodeMirror = dynamic(() => import('@uiw/react-codemirror'), { ssr: false });

const LANGUAGES = [
  'auto', 'javascript', 'typescript', 'python', 'go', 'rust', 'java', 'cpp', 'c',
  'html', 'css', 'json', 'markdown', 'sql', 'bash', 'yaml', 'toml', 'text',
];

interface Props {
  files: GistFileInput[];
  onChange: (files: GistFileInput[]) => void;
}

export default function GistEditor({ files, onChange }: Props) {
  const { resolvedTheme } = useTheme();
  const cmTheme = resolvedTheme === 'dark' ? 'dark' : 'light';

  const updateFile = (index: number, field: keyof GistFileInput, value: string) => {
    const updated = files.map((f, i) => (i === index ? { ...f, [field]: value } : f));
    onChange(updated);
  };

  const addFile = () => {
    onChange([...files, { filename: `file${files.length + 1}.txt`, language: 'text', content: '' }]);
  };

  const removeFile = (index: number) => {
    if (files.length <= 1) return;
    onChange(files.filter((_, i) => i !== index));
  };

  return (
    <div className="space-y-4">
      {files.map((file, i) => (
        <div key={i} className="border border-slate-200 dark:border-slate-700 rounded-xl overflow-hidden bg-white dark:bg-slate-900 shadow-sm">
          {/* File header */}
          <div className="flex items-center gap-2 px-3 py-2.5 bg-slate-50 dark:bg-slate-800 border-b border-slate-200 dark:border-slate-700">
            <svg width="14" height="14" viewBox="0 0 16 16" fill="currentColor" className="text-slate-400 shrink-0">
              <path d="M2 1.75C2 .784 2.784 0 3.75 0h6.586c.464 0 .909.184 1.237.513l2.914 2.914c.329.328.513.773.513 1.237v9.586A1.75 1.75 0 0 1 13.25 16h-9.5A1.75 1.75 0 0 1 2 14.25Zm1.75-.25a.25.25 0 0 0-.25.25v12.5c0 .138.112.25.25.25h9.5a.25.25 0 0 0 .25-.25V6h-2.75A1.75 1.75 0 0 1 9 4.25V1.5Zm6.75.062V4.25c0 .138.112.25.25.25h2.688l-.011-.013-2.914-2.914-.013-.011Z" />
            </svg>
            <input
              type="text"
              value={file.filename}
              onChange={(e) => updateFile(i, 'filename', e.target.value)}
              placeholder="filename.ext"
              className="flex-1 text-sm font-mono bg-transparent text-slate-800 dark:text-slate-200 placeholder-slate-400 border border-transparent focus:border-blue-500 focus:bg-white dark:focus:bg-slate-900 rounded px-2 py-0.5 focus:outline-none transition-colors"
            />
            <select
              value={file.language}
              onChange={(e) => updateFile(i, 'language', e.target.value)}
              className="text-xs bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 rounded-lg px-2 py-1 text-slate-700 dark:text-slate-300 focus:outline-none focus:ring-2 focus:ring-blue-500"
            >
              {LANGUAGES.map((l) => (
                <option key={l} value={l}>{l}</option>
              ))}
            </select>
            {files.length > 1 && (
              <button
                onClick={() => removeFile(i)}
                className="w-7 h-7 flex items-center justify-center text-slate-400 hover:text-red-500 hover:bg-red-50 dark:hover:bg-red-900/20 rounded-lg transition-colors"
                title="Remove file"
              >
                <svg width="14" height="14" viewBox="0 0 16 16" fill="currentColor">
                  <path d="M3.72 3.72a.75.75 0 0 1 1.06 0L8 6.94l3.22-3.22a.749.749 0 0 1 1.275.326.749.749 0 0 1-.215.734L9.06 8l3.22 3.22a.749.749 0 0 1-.326 1.275.749.749 0 0 1-.734-.215L8 9.06l-3.22 3.22a.751.751 0 0 1-1.042-.018.751.751 0 0 1-.018-1.042L6.94 8 3.72 4.78a.75.75 0 0 1 0-1.06Z" />
                </svg>
              </button>
            )}
          </div>
          <CodeMirror
            value={file.content}
            height="220px"
            theme={cmTheme}
            onChange={(value) => updateFile(i, 'content', value)}
            className="text-sm"
          />
        </div>
      ))}

      <button
        type="button"
        onClick={addFile}
        className="flex items-center gap-1.5 text-sm font-medium text-blue-600 dark:text-blue-400 hover:underline"
      >
        <svg width="14" height="14" viewBox="0 0 16 16" fill="currentColor">
          <path d="M7.75 2a.75.75 0 0 1 .75.75V7h4.25a.75.75 0 0 1 0 1.5H8.5v4.25a.75.75 0 0 1-1.5 0V8.5H2.75a.75.75 0 0 1 0-1.5H7V2.75A.75.75 0 0 1 7.75 2Z" />
        </svg>
        Add another file
      </button>
    </div>
  );
}
