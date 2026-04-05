'use client';

import { useState, useEffect, useCallback } from 'react';
import { getMe, login as apiLogin, register as apiRegister } from '../lib/api';
import { setTokens, clearTokens, getAccessToken } from '../lib/auth';
import type { User } from '../lib/types';

export function useAuth() {
  const [user, setUser] = useState<User | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    const token = getAccessToken();
    if (!token) {
      setLoading(false);
      return;
    }
    getMe()
      .then((res) => {
        if (res.success) setUser(res.data);
        else clearTokens();
      })
      .catch(() => clearTokens())
      .finally(() => setLoading(false));
  }, []);

  const login = useCallback(async (email: string, password: string) => {
    const res = await apiLogin(email, password);
    if (res.success) {
      setTokens(res.data.access_token, res.data.refresh_token);
      const meRes = await getMe();
      if (meRes.success) setUser(meRes.data);
    }
    return res;
  }, []);

  const register = useCallback(async (username: string, email: string, password: string) => {
    const res = await apiRegister(username, email, password);
    return res;
  }, []);

  const logout = useCallback(() => {
    clearTokens();
    setUser(null);
  }, []);

  return { user, loading, login, register, logout };
}
