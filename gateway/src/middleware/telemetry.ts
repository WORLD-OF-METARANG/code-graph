import type { Env } from "../types/env.js";

export function logStructured(
  level: "info" | "warn" | "error",
  event: string,
  meta: Record<string, unknown> = {}
): void {
  console.log(
    JSON.stringify({
      ts: new Date().toISOString(),
      service: "metarang-code-graph",
      level,
      event,
      ...meta,
    })
  );
}

export async function notifyBaleCritical(
  env: Env,
  repoName: string,
  message: string,
  meta?: Record<string, unknown>
): Promise<void> {
  try {
    await env.BALE_ROUTER.notifyRepo(repoName, message, meta);
  } catch (err) {
    logStructured("error", "bale_router_rpc_failed", {
      repoName,
      error: err instanceof Error ? err.message : String(err),
    });
  }
}
