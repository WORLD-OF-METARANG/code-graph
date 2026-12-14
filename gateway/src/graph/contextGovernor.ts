export interface ContextLimits {
  hops: number;
  maxNodes: number;
}

export function enforceContextLimits(
  requestedHops?: number,
  defaultHops = 2,
  hardMaxHops = 4,
  maxNodes = 40
): ContextLimits {
  const hops =
    requestedHops === undefined || Number.isNaN(requestedHops)
      ? defaultHops
      : Math.max(1, Math.min(Math.floor(requestedHops), hardMaxHops));

  return { hops, maxNodes };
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
  return {
    id: String(row.id),
    repo: String(row.repo_id),
    file_line: `${String(row.file_path)}:${String(row.start_line)}-${String(row.end_line)}`,
    name: String(row.qualified_name ?? row.name),
    kind: String(row.kind),
    signature: String(row.signature),
    docstring: doc.length > 240 ? `${doc.slice(0, 237)}...` : doc,
  };
}
