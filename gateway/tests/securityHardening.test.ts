import { describe, expect, it } from "vitest";
import { enforceContextLimits } from "../src/graph/contextGovernor.js";
import { sanitizeFts5Query } from "../src/graph/d1Queries.js";
import { clampGraphParam, isPayloadWithinBudget, verifyConstantTimeBearer } from "../src/middleware/authGuard.js";
import { checkRateLimit } from "../src/middleware/rateLimiter.js";
import type { Env } from "../src/types/env.js";

function makeMockEnv(overrides: Partial<Env> = {}, store: Map<string, string> = new Map()): Env {
  return {
    CODE_GRAPH_KV: {
      get: async (k: string) => (store.has(k) ? store.get(k)! : null),
      put: async (k: string, v: string) => {
        store.set(k, v);
      },
      delete: async (k: string) => {
        store.delete(k);
      },
      list: async () => ({ keys: [] }),
    } as unknown as KVNamespace,
    CODE_GRAPH_DB: {} as unknown as D1Database,
    PUBLIC_RATE_LIMIT_PER_MIN: "2",
    INTERNAL_RATE_LIMIT_PER_MIN: "5",
    CACHE_TTL_SECONDS: "300",
    SCHEMA_VERSION: "1.0.0",
    INTERNAL_API_TOKEN: "metarang-super-secret-token-2026",
    ...overrides,
  } as Env;
}

describe("SEC-CG-01 fail-closed KV rateLimiter", () => {
  it("fails closed when configured rate limit is NaN, zero, or negative", async () => {
    for (const bad of ["not-a-number", "0", "-10"]) {
      const env = makeMockEnv({ PUBLIC_RATE_LIMIT_PER_MIN: bad });
      const res = await checkRateLimit(env, "caller-a", "public", 1_700_000_000_000);
      expect(res.allowed).toBe(false);
      expect(res.limit).toBe(0);
    }
  });

  it("enforces deterministic fixed-window quota and fails closed on corrupted counter", async () => {
    const store = new Map<string, string>();
    const env = makeMockEnv({ PUBLIC_RATE_LIMIT_PER_MIN: "2" }, store);
    const t0 = 1_700_000_010_000;
    expect((await checkRateLimit(env, "user/1", "public", t0)).allowed).toBe(true);
    expect((await checkRateLimit(env, "user/1", "public", t0 + 100)).allowed).toBe(true);
    expect((await checkRateLimit(env, "user/1", "public", t0 + 200)).allowed).toBe(false);

    const corruptStore = new Map<string, string>([[`rl:public:corrupt:${Math.floor(t0 / 60_000)}`, "NaN"]]);
    const corruptEnv = makeMockEnv({ PUBLIC_RATE_LIMIT_PER_MIN: "5" }, corruptStore);
    expect((await checkRateLimit(corruptEnv, "corrupt", "public", t0)).allowed).toBe(false);
  });
});

describe("SEC-CG-03 FTS5 MATCH literal token sanitization", () => {
  it("strips FTS5 boolean/column operators and quotes identifiers as literals", () => {
    expect(sanitizeFts5Query('getBlastRadius OR NEAR(a, b) -drop * ^ : NOT secret')).toBe(
      '"getBlastRadius" "a" "b" "drop" "secret"'
    );
    expect(sanitizeFts5Query("OR NOT AND NEAR *** ---")).toBe("");
  });
});

describe("SEC-CG-04 constant-time bearer auth & contextGovernor clamping", () => {
  it("verifies constant-time bearer token and fails closed on missing or short secret", () => {
    const secret = "metarang-super-secret-token-2026";
    expect(verifyConstantTimeBearer(`Bearer ${secret}`, secret)).toBe(true);
    expect(verifyConstantTimeBearer("Bearer wrong-token-value-2026", secret)).toBe(false);
    expect(verifyConstantTimeBearer(`Bearer ${secret}`, undefined)).toBe(false);
    expect(verifyConstantTimeBearer(`Bearer ${secret}`, "short")).toBe(false);
    expect(clampGraphParam("repo\u0000name")).toBe("reponame");
  });

  it("clamps non-finite depth/limit budgets and oversized HTTP payloads", () => {
    expect(enforceContextLimits(Number.NaN, 2, 4, 50)).toEqual({ hops: 2, maxNodes: 50 });
    expect(enforceContextLimits(999, 2, 4, 9999)).toEqual({ hops: 4, maxNodes: 100 });
    expect(enforceContextLimits(-5, 2, 4, -20)).toEqual({ hops: 1, maxNodes: 40 });
    const bigReq = new Request("https://example.com/internal/alert-test", {
      method: "POST",
      headers: { "content-length": "99999" },
    });
    expect(isPayloadWithinBudget(bigReq)).toBe(false);
  });
});
