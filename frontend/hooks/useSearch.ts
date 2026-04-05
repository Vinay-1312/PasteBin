'use client';

import { useState, useEffect, useRef } from 'react';
import { searchGists } from '../lib/api';

export function useSearch(query: string, language: string, page: number) {
  const [results, setResults] = useState<any[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(false);
  const debounceRef = useRef<NodeJS.Timeout | null>(null);

  useEffect(() => {
    if (debounceRef.current) clearTimeout(debounceRef.current);
    debounceRef.current = setTimeout(async () => {
      if (!query.trim()) {
        setResults([]);
        setTotal(0);
        return;
      }
      setLoading(true);
      try {
        const res = await searchGists(query, language || undefined, page);
        if (res.success) {
          setResults(res.data ?? []);
          setTotal(res.meta?.total ?? 0);
        }
      } finally {
        setLoading(false);
      }
    }, 350);

    return () => {
      if (debounceRef.current) clearTimeout(debounceRef.current);
    };
  }, [query, language, page]);

  return { results, total, loading };
}
