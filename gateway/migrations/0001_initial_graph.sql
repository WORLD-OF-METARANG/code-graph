-- WORLD-OF-METARANG/code-graph
-- Cloudflare D1 Schema (Free Tier Optimized: Structural Graph + FTS5 BM25)

PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS repos (
  id TEXT PRIMARY KEY,
  label TEXT NOT NULL,
  layer TEXT NOT NULL CHECK(layer IN ('core', 'edge', 'external', 'repos')),
  group_name TEXT NOT NULL,
  role TEXT NOT NULL,
  default_branch TEXT NOT NULL DEFAULT 'main',
  last_indexed_sha TEXT,
  last_indexed_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
  is_public INTEGER NOT NULL DEFAULT 1 CHECK(is_public = 1)
);

CREATE TABLE IF NOT EXISTS files (
  id TEXT PRIMARY KEY,               -- "<repo>:<path>"
  repo_id TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  path TEXT NOT NULL,
  language TEXT NOT NULL,
  content_sha TEXT NOT NULL,
  updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
  UNIQUE(repo_id, path)
);

CREATE TABLE IF NOT EXISTS symbols (
  id TEXT PRIMARY KEY,               -- "<repo>:<path>::<qualified_name>"
  repo_id TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  file_id TEXT NOT NULL REFERENCES files(id) ON DELETE CASCADE,
  name TEXT NOT NULL,
  qualified_name TEXT NOT NULL,
  kind TEXT NOT NULL,                -- function | method | struct | interface | contract | event | rpc | component | hook
  language TEXT NOT NULL,
  signature TEXT NOT NULL,           -- Context Governance: signature-only default
  docstring TEXT DEFAULT '',
  start_line INTEGER NOT NULL,
  end_line INTEGER NOT NULL,
  is_exported INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS edges (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  source_id TEXT NOT NULL REFERENCES symbols(id) ON DELETE CASCADE,
  target_id TEXT NOT NULL REFERENCES symbols(id) ON DELETE CASCADE,
  source_repo TEXT NOT NULL,
  target_repo TEXT NOT NULL,
  relation_type TEXT NOT NULL,       -- CALLS | IMPORTS | IMPLEMENTS | GRPC_RPC | SOLIDITY_ABI | REST_ROUTE | PKG_DEP
  protocol TEXT DEFAULT '',          -- e.g. 'REST/gRPC', 'ABI Export', 'BaleRouterRPC'
  cycle TEXT DEFAULT 'runtime',      -- task | ci | xp | self-healing | runtime | ai-qa | dokploy | i18n
  confidence REAL NOT NULL DEFAULT 1.0,
  cross_repo INTEGER NOT NULL DEFAULT 0,
  UNIQUE(source_id, target_id, relation_type)
);

CREATE INDEX IF NOT EXISTS idx_symbols_repo ON symbols(repo_id);
CREATE INDEX IF NOT EXISTS idx_symbols_name ON symbols(name);
CREATE INDEX IF NOT EXISTS idx_edges_source ON edges(source_id);
CREATE INDEX IF NOT EXISTS idx_edges_target ON edges(target_id);
CREATE INDEX IF NOT EXISTS idx_edges_cross_repo ON edges(cross_repo, source_repo, target_repo);

-- FTS5 BM25 Full-Text Index (Replaces Paid Vectorize in Phase 1 Free Tier)
CREATE VIRTUAL TABLE IF NOT EXISTS symbols_fts USING fts5(
  symbol_id UNINDEXED,
  repo_id,
  name,
  qualified_name,
  signature,
  docstring,
  tokenize = 'porter unicode61'
);

CREATE TRIGGER IF NOT EXISTS trg_symbols_ai AFTER INSERT ON symbols BEGIN
  INSERT INTO symbols_fts(symbol_id, repo_id, name, qualified_name, signature, docstring)
  VALUES (new.id, new.repo_id, new.name, new.qualified_name, new.signature, new.docstring);
END;

CREATE TRIGGER IF NOT EXISTS trg_symbols_ad AFTER DELETE ON symbols BEGIN
  DELETE FROM symbols_fts WHERE symbol_id = old.id;
END;

CREATE TRIGGER IF NOT EXISTS trg_symbols_au AFTER UPDATE ON symbols BEGIN
  DELETE FROM symbols_fts WHERE symbol_id = old.id;
  INSERT INTO symbols_fts(symbol_id, repo_id, name, qualified_name, signature, docstring)
  VALUES (new.id, new.repo_id, new.name, new.qualified_name, new.signature, new.docstring);
END;
