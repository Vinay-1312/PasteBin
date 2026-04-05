import { getAccessToken, refreshAccessToken } from './auth';
import type {
  APIResponse,
  CreateGistInput,
  Gist,
  GistWithFiles,
  GistVersion,
  PaginatedResponse,
  User,
} from './types';

const API_BASE = typeof window === 'undefined'
  ? `${process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080'}/api/v1`
  : '/api/v1';

async function fetchWithAuth(url: string, options: RequestInit = {}): Promise<Response> {
  const token = getAccessToken();
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(options.headers as Record<string, string>),
  };
  if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }

  let res = await fetch(url, { ...options, headers });

  if (res.status === 401 && token) {
    const newToken = await refreshAccessToken();
    if (newToken) {
      headers['Authorization'] = `Bearer ${newToken}`;
      res = await fetch(url, { ...options, headers });
    }
  }

  return res;
}

// Auth
export async function login(email: string, password: string) {
  const res = await fetch(`${API_BASE}/auth/login`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ email, password }),
  });
  return res.json();
}

export async function register(username: string, email: string, password: string) {
  const res = await fetch(`${API_BASE}/auth/register`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ username, email, password }),
  });
  return res.json();
}

export async function getMe(): Promise<APIResponse<User>> {
  const res = await fetchWithAuth(`${API_BASE}/me`);
  return res.json();
}

// Gists
export async function createGist(input: CreateGistInput): Promise<APIResponse<Gist>> {
  const res = await fetchWithAuth(`${API_BASE}/gists`, {
    method: 'POST',
    body: JSON.stringify(input),
  });
  return res.json();
}

export async function getGist(shortCode: string): Promise<APIResponse<GistWithFiles>> {
  const res = await fetchWithAuth(`${API_BASE}/gists/${shortCode}`);
  return res.json();
}

export async function updateGist(shortCode: string, input: CreateGistInput): Promise<APIResponse<Gist>> {
  const res = await fetchWithAuth(`${API_BASE}/gists/${shortCode}`, {
    method: 'PUT',
    body: JSON.stringify(input),
  });
  return res.json();
}

export async function deleteGist(shortCode: string) {
  const res = await fetchWithAuth(`${API_BASE}/gists/${shortCode}`, { method: 'DELETE' });
  return res.json();
}

export async function forkGist(shortCode: string): Promise<APIResponse<Gist>> {
  const res = await fetchWithAuth(`${API_BASE}/gists/${shortCode}/fork`, { method: 'POST' });
  return res.json();
}

export async function listPublicGists(page = 1, limit = 20): Promise<PaginatedResponse<Gist>> {
  const res = await fetch(`${API_BASE}/gists?page=${page}&limit=${limit}`);
  return res.json();
}

export async function listUserGists(username: string, page = 1, limit = 20): Promise<PaginatedResponse<Gist>> {
  const res = await fetch(`${API_BASE}/users/${username}/gists?page=${page}&limit=${limit}`);
  return res.json();
}

export async function getGistVersions(shortCode: string): Promise<APIResponse<GistVersion[]>> {
  const res = await fetch(`${API_BASE}/gists/${shortCode}/versions`);
  return res.json();
}

// Users
export async function getUserProfile(username: string): Promise<APIResponse<User>> {
  const res = await fetch(`${API_BASE}/users/${username}`);
  return res.json();
}

// Search
export async function searchGists(q: string, language?: string, page = 1, limit = 20) {
  const params = new URLSearchParams({ q, page: String(page), limit: String(limit) });
  if (language) params.set('language', language);
  const res = await fetch(`${API_BASE}/search?${params}`);
  return res.json();
}
