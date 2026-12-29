export interface ContextLimits {
  hops: number;
  maxNodes: number;
}

const ABS_MAX_HOPS = 6;
const ABS_MAX_NODES = 100;
const MAX_SIG_CHARS = 240;
const MAX_DOC_CHARS = 240;

export function enforceContextLimits(
  requestedHops?: number,
  defaultHops = 2,
  hardMaxHops = 4,
  maxNodes = 40
): ContextLimits {
  const safeCapHops = Number.isFinite(hardMaxHops) && hardMaxHops >= 1 ? Math.min(ABS_MAX_HOPS, Math.floor(hardMaxHops)) : 4;
  const safeDefault = Number.isFinite(defaultHops) && defaultHops >= 1 ? Math.min(safeCapHops, Math.floor(defaultHops)) : 2;
  const hops =
    requestedHops === undefined || typeof requestedHops !== "number" || !Number.isFinite(requestedHops)
      ? safeDefault
      : Math.max(1, Math.min(Math.floor(requestedHops), safeCapHops));
  const boundedNodes =
    Number.isFinite(maxNodes) && maxNodes >= 1 ? Math.min(ABS_MAX_NODES, Math.max(1, Math.floor(maxNodes))) : 40;
  return { hops, maxNodes: boundedNodes };
}

export interface SlicedSymbol {
  id: string;
  repo: string;
  file_line: string;
  name: string;
  kind: string;
  signature: string;
  docstring: string;
}

export function sliceSymbolRow(row: Record<string, unknown>): SlicedSymbol {
  const doc = String(row.docstring ?? "").trim();
  const sig = String(row.signature ?? "").slice(0, MAX_SIG_CHARS);
  const sLine = Number(row.start_line ?? 0);
  const eLine = Number(row.end_line ?? 0);
  const startSafe = Number.isFinite(sLine) && sLine >= 0 ? Math.floor(sLine) : 0;
  const endSafe = Number.isFinite(eLine) && eLine >= 0 ? Math.floor(eLine) : 0;
  return {
    id: String(row.id ?? "").slice(0, 128),
    repo: String(row.repo_id ?? "").slice(0, 64),
    file_line: `${String(row.file_path ?? "").slice(0, 256)}:${startSafe}-${endSafe}`,
    name: String(row.qualified_name ?? row.name ?? "").slice(0, 256),
    kind: String(row.kind ?? "symbol").slice(0, 32),
    signature: sig,
    docstring: doc.length > MAX_DOC_CHARS ? `${doc.slice(0, MAX_DOC_CHARS - 3)}...` : doc,
  };
}
