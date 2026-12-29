import type { CallerTier, Env } from "../types/env.js";

const MAX_ALLOWED_PER_MIN = 10_000;
const WINDOW_MS = 60_000;

export function sanitizeRateSubject(subject: string): string {
  const cleaned = String(subject ?? "")
    .trim()
    .replace(/[^a-zA-Z0-9_.:@-]/g, "_")
    .slice(0, 64);
  return cleaned || "anonymous";
}

export async function checkRateLimit(
  env: Env,
  subject: string,
  tier: CallerTier,
  nowMs: number = Date.now()
): Promise<{ allowed: boolean; limit: number; remaining: number }> {
  if (!env || !env.CODE_GRAPH_KV || (tier !== "internal" && tier !== "public")) {
    return { allowed: false, limit: 0, remaining: 0 };
  }
  const rawCfg = tier === "internal" ? (env.INTERNAL_RATE_LIMIT_PER_MIN ?? "300") : (env.PUBLIC_RATE_LIMIT_PER_MIN ?? "60");
  const parsedLimit = Number(rawCfg);
  if (!Number.isFinite(parsedLimit) || parsedLimit <= 0 || !Number.isFinite(nowMs) || nowMs <= 0) {
    return { allowed: false, limit: 0, remaining: 0 };
  }
  const limit = Math.min(MAX_ALLOWED_PER_MIN, Math.floor(parsedLimit));
  if (limit <= 0) {
    return { allowed: false, limit: 0, remaining: 0 };
  }

  const windowBucket = Math.floor(nowMs / WINDOW_MS);
  const key = `rl:${tier}:${sanitizeRateSubject(subject)}:${windowBucket}`;
  try {
    const rawCurrent = await env.CODE_GRAPH_KV.get(key);
    const current = rawCurrent === null ? 0 : Number(rawCurrent);
    if (!Number.isFinite(current) || current < 0 || !Number.isInteger(current)) {
      return { allowed: false, limit, remaining: 0 };
    }
    if (current >= limit) {
      return { allowed: false, limit, remaining: 0 };
    }
    const nextCount = current + 1;
    await env.CODE_GRAPH_KV.put(key, String(nextCount), { expirationTtl: 120 });
    return { allowed: true, limit, remaining: Math.max(0, limit - nextCount) };
  } catch {
    return { allowed: false, limit, remaining: 0 };
  }
}
