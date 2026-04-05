CREATE EXTENSION IF NOT EXISTS "uuid-ossp";



CREATE TABLE users (
    id            UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    username      VARCHAR(50) UNIQUE NOT NULL,
    email         VARCHAR(255) UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    avatar_url    TEXT,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE contents (
    hash       TEXT PRIMARY KEY,
    body       TEXT NOT NULL,
    ref_count  INT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_contents_ref_count ON contents(ref_count);

CREATE TABLE gists (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title       VARCHAR(500) NOT NULL,
    description TEXT,
    is_public   BOOLEAN NOT NULL DEFAULT TRUE,
    short_code  VARCHAR(8) UNIQUE NOT NULL,
    view_count  BIGINT NOT NULL DEFAULT 0,
    fork_count  BIGINT NOT NULL DEFAULT 0,
    forked_from UUID REFERENCES gists(id) ON DELETE SET NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_gists_user_id    ON gists(user_id);
CREATE INDEX idx_gists_short_code ON gists(short_code);
CREATE INDEX idx_gists_is_public  ON gists(is_public);
CREATE INDEX idx_gists_created_at ON gists(created_at DESC);

CREATE TABLE gist_files (
    id            UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    gist_id       UUID NOT NULL REFERENCES gists(id) ON DELETE CASCADE,
    filename      VARCHAR(500) NOT NULL,
    language      VARCHAR(100) NOT NULL DEFAULT '',
    content_hash  TEXT NOT NULL REFERENCES contents(hash),
    rendered_html TEXT,
    display_order INT NOT NULL DEFAULT 0,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_gist_files_gist_id      ON gist_files(gist_id);
CREATE INDEX idx_gist_files_content_hash ON gist_files(content_hash);

CREATE TABLE gist_versions (
    id             UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    gist_id        UUID NOT NULL REFERENCES gists(id) ON DELETE CASCADE,
    version_number INT NOT NULL,
    content_hash   TEXT NOT NULL REFERENCES contents(hash),
    commit_message TEXT,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(gist_id, version_number)
);

CREATE INDEX idx_gist_versions_gist_id        ON gist_versions(gist_id);
CREATE INDEX idx_gist_versions_version_number ON gist_versions(gist_id, version_number);

CREATE TABLE api_keys (
    id           UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    key_hash     TEXT UNIQUE NOT NULL,
    label        VARCHAR(100) NOT NULL,
    last_used_at TIMESTAMPTZ,
    expires_at   TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_api_keys_key_hash ON api_keys(key_hash);
CREATE INDEX idx_api_keys_user_id  ON api_keys(user_id);
