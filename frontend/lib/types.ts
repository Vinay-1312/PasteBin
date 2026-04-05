export interface User {
  id: string;
  username: string;
  email: string;
  avatar_url: string | null;
  created_at: string;
  updated_at: string;
}

export interface GistFile {
  id: string;
  gist_id: string;
  filename: string;
  language: string;
  content_hash: string;
  rendered_html: string | null;
  display_order: number;
  created_at: string;
  updated_at: string;
}

export interface Gist {
  id: string;
  user_id: string;
  title: string;
  description: string | null;
  is_public: boolean;
  short_code: string;
  view_count: number;
  fork_count: number;
  forked_from: string | null;
  created_at: string;
  updated_at: string;
}

export interface GistWithFiles extends Gist {
  files: GistFile[];
  author: User | null;
}

export interface GistVersion {
  id: string;
  gist_id: string;
  version_number: number;
  content_hash: string;
  commit_message: string | null;
  created_at: string;
}

export interface APIKey {
  id: string;
  label: string;
  last_used_at: string | null;
  expires_at: string | null;
  created_at: string;
}

export interface PaginatedResponse<T> {
  success: boolean;
  data: T[];
  meta: {
    page: number;
    limit: number;
    total: number;
  };
}

export interface APIResponse<T> {
  success: boolean;
  data: T;
  error?: {
    code: string;
    message: string;
  };
}

export interface GistFileInput {
  filename: string;
  language: string;
  content: string;
}

export interface CreateGistInput {
  title: string;
  description: string;
  is_public: boolean;
  files: GistFileInput[];
}
