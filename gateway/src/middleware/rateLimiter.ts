import type { CallerTier, Env } from "../types/env.js";

export async function checkRateLimit(
  env: Env,
  subjectKey: string,
  tier: CallerTier
): Promise<{ allowed: boolean; limit: number; remaining: number }> {
  const limit =
    tier === "internal"
      ? Number(env.INTERNAL_RATE_LIMIT_PER_MIN || 300)
      : Number(env.PUBLIC_RATE_LIMIT_PER_MIN || 30);

  const windowBucket = Math.floor(Date.now() / 60_000);
  const kvKey = `rl:${tier}:${subjectKey}:${windowBucket}`;

  const currentRaw = await env.CODE_GRAPH_KV.get(kvKey);
  const current = currentRaw ? Number(currentRaw) : 0;

  if (current >= limit) {
    return { allowed: false, limit, remaining: 0 };
  }

  await env.CODE_GRAPH_KV.put(kvKey, String(current + 1), { expirationTtl: 120 });
  return { allowed: true, limit, remaining: Math.max(0, limit - (current + 1)) };
}
