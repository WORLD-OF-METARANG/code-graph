import { WorkerEntrypoint } from "cloudflare:workers";
import type { CallerTier, Env } from "./types/env.js";
import {
  exportArchitectureGraph,
  findSymbolReferences,
  getBlastRadius,
  getRepoTopologyImpact,
  searchSymbolsFTS5,
  traceCallChain,
} from "./graph/d1Queries.js";
import { checkRateLimit } from "./middleware/rateLimiter.js";
import { logStructured, notifyBaleCritical } from "./middleware/telemetry.js";

/**
 * Private Cloudflare Service Binding Entrypoint consumed by WORLD-OF-METARANG/ai-mcp-server.
 * Zero external HMAC overhead; traffic never leaves Cloudflare's internal network.
 */
export class CodeGraphRPC extends WorkerEntrypoint<Env> {
  async getBlastRadius(
    repo: string,
    symbolOrFile: string,
    maxHops?: number,
    caller: { subject: string; tier: CallerTier } = { subject: "internal", tier: "internal" }
  ) {
    const rl = await checkRateLimit(this.env, caller.subject, caller.tier);
    if (!rl.allowed) {
      return { ok: false, error: "RATE_LIMIT_EXCEEDED", limit: rl.limit };
    }

    const cacheKey = `cg:blast:${repo}:${symbolOrFile}:${maxHops ?? 2}`;
    const cached = await this.env.CODE_GRAPH_KV.get(cacheKey, "json");
    if (cached) return { ok: true, cached: true, data: cached };

    const data = await getBlastRadius(this.env.CODE_GRAPH_DB, repo, symbolOrFile, maxHops);
    await this.env.CODE_GRAPH_KV.put(cacheKey, JSON.stringify(data), {
      expirationTtl: Number(this.env.CACHE_TTL_SECONDS || 300),
    });
    return { ok: true, cached: false, data };
  }

  async traceCallChain(
    symbol: string,
    depth?: number,
    caller: { subject: string; tier: CallerTier } = { subject: "internal", tier: "internal" }
  ) {
    const rl = await checkRateLimit(this.env, caller.subject, caller.tier);
    if (!rl.allowed) return { ok: false, error: "RATE_LIMIT_EXCEEDED", limit: rl.limit };
    const data = await traceCallChain(this.env.CODE_GRAPH_DB, symbol, depth);
    return { ok: true, data };
  }

  async findSymbolReferences(
    symbol: string,
    caller: { subject: string; tier: CallerTier } = { subject: "internal", tier: "internal" }
  ) {
    const rl = await checkRateLimit(this.env, caller.subject, caller.tier);
    if (!rl.allowed) return { ok: false, error: "RATE_LIMIT_EXCEEDED", limit: rl.limit };
    const data = await findSymbolReferences(this.env.CODE_GRAPH_DB, symbol);
    return { ok: true, data };
  }

  async searchSymbols(
    query: string,
    repo?: string,
    caller: { subject: string; tier: CallerTier } = { subject: "internal", tier: "internal" }
  ) {
    const rl = await checkRateLimit(this.env, caller.subject, caller.tier);
    if (!rl.allowed) return { ok: false, error: "RATE_LIMIT_EXCEEDED", limit: rl.limit };
    const data = await searchSymbolsFTS5(this.env.CODE_GRAPH_DB, query, repo);
    return { ok: true, data };
  }

  async getRepoTopologyImpact(
    repo: string,
    maxHops?: number,
    caller: { subject: string; tier: CallerTier } = { subject: "internal", tier: "internal" }
  ) {
    const rl = await checkRateLimit(this.env, caller.subject, caller.tier);
    if (!rl.allowed) return { ok: false, error: "RATE_LIMIT_EXCEEDED", limit: rl.limit };
    const data = await getRepoTopologyImpact(this.env.CODE_GRAPH_DB, repo, maxHops);
    return { ok: true, data };
  }

  async exportArchitectureGraph(format: "json" = "json") {
    if (format !== "json") {
      return { ok: false, error: "UNSUPPORTED_FORMAT" };
    }
    const data = await exportArchitectureGraph(this.env.CODE_GRAPH_DB);
    return { ok: true, data };
  }
  async exportTaskHubArchitectureGraph() {
    return this.exportArchitectureGraph("json");
  }


  async invalidateRepoCache(repoName: string) {
    const list = await this.env.CODE_GRAPH_KV.list({ prefix: `cg:blast:${repoName}:` });
    await Promise.all(list.keys.map((k) => this.env.CODE_GRAPH_KV.delete(k.name)));
    logStructured("info", "cache_invalidated", { repoName, keysDeleted: list.keys.length });
    return { ok: true, repoName, keysDeleted: list.keys.length };
  }
}

export default {
  async fetch(request: Request, env: Env): Promise<Response> {
    const url = new URL(request.url);
    if (url.pathname === "/health") {
      return Response.json({
        status: "ok",
        service: "metarang-code-graph",
        schema_version: env.SCHEMA_VERSION,
        tier: "cloudflare-free-d1-fts5",
      });
    }
    if (url.pathname === "/internal/alert-test" && request.method === "POST") {
      await notifyBaleCritical(env, "code-graph", "Health ping from code-graph Worker");
      return Response.json({ ok: true });
    }
    return Response.json(
      { error: "Direct public access disabled. Connect via https://mcp.metarang.com/mcp" },
      { status: 403 }
    );
  },
};
