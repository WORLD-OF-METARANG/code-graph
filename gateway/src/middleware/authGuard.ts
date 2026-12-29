const MAX_HTTP_BODY_BYTES = 16_384;
const MIN_SECRET_LENGTH = 12;

export function verifyConstantTimeBearer(
  authHeader: string | null | undefined,
  expectedSecret: string | undefined
): boolean {
  if (typeof expectedSecret !== "string" || expectedSecret.trim().length < MIN_SECRET_LENGTH) {
    return false;
  }
  if (typeof authHeader !== "string" || !authHeader.startsWith("Bearer ")) {
    return false;
  }
  const provided = authHeader.slice("Bearer ".length).trim();
  const secret = expectedSecret.trim();
  if (!provided) {
    return false;
  }
  const enc = new TextEncoder();
  const a = enc.encode(provided);
  const b = enc.encode(secret);
  const maxLen = Math.max(a.length, b.length);
  let diff = a.length ^ b.length;
  for (let i = 0; i < maxLen; i += 1) {
    diff |= (a[i] ?? 0) ^ (b[i] ?? 0);
  }
  return diff === 0;
}

export function clampGraphParam(raw: unknown, maxLen = 160): string {
  return String(raw ?? "")
    .replace(/[\u0000-\u001f\u007f]/g, "")
    .trim()
    .slice(0, maxLen);
}

export function isPayloadWithinBudget(request: Request, maxBytes = MAX_HTTP_BODY_BYTES): boolean {
  const lenHeader = request.headers.get("content-length");
  if (lenHeader === null) return true;
  const parsed = Number(lenHeader);
  return Number.isFinite(parsed) && parsed >= 0 && parsed <= maxBytes;
}
