export interface BaleRouterRPC {
  notifyRepo(
    repoName: string,
    text: string,
    meta?: Record<string, unknown>
  ): Promise<{ ok: boolean; repo: string; chat_id: string }>;
}

export interface Env {
  CODE_GRAPH_DB: D1Database;
  CODE_GRAPH_KV: KVNamespace;
  AI?: Ai;
  BALE_ROUTER: Fetcher & BaleRouterRPC;
  ORGANIZATION: string;
  SCHEMA_VERSION: string;
  INTERNAL_API_TOKEN?: string;
  DEFAULT_MAX_HOPS: string;
  HARD_MAX_HOPS: string;
  MAX_NODES_PER_QUERY: string;
  PUBLIC_RATE_LIMIT_PER_MIN: string;
  INTERNAL_RATE_LIMIT_PER_MIN: string;
  CACHE_TTL_SECONDS: string;
}

export type CallerTier = "public" | "internal";

export interface ArchitectureGraphV2 {
  schema_version: "2.0.0";
  organization: "WORLD-OF-METARANG";
  nodes: Array<{
    id: string;
    label: string;
    layer: "core" | "edge" | "external" | "repos";
    group: string;
    role: string;
  }>;
  edges: Array<{
    from: string;
    to: string;
    cycle: "task" | "ci" | "xp" | "self-healing" | "runtime" | "ai-qa" | "dokploy" | "i18n";
    protocol: string;
  }>;
}
