<!-- METARANG-7LANG-HEADER-START -->
<!-- METARANG-DOC-REV: 2026-12-20T20:34:06Z | 695573dbb0a5 -->
<div itemscope itemtype="https://schema.org/SoftwareSourceCode">
  <meta itemprop="name" content="WORLD-OF-METARANG / code-graph" />
  <meta itemprop="codeRepository" content="https://github.com/WORLD-OF-METARANG/code-graph" />
  <meta itemprop="programmingLanguage" content="Go, TypeScript, SQLite D1, FTS5" />
  <meta itemprop="license" content="https://www.gnu.org/licenses/agpl-3.0" />
  <meta itemprop="version" content="AUDIT-v2026.12.19-R3" />
  <meta itemprop="inLanguage" content="en-US" />
</div>

![Audit Version](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-audit-version.svg) ![Org Repo Readiness](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-stability.svg) ![8 Operational Flows](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-operational-flows.svg)

**Official Languages (7/7):** [English](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/README.md) · [فارسی](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.fa.md) · [العربية](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.ar.md) · [Русский](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.ru.md) · [简体中文](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.zh.md) · [Türkçe](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.tr.md) · [日本語](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.ja.md)

> **Architectural Role (`ai-mcp-graph` · `REPO-009`):** Polyrepo AST symbol indexer, cross-repository blast-radius engine, `task-hub` 3D architecture graph exporter (`ArchitectureGraphV2`), and private Cloudflare D1/FTS5 edge RPC gateway (`CodeGraphRPC`) for the active **WORLD-OF-METARANG** (currently 41, governed dynamically via `task-hub/schema/repo-registry.json`) ecosystem.
<!-- METARANG-7LANG-HEADER-END -->

# WORLD-OF-METARANG / `code-graph` (`REPO-009`)

Official serverless **Polyrepo Codebase Knowledge Graph, Ephemeral PR Blast-Radius Engine & Edge RPC Service** (`metarang-code-graph`) for the active **WORLD-OF-METARANG** (currently 41, governed dynamically via `task-hub/schema/repo-registry.json`) open-source metaverse (`GNU AGPL-3.0-only`), architected for autonomous AI agents, pre-merge refactor safety, and `100M+` concurrent ecosystem scale on Cloudflare Workers Free Tier + GitHub Actions.

---

## 1. Architectural Role & 4D Governance Taxonomy

`WORLD-OF-METARANG/code-graph` (`REPO-009`) pairs a zero-dependency **Go 1.23** concurrent AST/contract scanner (`indexer/`) with a **TypeScript Cloudflare Worker** (`gateway/`, `metarang-code-graph`) serving **D1 SQLite** recursive CTEs, **FTS5 BM25** search, **KV** caching/rate limiting, optional **Workers AI**, and private **Service Bindings** (`CodeGraphRPC` / `BaleRouterRPC`). All values below are verified against baseline commit `819c3c1ae5a56a0af420f0f1dc61c61dd6a4d7c5` (`AUDIT-v2026.12.19-R3`).

| Governance Dimension | Verified Ground-Truth Value | Evidence Source |
| :--- | :--- | :--- |
| **Repository ID & Slug** | `REPO-009` · `WORLD-OF-METARANG/code-graph` | `audit-engine/catalog/index-40-repos.json` |
| **Science Branch** | `ai-mcp-graph` (`stage3-ai-mcp`, DNA group: `Edge Nervous System`) | `technical-analysis.json` (`2.3.0`) |
| **Execution Plane** | `Edge-Worker` (`cloudflare-edge-worker`) + GitHub Actions Go CLI | `gateway/wrangler.toml`, `metarang.dna.json` |
| **Criticality & Readiness** | `Tier-1-Mission-Critical` · **`81%`** (`AUDIT-v2026.12.19-R3`) | `FORENSIC_DOSSIER.md` |
| **Baseline Commit SHA** | `819c3c1ae5a56a0af420f0f1dc61c61dd6a4d7c5` (`origin/main`) | `git rev-parse origin/main` |
| **Codebase Footprint** | `45` files (`0` `.pyc`) · `1,702` source/workflow LOC (`1,947` total LOC) | Deterministic Git + AST scan |
| **Symbols & Tests** | **`51`** AST/workflow symbols · **`7`** tests in **`6`** test files (`245` LOC) | `code-graph.symbols.json` |
| **Primary Stack** | Go 1.23 stdlib, TypeScript 5.8, D1/FTS5 (`.md(16), .go(10), .ts(8), .json(5), .yml(5)`) | `go.mod`, `gateway/package.json` |
| **License & Owner** | `AGPL-3.0-only` · `@hosseinqadiri` (`HM-2000001`) | `LICENSE`, `.github/CODEOWNERS` |
| **Atomic-Lock Peers** | `ai-mcp-server`, `task-hub`, `repo-topology`, `ci-actions`, `github-bale-router`, `audit-engine` | Cross-repo RPC & workflow audit |
| **Consumed Domains** | `api.github.com` (App `6097802`), `tapi.bale.ai` (`BaleRouterRPC`) | `incremental-index.yml`, `telemetry.ts` |

---

## 2. Cross-Repository Architecture & Execution Topology

`code-graph` separates heavy polyrepo parsing from edge query serving across two stateless planes:

1. **Ephemeral Go 1.23 Indexing Plane (`indexer/`):** Zero external Go dependencies. Concurrently scans `.go` (`go/parser` + `go/ast`), `.ts`/`.tsx`, `.proto`, and `.sol` sources, hashes SHA-256 symbol IDs (`sym_<16-hex>`), links 4 cross-repo tiers (gRPC/Proto, Solidity/ABI, REST/OpenAPI, SDK exports), runs in-memory PR blast-radius overlays (`ComputeEphemeralOverlayWithPeers`), and exports `ArchitectureGraphV2` (`2.0.0`) from `repo-topology`.
2. **Private Edge RPC Plane (`gateway/`):** Worker `metarang-code-graph` sets `workers_dev = false` (public HTTP returns `403`), exposing `CodeGraphRPC` (`WorkerEntrypoint`) over Cloudflare Service Bindings to `ai-mcp-server`. Bounded D1 recursive CTEs (`default: 2`, `max: 4` hops, `max 40` nodes) and FTS5 BM25 search run on `CODE_GRAPH_DB`, governed by `contextGovernor.ts`, `CODE_GRAPH_KV`, and `BaleRouterRPC`.

### System Architecture Flowchart

```mermaid
flowchart LR
  subgraph SRC["Polyrepo Sources"]
    REPOS["41 Active Public Repos\n(Go · TS · Proto · Sol)"]
    TOPO["repo-topology\n(repos.json · edges.json)"]
    DNA["metarang.dna.json\n(atomic_lock_peers)"]
  end

  subgraph IDX["Go 1.23 Indexer (GitHub Actions)"]
    SCAN["scanner.go\nScanRepositoryConcurrent"]
    LINK["pipeline.go\nRunCrossRepoPipeline"]
    OVER["pr_blast_radius.go\nComputeEphemeralOverlay"]
    EXP["taskhub_graph.go\nBuildGraphFromTopologyDir"]
  end

  subgraph EDGE["Cloudflare Worker (metarang-code-graph)"]
    D1[("D1 SQLite + FTS5\nrepos · files · symbols · edges\nsymbols_fts · repo_topology_edges")]
    KV[("KV Namespace\nBlast Cache & Rate Limits")]
    RPC["CodeGraphRPC\n(WorkerEntrypoint)"]
    GOV["contextGovernor.ts\nBounds & SlicedSymbol"]
  end

  subgraph CONS["Ecosystem Consumers"]
    MCP["ai-mcp-server\n(/mcp & /mcp/dev)"]
    HUB["task-hub\n(3D ArchitectureGraphV2)"]
    BALE["github-bale-router\n(BaleRouterRPC)"]
    CI["ci-actions@v2\n(PR Gate)"]
  end

  REPOS --> SCAN --> LINK --> OVER --> CI
  DNA --> OVER
  TOPO --> EXP --> HUB
  LINK -. "Planned D1 Batch SQL (MR-CG-04)" .-> D1
  D1 <--> RPC
  KV <--> RPC
  RPC <--> GOV
  MCP <-->|"Service Binding"| RPC
  RPC -->|"notifyRepo"| BALE
  RPC -->|"exportTaskHubArchitectureGraph"| HUB
```

### Runtime RPC & Ephemeral PR Alert Sequence

```mermaid
sequenceDiagram
  autonumber
  participant Agent as ai-mcp-server / AI Agent
  participant RPC as CodeGraphRPC (index.ts)
  participant KV as checkRateLimit / Cache (KV)
  participant D1 as d1Queries.ts (D1 SQLite)
  participant Gov as contextGovernor.ts
  participant Bale as BaleRouterRPC

  Agent->>RPC: getBlastRadius(repo, symbolOrFile, maxHops, caller)
  RPC->>KV: checkRateLimit(env, caller.subject, caller.tier)
  alt Limit exceeded
    KV-->>RPC: { allowed: false, limit }
    RPC-->>Agent: { ok: false, error: "RATE_LIMIT_EXCEEDED" }
  else Allowed
    RPC->>KV: get("cg:blast:...")
    alt Cache hit
      KV-->>RPC: cached JSON
      RPC-->>Agent: { ok: true, cached: true, data }
    else Cache miss
      RPC->>D1: getBlastRadius(CODE_GRAPH_DB, repo, symbolOrFile, maxHops)
      D1->>Gov: enforceContextLimits(requestedHops, 2, 4, 40)
      D1->>D1: Recursive CTE on symbols + files + edges
      D1->>Gov: sliceSymbolRow(row) (240-char cap)
      D1-->>RPC: { seed, hops, truncated, impacted_repos, nodes }
      RPC->>KV: put(cacheKey, JSON, ttl=300s)
      RPC-->>Agent: { ok: true, cached: false, data }
    end
  end
  Agent->>RPC: POST /internal/alert-test (or error hook)
  RPC->>Bale: notifyBaleCritical -> notifyRepo("code-graph", msg)
  Bale-->>RPC: { ok: true, repo, chat_id }
```

---

## 3. Codebase Anatomy & Complete Exported Symbols Table (All 51 Symbols)

Directory layout: `indexer/` (Go 1.23 AST scanner, 4-tier linker, PR overlay, topology exporter), `gateway/` (Cloudflare Worker RPC gateway, D1 migrations, Vitest tests), `.github/workflows/` (5 CI/CD workflows), and `docs/` (issues & task handoffs). All **51** symbols from `code-graph/snapshots/repos/code-graph.symbols.json` (`819c3c1ae5a56a0af420f0f1dc61c61dd6a4d7c5`):

| # | Location | Symbol | Kind | Role |
| :-: | :--- | :--- | :--- | :--- |
| 1 | `.github/workflows/deploy-worker.yml:1` | `Deploy Cloudflare Worker & D1 Migrations` | `workflow` | Tests, migrates D1, deploys `gateway/` |
| 2 | `.github/workflows/incremental-index.yml:1` | `Incremental Code-Graph Indexer` | `workflow` | Public-repo gate (App `6097802`) + Go indexer |
| 3 | `.github/workflows/metarang-core.yml:1` | `MetaRang Unified Governance & CI` | `workflow` | Invokes `ci-actions@v2` reusable gates |
| 4 | `.github/workflows/nightly-self-heal.yml:1` | `Nightly Self-Healing Graph Sync` | `workflow` | Daily `02:00 UTC` graph export check |
| 5 | `.github/workflows/pr-blast-radius-gate.yml:1` | `Code-Graph CI & Ephemeral PR Blast-Radius Gate` | `workflow` | Go race tests, `pr-overlay`, gateway CI |
| 6 | `gateway/src/graph/contextGovernor.ts:1` | `ContextLimits` | `interface` | `{ hops, maxNodes }` limit contract |
| 7 | `gateway/src/graph/contextGovernor.ts:6` | `enforceContextLimits` | `function` | Clamps hops `1..4` (default `2`) |
| 8 | `gateway/src/graph/contextGovernor.ts:20` | `SlicedSymbol` | `interface` | Compact LLM-safe symbol payload DTO |
| 9 | `gateway/src/graph/contextGovernor.ts:30` | `sliceSymbolRow` | `function` | Maps D1 row with 240-char docstring cap |
| 10 | `gateway/src/graph/d1Queries.ts:4` | `getBlastRadius` | `function` | Reverse CTE computing impacted repos |
| 11 | `gateway/src/graph/d1Queries.ts:64` | `traceCallChain` | `function` | Forward CTE tracing outbound calls |
| 12 | `gateway/src/graph/d1Queries.ts:116` | `findSymbolReferences` | `function` | Direct inbound symbol references (`LIMIT 40`) |
| 13 | `gateway/src/graph/d1Queries.ts:136` | `searchSymbolsFTS5` | `function` | FTS5 BM25 full-text search (`LIMIT 25`) |
| 14 | `gateway/src/graph/d1Queries.ts:171` | `getRepoTopologyImpact` | `function` | Recursive CTE on `repo_topology_edges` |
| 15 | `gateway/src/graph/d1Queries.ts:217` | `exportArchitectureGraph` | `function` | Builds `ArchitectureGraphV2` (`2.0.0`) from D1 |
| 16 | `gateway/src/index.ts:18` | `CodeGraphRPC` | `class` | `WorkerEntrypoint<Env>` (all 8 RPC methods) |
| 17 | `gateway/src/index.ts:84` | `CodeGraphRPC.exportArchitectureGraph` | `rpc_method` | Exports JSON `ArchitectureGraphV2` |
| 18 | `gateway/src/index.ts:91` | `CodeGraphRPC.exportTaskHubArchitectureGraph` | `rpc_method` | `task-hub` 3D viewer export alias |
| 19 | `gateway/src/index.ts:96` | `CodeGraphRPC.invalidateRepoCache` | `rpc_method` | Prefix-deletes `cg:blast:<repo>:` KV keys |
| 20 | `gateway/src/index.ts:105` | `CodeGraphRPC.fetch` | `rpc_method` | HTTP `/health`, `/internal/alert-test`, `403` |
| 21 | `gateway/src/middleware/rateLimiter.ts:3` | `checkRateLimit` | `function` | 1-minute KV bucket rate limiter |
| 22 | `gateway/src/middleware/telemetry.ts:3` | `logStructured` | `function` | Structured JSON logger (`metarang-code-graph`) |
| 23 | `gateway/src/middleware/telemetry.ts:19` | `notifyBaleCritical` | `function` | Calls `BALE_ROUTER.notifyRepo(...)` |
| 24 | `gateway/src/types/env.ts:1` | `BaleRouterRPC` | `interface` | Service Binding contract for Bale alerts |
| 25 | `gateway/src/types/env.ts:9` | `Env` | `interface` | Worker D1/KV/AI/Service bindings & vars |
| 26 | `gateway/src/types/env.ts:24` | `CallerTier` | `type` | `"public" \| "internal"` caller tier |
| 27 | `gateway/src/types/env.ts:26` | `ArchitectureGraphV2` | `interface` | `schema_version: "2.0.0"` graph contract |
| 28 | `indexer/cmd/codegraph-indexer/main.go:17` | `dnaGuardDoc` | `struct` | Parses `atomic_lock_peers` from DNA JSON |
| 29 | `indexer/cmd/codegraph-indexer/main.go:23` | `defaultSeedGraph` | `function` | 6-node / 4-edge fallback seed graph |
| 30 | `indexer/cmd/codegraph-indexer/main.go:41` | `main` | `function` | CLI router (`export`, `incremental`, `full`, `pr-overlay`) |
| 31 | `indexer/internal/exporter/taskhub_graph.go:14` | `topologyRepoEntry` | `struct` | `repos.json` entry model |
| 32 | `indexer/internal/exporter/taskhub_graph.go:22` | `topologyReposWrapper` | `struct` | `{ repositories: [...] }` fallback wrapper |
| 33 | `indexer/internal/exporter/taskhub_graph.go:26` | `topologyEdgeEntry` | `struct` | `edges.json` entry model |
| 34 | `indexer/internal/exporter/taskhub_graph.go:33` | `topologyEdgesDoc` | `struct` | Root `{ edges: [...] }` document |
| 35 | `indexer/internal/exporter/taskhub_graph.go:38` | `MapDomainLayerToGraphLayer` | `function` | Maps layers to `core/edge/external/repos` |
| 36 | `indexer/internal/exporter/taskhub_graph.go:59` | `MapRelationToCycle` | `function` | Maps relations to `i18n/ci/ai-qa/task/runtime` |
| 37 | `indexer/internal/exporter/taskhub_graph.go:75` | `formatLabel` | `function` | Converts repo slug to Title Case label |
| 38 | `indexer/internal/exporter/taskhub_graph.go:89` | `BuildGraphFromTopologyDir` | `function` | Loads, deduplicates, sorts topology graph |
| 39 | `indexer/internal/exporter/taskhub_graph.go:172` | `WriteArchitectureGraphV2` | `function` | Writes `ArchitectureGraphV2` (`0600`) JSON |
| 40 | `indexer/internal/linker/pipeline.go:14` | `RunCrossRepoPipeline` | `function` | 4-tier cross-repo symbol linker |
| 41 | `indexer/internal/model/graph.go:4` | `RepoNode` | `struct` | `task-hub` v2.0.0 node struct |
| 42 | `indexer/internal/model/graph.go:13` | `RepoEdge` | `struct` | `task-hub` v2.0.0 edge struct |
| 43 | `indexer/internal/model/graph.go:20` | `ArchitectureGraphV2` | `struct` | Top-level Go export document |
| 44 | `indexer/internal/model/graph.go:27` | `Symbol` | `struct` | Indexed AST/contract symbol model |
| 45 | `indexer/internal/model/graph.go:41` | `Edge` | `struct` | Directed symbol/repo edge (`Tier 1..4`) |
| 46 | `indexer/internal/overlay/pr_blast_radius.go:11` | `PRImpactReport` | `struct` | Ephemeral PR blast-radius report DTO |
| 47 | `indexer/internal/overlay/pr_blast_radius.go:24` | `ComputeEphemeralOverlay` | `function` | Wrapper calling `ComputeEphemeralOverlayWithPeers` (`L29`) |
| 48 | `indexer/internal/scanner/scanner.go:28` | `makeSymbolID` | `function` | Deterministic SHA-256 `sym_<16-hex>` ID |
| 49 | `indexer/internal/scanner/scanner.go:34` | `ScanRepositoryConcurrent` | `function` | Concurrent multi-language AST/regex scanner |
| 50 | `indexer/internal/scanner/scanner.go:105` | `extractFileSymbols` | `function` | Dispatches `.go` AST & `.proto/.sol/.ts` regex |
| 51 | `indexer/internal/scanner/scanner.go:189` | `parseGoAST` | `function` | Native `go/ast` `func`/`type` extractor |

---

## 4. Contracts, `CodeGraphRPC` & D1 Schema Verification Matrix & Usage Snippets

### 4.1 `CodeGraphRPC` & HTTP Surface Matrix

| Method / Route | Signature / Behavior | Rate Limit / Cache | Forensic Verification Notes |
| :--- | :--- | :---: | :--- |
| `getBlastRadius` | `(repo, symbolOrFile, maxHops?, caller?)` | Yes / 300s KV | Reverse CTE (`1..4` hops, `40` nodes); `caller` drift with `ai-mcp-server` |
| `traceCallChain` | `(symbol, depth?, caller?)` | Yes / No | Forward `UNION ALL` CTE; lacks cycle guard (`SEC-CG-03`) |
| `findSymbolReferences` | `(symbol, caller?)` | Yes / No | Inbound reference join (`LIMIT 40`) |
| `searchSymbols` | `(query, repo?, caller?)` | Yes / No | FTS5 BM25 (`LIMIT 25`); unquoted `-`/`.`/operators (`SEC-CG-03`) |
| `getRepoTopologyImpact` | `(repo, maxHops?, caller?)` | Yes / No | Hardcodes `maxNodes=39` (`d1Queries.ts:180`), truncating `audit-engine` (`REPO-040`) |
| `exportArchitectureGraph` | `(format: "json" = "json")` | **No / No** | Returns `ArchitectureGraphV2` (`2.0.0`); unthrottled (`SEC-CG-04`) |
| `exportTaskHubArchitectureGraph` | `()` | **No / No** | Alias to `exportArchitectureGraph("json")` |
| `invalidateRepoCache` | `(repoName: string)` | **No / Mutating** | Deletes `cg:blast:<repoName>:*`; unauthenticated (`SEC-CG-04`) |
| `ANY /health` · `POST /internal/alert-test` · `default` | Health JSON · Bale ping · `403` | No | `/internal/alert-test` unauthenticated via `Fetcher` (`SEC-CG-04`) |

> **Verified Cross-Repo Drift:** `ai-mcp-server` expects service name `metarang-code-graph-gateway` (vs `metarang-code-graph` in `wrangler.toml:1`), has 3 shifted RPC signatures and `{ subject, tier }` mismatch, `wrangler.toml:14,20` hold unprovisioned ID placeholders, and `main.go` lacks a D1 SQL writer (`incremental-index.yml`/`nightly-self-heal.yml` are non-persisting stubs).

### 4.2 Cloudflare D1 SQLite & FTS5 Migrations

- **`0001_initial_graph.sql`:** Creates `repos` (`is_public = 1` check), `files`, `symbols`, `edges`, `symbols_fts` (`porter unicode61`), 5 B-tree indexes, and triggers `trg_symbols_ai`, `trg_symbols_ad`, `trg_symbols_au`.
- **`0002_repo_topology_federation.sql`:** Adds `domain_layer`, `science_branch`, `ci_profile`, `migration_status` to `repos` and creates `repo_topology_edges` (8 cycles, 3 indexes).

### 4.3 Go CLI & TypeScript `CodeGraphRPC` Usage Snippets

```bash
# Export ArchitectureGraphV2 (v2.0.0) from repo-topology
cd indexer && go run ./cmd/codegraph-indexer --mode=export --topology-dir=../../repo-topology/topology --out=../architecture-graph.json

# Incremental AST scan (JSON output)
go run ./cmd/codegraph-indexer --mode=incremental --repo=code-graph --root=.. --out=../code-graph.index.json

# Ephemeral PR blast-radius overlay (in-memory, zero D1 writes)
go run ./cmd/codegraph-indexer --mode=pr-overlay --repo=code-graph --root=.. --dna=../metarang.dna.json \
  --changed-files="gateway/migrations/0002_repo_topology_federation.sql,gateway/wrangler.toml" --out=../pr-impact.json
```

```ts
import type { CodeGraphRPC } from "@world-of-metarang/code-graph/gateway/src/index";

export async function queryImpact(env: { CODE_GRAPH: Service<CodeGraphRPC> }) {
  const caller = { subject: "mcp-agent:HM-2000001", tier: "internal" as const };
  const blast = await env.CODE_GRAPH.getBlastRadius("shared-contracts", "PSCToken", 3, caller);
  const topo = await env.CODE_GRAPH.getRepoTopologyImpact("shared-contracts", 2, caller);
  const graph = await env.CODE_GRAPH.exportTaskHubArchitectureGraph();
  return { blast, topo, nodes: graph.ok ? graph.data.nodes.length : 0 };
}
```

---

## 5. Exact Install, Sync, Build & Test Commands

```bash
# Go 1.23 AST Indexer — vet, race-enabled tests & build
cd indexer && go vet ./... && go test -v -race ./... && go build -o ../codegraph-indexer ./cmd/codegraph-indexer

# Cloudflare Worker Gateway — deterministic install, typecheck & Vitest suite
cd ../gateway && npm ci && npm run typecheck && npm test

# Local D1 migrations & Wrangler dev server
npx wrangler d1 migrations apply metarang-code-graph-db --local && npm run dev
```

**Test Suite (`6` files · `7` tests · `245` LOC):** `scanner_test.go`, `pipeline_test.go`, `pr_blast_radius_test.go`, `taskhub_graph_test.go` (Go `testing`), plus `gateway/tests/contextGovernor.test.ts` and `gateway/tests/topologyFederation.test.ts` (`vitest 3.1.1`).

---

## 6. Environment & Runtime Configuration Matrix

| Key / Flag | Location & Default | Purpose & Forensic Status |
| :--- | :--- | :--- |
| `name` / `workers_dev` | `wrangler.toml:1,8` · `metarang-code-graph` / `false` | Private Worker name; blocks public `*.workers.dev` |
| `CODE_GRAPH_DB` | `wrangler.toml:11-15` · `metarang-code-graph-db` | D1 SQLite + FTS5 DB (`:14` placeholder `REPLACE_WITH_D1_DATABASE_ID`) |
| `CODE_GRAPH_KV` | `wrangler.toml:18-20` · KV binding | Blast cache & rate limits (`:20` placeholder `REPLACE_WITH_KV_NAMESPACE_ID`) |
| `AI` / `BALE_ROUTER` | `wrangler.toml:23-30` · Workers AI / `BaleRouterRPC` | Optional 10k neurons/day AI; `metarang-github-bale-router` alerts |
| `ORGANIZATION` / `SCHEMA_VERSION` | `[vars]` · `"WORLD-OF-METARANG"` / `"2.0.0"` | Org namespace & `ArchitectureGraphV2` schema version |
| `DEFAULT_MAX_HOPS` / `HARD_MAX_HOPS` / `MAX_NODES_PER_QUERY` | `[vars]` · `"2"` / `"4"` / `"40"` | Context-governor traversal and node caps |
| `PUBLIC_RATE_LIMIT_PER_MIN` / `INTERNAL_RATE_LIMIT_PER_MIN` / `CACHE_TTL_SECONDS` | `[vars]` · `"30"` / `"300"` / `"300"` | Tiered rate limits and `cg:blast:*` KV cache TTL |
| `--mode`, `--repo`, `--root`, `--changed-files`, `--dna`, `--topology-dir`, `--out` | `main.go:42-48` · defaults `export`, `code-graph`, `.` | Go CLI execution mode, scan root, PR diff, DNA & topology paths |
| `GOVERNANCE_APP_ID` / `GOVERNANCE_APP_PRIVATE_KEY` | CI vars/secrets · default `6097802` | Short-lived GitHub App token in `incremental-index.yml` |
| `CLOUDFLARE_API_TOKEN` / `CLOUDFLARE_ACCOUNT_ID` / `GEMINI_API_KEY` | GitHub Secrets | Remote D1/Worker deploy (`deploy-worker.yml`) & `ci-actions@v2` AI gates |

---

## 7. Zero-Override 4-Gate `ci-actions@v2` Governance & Active Forensic Audit Findings

`.github/workflows/metarang-core.yml` invokes `WORLD-OF-METARANG/ci-actions@v2` across **4 Zero-Override Hard Gates** (`governance`, `auto-ci`, `security-gate`, `ai-spec-gate`) alongside `pr-blast-radius-gate.yml`. Invariants require 40-char Action SHA pinning, `LF` line endings, `SHA-256` digests, sequential AI queueing (`ai-spec-gate.needs: [governance, security-gate]`), and zero inline SAST/secret-scanner suppression directives.

| Finding ID | Severity | Exact Location | Verified Forensic Evidence (`819c3c1ae5a56a0af420f0f1dc61c61dd6a4d7c5`) |
| :--- | :---: | :--- | :--- |
| `SEC-CG-01` | **CRITICAL** | `gateway/src/middleware/rateLimiter.ts:9-24` | Non-atomic KV read-modify-write allows concurrent bypass, fails open on `NaN` limits (`NaN >= limit` is `false`), and exhausts Free Tier `1,000` KV writes/day in `<4` min at `300` req/min with no `try/catch`. |
| `SEC-CG-02` | **CRITICAL** | `.github/workflows/metarang-core.yml:37,55` & `deploy-worker.yml:27` | `${ secrets.GEMINI_API_KEY }` (`:55`) misses double braces; `:37` omits `security-gate` from `ai-spec-gate.needs`; `deploy-worker.yml:27` uses invalid `secrets.*` in step `if:` and omits `permissions:`. |
| `SEC-CG-03` | **HIGH** | `gateway/src/graph/d1Queries.ts:24,27-34,82-89,141,183-192` | FTS5 `MATCH` preserves `-`, `.`, `AND/OR/NOT/NEAR` (`code-graph` runs as `code NOT graph`, dots throw `SQLITE_ERROR`); unescaped `LIKE` wildcards (`:24`); 3 `UNION ALL` CTEs lack cycle guards ($O(d^4)$ explosion). |
| `SEC-CG-04` | **HIGH** | `gateway/src/index.ts:19-101,115-118` & `contextGovernor.ts:12-41` | Unauthenticated `POST /internal/alert-test` enables Bale spam; unthrottled `invalidateRepoCache` & `exportArchitectureGraph`; `Number.isNaN` fails on string hops; unsanitized docstrings enable indirect prompt injection. |
| `SEC-CG-05` | **HIGH** | `indexer/internal/scanner/scanner.go:39-58,107-121,189-209` | Follows symlinks outside repo root, reads full file before 2 MiB check (bypassed for `.go`), uses $O(M \cdot L)$ `strings.Count`, and byte-slices UTF-8 (`doc[:200]`) corrupting Persian/CJK text. |
| `SEC-CG-06` | **HIGH** | `indexer/` (12 files) & `incremental-index.yml:38-41,52` | 12 inline Go `gosec` `G304` suppression annotations violate `ci-actions` Zero-Override policy; `TARGET_REPO` interpolated unvalidated into `gh api`; references missing `indexer/go.sum`. |
| `PERF-CG-01` | **HIGH** | `gateway/migrations/0001_initial_graph.sql:64-87` | `symbols_fts` marks `symbol_id UNINDEXED`, causing full FTS5 table scans on `trg_symbols_ad`/`au`; missing indexes on `symbols(qualified_name)`, `symbols(file_id)`, `files(path)`. |
| `PERF-CG-02` | **MEDIUM** | `pr_blast_radius.go:74-96` & `main.go:111-113` | `pr-overlay` scans only local repo (`0` cross-repo edges), linearly scans `baseEdges` per hop without upper `maxHops` cap; CI sync workflows do not persist to D1. |
| `DEBT-CG-01` | **MEDIUM** | `gateway/package.json:13-14` & `gateway/tests/` | Unused `@modelcontextprotocol/sdk` and `zod`; `0%` test coverage on `index.ts`, `rateLimiter.ts`, `telemetry.ts`, `sliceSymbolRow`, 4/6 `d1Queries.ts` functions, and `main.go`; Resolved: dynamic cap covers all active repositories (currently 41). |

---

## 8. `task-hub` Issue-First Workflow, Roadmap (`MR-CG-01`..`05`), XP Attribution & 5 Governance Vaults

Direct commits to `main` are forbidden. Every change follows the **`WORLD-OF-METARANG/task-hub`** Issue-First workflow: (1) create, assign, and link the repo sub-issue under its parent `task-hub` Epic **before** pushing; (2) commit with `git commit -s` (DCO) and declare `Task-UID`, **Time-Tunnel SSO** `Citizen-ID`, and `Closes WORLD-OF-METARANG/code-graph#<issue>`; (3) write bilingual `docs/tasks/<TASK-UID>/README.md`. Merged PRs credit specialist KPIs to the **XP Equity Ledger** & international open-source resume.

### Prioritized Remediation Roadmap (`WORLD-OF-METARANG/task-hub`)

| Task UID | Priority | Initiative | Acceptance Criteria |
| :--- | :---: | :--- | :--- |
| `MR-CG-01` | **P0** | Align `CodeGraphRPC` & Lock `/internal/alert-test` | Unify Worker name (`metarang-code-graph`), RPC signatures, `{ subject, tier }` `zod` validation; lock down `/internal/alert-test` & `invalidateRepoCache`; use `Number.isFinite`. |
| `MR-CG-02` | **P0** | Replace KV Limiter & Harden FTS5/CTEs | Move to `[[ratelimits]]` / Durable Object; quote FTS5 tokens; escape `LIKE`; add CTE cycle guards; cap & sanitize `SlicedSymbol`. |
| `MR-CG-03` | **P1** | Fix 5 CI Workflows & Remove 12 `G304` Annotations | Fix `${{ secrets.GEMINI_API_KEY }}`, `ai-spec-gate.needs`, `deploy-worker.yml:27`, `TARGET_REPO` validation, `$GH_BASE_REF` quoting, and root-containment checks. |
| `MR-CG-04` | **P1** | Harden Go Scanner, External-Content FTS5 & D1 Sync | Reject symlinks, pre-read `os.Stat` caps, $O(N)$ line indexing, rune-safe UTF-8 slicing, migration `0003`, dynamic active-repo cap (41+), real D1 batch SQL ingestion. |
| `MR-CG-05` | **P2** | Real SQLite/Miniflare Gateway & Indexer Tests | Cover all `CodeGraphRPC` methods, FTS5 edge queries, cyclic CTEs, `sliceSymbolRow`, rate-limiter faults, and CLI/scanner negative cases. |

### Synchronized 5 Governance Vaults (`AUDIT-v2026.12.19-R3`)

| Vault | Repository | Canonical Artifact Path |
| :---: | :--- | :--- |
| **1** | [`WORLD-OF-METARANG/audit-engine`](https://github.com/WORLD-OF-METARANG/audit-engine) | `catalog/ai-mcp-graph/code-graph/FORENSIC_DOSSIER.md` & `technical-analysis.json` |
| **2** | [`WORLD-OF-METARANG/code-graph`](https://github.com/WORLD-OF-METARANG/code-graph) | `snapshots/repos/code-graph.symbols.json` (intelligence mesh branch) |
| **3** | [`WORLD-OF-METARANG/repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) | `topology/agents-guides/code-graph.GEMINI.md` (mirrored to `./GEMINI.md`) |
| **4** | [`WORLD-OF-METARANG/executive-specs`](https://github.com/WORLD-OF-METARANG/executive-specs) | `architecture/dossiers/ai-mcp-graph/code-graph-charter.md` |
| **5** | [`WORLD-OF-METARANG/metarang-media`](https://github.com/WORLD-OF-METARANG/metarang-media) | `geo-dossiers/code-graph.md` & `llms.txt` |

---

<!-- METARANG-GOV-GRAPH:START -->
## Live Governance, Cross-Repo Topology & Master Sheet Graph

![GOV-STAGE-11](https://img.shields.io/badge/Governance-PR_%E2%86%92_main_(ci--actions%40v2)-10b981)

- **Canonical Role & Layer:** `code-graph` · `edge` / `ai-codebase-intelligence` (`ci_profile: go-cloudflare-d1`) — Go AST symbol indexer & Cloudflare D1 FTS5 polyrepo code intelligence gateway | نمایه‌ساز AST با Go و درگاه هوش کدنویسی D1/FTS5 در کل مخازن متارنگ
- **GOV-STAGE-11 Delivery Route:** Direct governance-gated `PR -> main` (`dokploy_stage_enabled: false`)
- **Governance Control Plane:** [`.github`](https://github.com/WORLD-OF-METARANG/.github) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`executive-specs`](https://github.com/WORLD-OF-METARANG/executive-specs) · [`repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) · [`code-graph`](https://github.com/WORLD-OF-METARANG/code-graph) · [`audit-engine`](https://github.com/WORLD-OF-METARANG/audit-engine) · [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`github-bale-router`](https://github.com/WORLD-OF-METARANG/github-bale-router) · [`core-algorithms`](https://github.com/WORLD-OF-METARANG/core-algorithms) · [Living Constitution `v2.3.0`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/constitution/governance-constitution.json)
- **Upstream Providers:** [`github-bale-router`](https://github.com/WORLD-OF-METARANG/github-bale-router) · [`repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub)
- **Downstream Consumers (`LOCKSTEP` Peers):** [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`multiverse-foundation`](https://github.com/WORLD-OF-METARANG/multiverse-foundation) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub)
- **Cataloged Core Algorithms (`GOV-ALGO-10`):** [`ALG-AI-01`](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/indexer/internal/linker/pipeline.go#L14-L93) (RunCrossRepoPipeline) · [`ALG-AI-02`](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/gateway/src/graph/d1Queries.ts#L4-L62) (getBlastRadius) · [Central Registry](https://github.com/WORLD-OF-METARANG/core-algorithms/blob/main/catalog/algorithms-registry.json)
- **Live 10-Tab Master Google Sheet (Public Commenter Deep-Links):** [1. `Discussions_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1003#gid=1003) · [2. `Repo_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=0#gid=0) · [3. `Issues_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1002#gid=1002) · [4. `Dashboard_Summary`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1001#gid=1001) · [5. `Repo_Readmes_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=656180027#gid=656180027) · [6. `Org_Audit_Snapshots`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1005#gid=1005) · [7. `Contributors_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=483767247#gid=483767247) · [8. `Forensic_Bugs_Tracker`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=491700838#gid=491700838) · [9. `Historical_Tasks_Catalog`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=25717900#gid=25717900) · [10. `Core_Algorithms_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1804485187#gid=1804485187)
<!-- METARANG-GOV-GRAPH:END -->
