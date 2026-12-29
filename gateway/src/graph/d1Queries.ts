import type { ArchitectureGraphV2 } from "../types/env.js";
import { enforceContextLimits, sliceSymbolRow, type SlicedSymbol } from "./contextGovernor.js";

export async function getBlastRadius(
  db: D1Database,
  repo: string,
  symbolOrFile: string,
  requestedHops?: number
): Promise<{
  seed: string;
  hops: number;
  truncated: boolean;
  impacted_repos: string[];
  nodes: SlicedSymbol[];
}> {
  const { hops, maxNodes } = enforceContextLimits(requestedHops, 2, 4, 40);

  const sql = `
    WITH RECURSIVE seeds(id) AS (
      SELECT s.id
      FROM symbols s
      JOIN files f ON f.id = s.file_id
      WHERE s.repo_id = ?1
        AND (s.name = ?2 OR s.qualified_name = ?2 OR f.path = ?2 OR f.path LIKE '%' || ?2)
      LIMIT 10
    ),
    impact(symbol_id, depth) AS (
      SELECT id, 0 FROM seeds
      UNION ALL
      SELECT e.source_id, i.depth + 1
      FROM edges e
      JOIN impact i ON e.target_id = i.symbol_id
      WHERE i.depth < ?3
    )
    SELECT DISTINCT s.id, s.repo_id, f.path AS file_path, s.name, s.qualified_name,
           s.kind, s.signature, s.docstring, s.start_line, s.end_line, MIN(i.depth) AS min_depth
    FROM impact i
    JOIN symbols s ON s.id = i.symbol_id
    JOIN files f ON f.id = s.file_id
    GROUP BY s.id
    ORDER BY min_depth ASC, s.repo_id ASC
    LIMIT ?4
  `;

  const result = await db
    .prepare(sql)
    .bind(repo, symbolOrFile, hops, maxNodes + 1)
    .all<Record<string, unknown>>();

  const rows = result.results ?? [];
  const truncated = rows.length > maxNodes;
  const bounded = rows.slice(0, maxNodes).map(sliceSymbolRow);
  const impactedRepos = Array.from(new Set(bounded.map((n) => n.repo)));

  return {
    seed: `${repo}:${symbolOrFile}`,
    hops,
    truncated,
    impacted_repos: impactedRepos,
    nodes: bounded,
  };
}

export async function traceCallChain(
  db: D1Database,
  symbol: string,
  requestedDepth?: number
): Promise<{
  root: string;
  depth: number;
  truncated: boolean;
  chain: Array<SlicedSymbol & { hop: number; relation: string }>;
}> {
  const { hops, maxNodes } = enforceContextLimits(requestedDepth, 2, 4, 40);

  const sql = `
    WITH RECURSIVE root_sym(id) AS (
      SELECT id FROM symbols
      WHERE name = ?1 OR qualified_name = ?1
      LIMIT 5
    ),
    walk(symbol_id, hop, relation) AS (
      SELECT id, 0, 'ROOT' FROM root_sym
      UNION ALL
      SELECT e.target_id, w.hop + 1, e.relation_type
      FROM edges e
      JOIN walk w ON e.source_id = w.symbol_id
      WHERE w.hop < ?2
    )
    SELECT DISTINCT s.id, s.repo_id, f.path AS file_path, s.name, s.qualified_name,
           s.kind, s.signature, s.docstring, s.start_line, s.end_line,
           w.hop, w.relation
    FROM walk w
    JOIN symbols s ON s.id = w.symbol_id
    JOIN files f ON f.id = s.file_id
    ORDER BY w.hop ASC
    LIMIT ?3
  `;

  const result = await db
    .prepare(sql)
    .bind(symbol, hops, maxNodes + 1)
    .all<Record<string, unknown>>();

  const rows = result.results ?? [];
  const truncated = rows.length > maxNodes;
  const chain = rows.slice(0, maxNodes).map((r) => ({
    ...sliceSymbolRow(r),
    hop: Number(r.hop ?? 0),
    relation: String(r.relation ?? "CALLS"),
  }));

  return { root: symbol, depth: hops, truncated, chain };
}

export async function findSymbolReferences(
  db: D1Database,
  symbol: string
): Promise<{ symbol: string; count: number; references: SlicedSymbol[] }> {
  const sql = `
    SELECT DISTINCT s.id, s.repo_id, f.path AS file_path, s.name, s.qualified_name,
           s.kind, s.signature, s.docstring, s.start_line, s.end_line
    FROM edges e
    JOIN symbols target ON target.id = e.target_id
    JOIN symbols s ON s.id = e.source_id
    JOIN files f ON f.id = s.file_id
    WHERE target.name = ?1 OR target.qualified_name = ?1
    LIMIT 40
  `;

  const result = await db.prepare(sql).bind(symbol).all<Record<string, unknown>>();
  const refs = (result.results ?? []).map(sliceSymbolRow);
  return { symbol, count: refs.length, references: refs };
}

const FTS5_RESERVED_OPS = new Set(["AND", "OR", "NOT", "NEAR"]);

export function sanitizeFts5Query(rawQuery: string): string {
  const tokens = String(rawQuery ?? "")
    .split(/[^a-zA-Z0-9_]+/)
    .map((t) => t.trim())
    .filter((t) => t.length > 0 && t.length <= 64 && !FTS5_RESERVED_OPS.has(t.toUpperCase()))
    .slice(0, 12);
  return tokens.map((t) => `"${t}"`).join(" ");
}

export async function searchSymbolsFTS5(
  db: D1Database,
  query: string,
  repo?: string
): Promise<{ query: string; results: SlicedSymbol[] }> {
  const sanitized = sanitizeFts5Query(query);
  if (!sanitized) return { query, results: [] };
  const cleanRepo = typeof repo === "string" && /^[a-zA-Z0-9._-]{1,64}$/.test(repo.trim()) ? repo.trim() : "";

  const sql = cleanRepo
    ? `
      SELECT s.id, s.repo_id, f.path AS file_path, s.name, s.qualified_name,
             s.kind, s.signature, s.docstring, s.start_line, s.end_line
      FROM symbols_fts fts
      JOIN symbols s ON s.id = fts.symbol_id
      JOIN files f ON f.id = s.file_id
      WHERE symbols_fts MATCH ?1 AND (s.repo_id = ?2)
      ORDER BY bm25(symbols_fts)
      LIMIT 25
    `
    : `
      SELECT s.id, s.repo_id, f.path AS file_path, s.name, s.qualified_name,
             s.kind, s.signature, s.docstring, s.start_line, s.end_line
      FROM symbols_fts fts
      JOIN symbols s ON s.id = fts.symbol_id
      JOIN files f ON f.id = s.file_id
      WHERE symbols_fts MATCH ?1
      ORDER BY bm25(symbols_fts)
      LIMIT 25
    `;

  const stmt = cleanRepo ? db.prepare(sql).bind(sanitized, cleanRepo) : db.prepare(sql).bind(sanitized);
  const result = await stmt.all<Record<string, unknown>>();
  return { query, results: (result.results ?? []).map(sliceSymbolRow) };
}

export async function getRepoTopologyImpact(
  db: D1Database,
  repo: string,
  requestedHops?: number
): Promise<{
  seed_repo: string;
  hops: number;
  impacted_repos: Array<{ repo: string; min_depth: number; relation_type: string; cycle: string }>;
}> {
  const { hops, maxNodes } = enforceContextLimits(requestedHops, 2, 4, 64);

  const sql = `
    WITH RECURSIVE impact(repo_id, depth, relation_type, cycle) AS (
      SELECT source_repo, 1, relation_type, cycle
      FROM repo_topology_edges
      WHERE target_repo = ?1 AND source_repo != ?1
      UNION ALL
      SELECT e.source_repo, i.depth + 1, e.relation_type, e.cycle
      FROM repo_topology_edges e
      JOIN impact i ON e.target_repo = i.repo_id
      WHERE i.depth < ?2 AND e.source_repo != ?1
    )
    SELECT repo_id, MIN(depth) AS min_depth, relation_type, cycle
    FROM impact
    GROUP BY repo_id
    ORDER BY min_depth ASC, repo_id ASC
    LIMIT ?3
  `;

  const res = await db
    .prepare(sql)
    .bind(repo, hops, maxNodes)
    .all<Record<string, unknown>>();

  return {
    seed_repo: repo,
    hops,
    impacted_repos: (res.results ?? []).map((r) => ({
      repo: String(r.repo_id),
      min_depth: Number(r.min_depth ?? 1),
      relation_type: String(r.relation_type ?? "depends_on"),
      cycle: String(r.cycle ?? "runtime"),
    })),
  };
}

export async function exportArchitectureGraph(
  db: D1Database
): Promise<ArchitectureGraphV2> {
  const reposRes = await db
    .prepare("SELECT id, label, layer, group_name, role FROM repos WHERE is_public = 1 ORDER BY id")
    .all<Record<string, unknown>>();

  const edgesRes = await db
    .prepare(`
      SELECT DISTINCT from_id, to_id, cycle, protocol
      FROM (
        SELECT source_repo AS from_id, target_repo AS to_id, cycle, protocol
        FROM edges
        WHERE cross_repo = 1 AND source_repo != target_repo
        UNION
        SELECT source_repo AS from_id, target_repo AS to_id, cycle, protocol
        FROM repo_topology_edges
        WHERE source_repo != target_repo
      )
      ORDER BY from_id, to_id
    `)
    .all<Record<string, unknown>>();

  return {
    schema_version: "2.0.0",
    organization: "WORLD-OF-METARANG",
    nodes: (reposRes.results ?? []).map((r) => ({
      id: String(r.id),
      label: String(r.label),
      layer: String(r.layer) as ArchitectureGraphV2["nodes"][number]["layer"],
      group: String(r.group_name),
      role: String(r.role),
    })),
    edges: (edgesRes.results ?? []).map((e) => ({
      from: String(e.from_id),
      to: String(e.to_id),
      cycle: (String(e.cycle || "runtime") as ArchitectureGraphV2["edges"][number]["cycle"]),
      protocol: String(e.protocol || "REST/gRPC"),
    })),
  };
}
