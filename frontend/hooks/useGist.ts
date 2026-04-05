'use client';

import { useState, useCallback } from 'react';
import { createGist, updateGist, deleteGist } from '../lib/api';
import type { CreateGistInput } from '../lib/types';

export function useGist() {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const create = useCallback(async (input: CreateGistInput) => {
    setLoading(true);
    setError(null);
    try {
      const res = await createGist(input);
      if (!res.success) setError(res.error?.message ?? 'Failed to create gist');
      return res;
    } finally {
      setLoading(false);
    }
  }, []);

  const update = useCallback(async (shortCode: string, input: CreateGistInput) => {
    setLoading(true);
    setError(null);
    try {
      const res = await updateGist(shortCode, input);
      if (!res.success) setError(res.error?.message ?? 'Failed to update gist');
      return res;
    } finally {
      setLoading(false);
    }
  }, []);

  const remove = useCallback(async (shortCode: string) => {
    setLoading(true);
    setError(null);
    try {
      const res = await deleteGist(shortCode);
      if (!res.success) setError(res.error?.message ?? 'Failed to delete gist');
      return res;
    } finally {
      setLoading(false);
    }
  }, []);

  return { create, update, remove, loading, error };
}
