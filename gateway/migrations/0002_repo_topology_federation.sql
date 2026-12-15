-- WORLD-OF-METARANG/code-graph
-- Migration 0002: 39-Repository Topology Federation & Repo-Level Blast-Radius Graph

PRAGMA foreign_keys = ON;

ALTER TABLE repos ADD COLUMN domain_layer TEXT NOT NULL DEFAULT 'core';
ALTER TABLE repos ADD COLUMN science_branch TEXT NOT NULL DEFAULT 'governance-task-ledger';
ALTER TABLE repos ADD COLUMN ci_profile TEXT NOT NULL DEFAULT 'github-actions';
ALTER TABLE repos ADD COLUMN migration_status TEXT NOT NULL DEFAULT 'active';

CREATE TABLE IF NOT EXISTS repo_topology_edges (
  id TEXT PRIMARY KEY,
  source_repo TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  target_repo TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  relation_type TEXT NOT NULL,
  protocol TEXT NOT NULL DEFAULT 'REST/gRPC',
  cycle TEXT NOT NULL DEFAULT 'runtime' CHECK(cycle IN ('task', 'ci', 'xp', 'self-healing', 'runtime', 'ai-qa', 'dokploy', 'i18n')),
  direction TEXT NOT NULL DEFAULT 'outbound' CHECK(direction IN ('outbound', 'inbound', 'bidirectional')),
  confidence TEXT NOT NULL DEFAULT 'high' CHECK(confidence IN ('high', 'medium', 'low')),
  contracts_json TEXT NOT NULL DEFAULT '[]',
  evidence_json TEXT NOT NULL DEFAULT '[]',
  updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
  UNIQUE(source_repo, target_repo, relation_type, contracts_json)
);

CREATE INDEX IF NOT EXISTS idx_repo_topo_source ON repo_topology_edges(source_repo);
CREATE INDEX IF NOT EXISTS idx_repo_topo_target ON repo_topology_edges(target_repo);
CREATE INDEX IF NOT EXISTS idx_repo_topo_cycle ON repo_topology_edges(cycle);
