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
import { clampGraphParam, isPayloadWithinBudget, verifyConstantTimeBearer } from "./middleware/authGuard.js";
import { checkRateLimit } from "./middleware/rateLimiter.js";
import { logStructured, notifyBaleCritical } from "./middleware/telemetry.js";

export class CodeGraphRPC extends WorkerEntrypoint<Env> {
  async getBlastRadius(
    repo: string,
    symbolOrFile: string,
    maxHops?: number,
    caller: { subject: string; tier: CallerTier } = { subject: "internal", tier: "internal" }
  ) {
    const rl = await checkRateLimit(this.env, caller.subject, caller.tier);
    if (!rl.allowed) return { ok: false, error: "RATE_LIMIT_EXCEEDED", limit: rl.limit };
    const cleanRepo = clampGraphParam(repo, 64);
    const cleanTarget = clampGraphParam(symbolOrFile, 160);
    const safeHops = typeof maxHops === "number" && Number.isFinite(maxHops) ? Math.min(6, Math.max(1, Math.floor(maxHops))) : 2;
    const cacheKey = `cg:blast:${cleanRepo}:${cleanTarget}:${safeHops}`;
    const cached = await this.env.CODE_GRAPH_KV.get(cacheKey, "json");
    if (cached) return { ok: true, cached: true, data: cached };
    const data = await getBlastRadius(this.env.CODE_GRAPH_DB, cleanRepo, cleanTarget, safeHops);
    const ttl = Number(this.env.CACHE_TTL_SECONDS || 300);
    await this.env.CODE_GRAPH_KV.put(cacheKey, JSON.stringify(data), {
      expirationTtl: Number.isFinite(ttl) && ttl >= 60 ? Math.min(3600, Math.floor(ttl)) : 300,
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
    return { ok: true, data: await traceCallChain(this.env.CODE_GRAPH_DB, clampGraphParam(symbol), depth) };
  }

  async findSymbolReferences(
    symbol: string,
    caller: { subject: string; tier: CallerTier } = { subject: "internal", tier: "internal" }
  ) {
    const rl = await checkRateLimit(this.env, caller.subject, caller.tier);
    if (!rl.allowed) return { ok: false, error: "RATE_LIMIT_EXCEEDED", limit: rl.limit };
    return { ok: true, data: await findSymbolReferences(this.env.CODE_GRAPH_DB, clampGraphParam(symbol)) };
  }

  async searchSymbols(
    query: string,
    repo?: string,
    caller: { subject: string; tier: CallerTier } = { subject: "internal", tier: "internal" }
  ) {
    const rl = await checkRateLimit(this.env, caller.subject, caller.tier);
    if (!rl.allowed) return { ok: false, error: "RATE_LIMIT_EXCEEDED", limit: rl.limit };
    return { ok: true, data: await searchSymbolsFTS5(this.env.CODE_GRAPH_DB, clampGraphParam(query, 128), repo ? clampGraphParam(repo, 64) : undefined) };
  }

  async getRepoTopologyImpact(
    repo: string,
    maxHops?: number,
    caller: { subject: string; tier: CallerTier } = { subject: "internal", tier: "internal" }
  ) {
    const rl = await checkRateLimit(this.env, caller.subject, caller.tier);
    if (!rl.allowed) return { ok: false, error: "RATE_LIMIT_EXCEEDED", limit: rl.limit };
    return { ok: true, data: await getRepoTopologyImpact(this.env.CODE_GRAPH_DB, clampGraphParam(repo, 64), maxHops) };
  }

  async exportArchitectureGraph(format: "json" = "json") {
    if (format !== "json") return { ok: false, error: "UNSUPPORTED_FORMAT" };
    return { ok: true, data: await exportArchitectureGraph(this.env.CODE_GRAPH_DB) };
  }

  async exportTaskHubArchitectureGraph() {
    return this.exportArchitectureGraph("json");
  }

  async invalidateRepoCache(repoName: string) {
    const cleanRepo = clampGraphParam(repoName, 64);
    if (!cleanRepo) return { ok: false, error: "INVALID_REPO_NAME", keysDeleted: 0 };
    const list = await this.env.CODE_GRAPH_KV.list({ prefix: `cg:blast:${cleanRepo}:` });
    await Promise.all(list.keys.map((k) => this.env.CODE_GRAPH_KV.delete(k.name)));
    logStructured("info", "cache_invalidated", { repoName: cleanRepo, keysDeleted: list.keys.length });
    return { ok: true, repoName: cleanRepo, keysDeleted: list.keys.length };
  }
}

export default {
  async fetch(request: Request, env: Env): Promise<Response> {
    if (!isPayloadWithinBudget(request)) {
      return Response.json({ error: "Payload exceeds 16KB gateway limit" }, { status: 413 });
    }
    const url = new URL(request.url);
    if (url.pathname === "/health" && request.method === "GET") {
      return Response.json({ status: "ok", service: "metarang-code-graph", schema_version: env.SCHEMA_VERSION, tier: "cloudflare-free-d1-fts5" });
    }
    if (url.pathname === "/internal/alert-test" && request.method === "POST") {
      if (!verifyConstantTimeBearer(request.headers.get("Authorization"), env.INTERNAL_API_TOKEN)) {
        return Response.json({ error: "Unauthorized internal route" }, { status: 401 });
      }
      await notifyBaleCritical(env, "code-graph", "Health ping from code-graph Worker");
      return Response.json({ ok: true });
    }
    return Response.json({ error: "Direct public access disabled. Connect via https://mcp.metarang.com/mcp" }, { status: 403 });
  },
};
