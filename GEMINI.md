# GEMINI.md — Canonical AI Agent & Gemini CLI Context (`WORLD-OF-METARANG/code-graph`)

> **Audit Baseline:** `AUDIT-v2026.12.19-R3` · **Baseline SHA:** `819c3c1ae5a56a0af420f0f1dc61c61dd6a4d7c5`  
> **4D Taxonomy:** `REPO-009` · `ai-mcp-graph` · `Edge-Worker` · `Tier-1-Mission-Critical` · Readiness `81%`

## 1. Repository Role, Stack & Cross-Repo Topology
- **Repository:** `WORLD-OF-METARANG/code-graph` (`REPO-009`)
- **Primary Stack:** Go 1.23 (AST Indexer), TypeScript (Cloudflare Workers D1/FTS5 Gateway), SQLite D1 SQL (`.md(16), .go(10), .ts(8), .json(5), .yml(5)`)
- **Runtime Platform:** Go CLI Indexer + Cloudflare Workers + D1 SQLite (FTS5) + KV + CodeGraphRPC / BaleRouterRPC
- **Codebase Scale:** `45` files (`0` committed `.pyc`), `1702` source/workflow LOC (`1947` total LOC), `51` indexed AST/workflow symbols, `7` automated tests.
- **Atomic-Lock Peers:** `ai-mcp-server`, `task-hub`, `repo-topology`, `ci-actions`, `github-bale-router`, `audit-engine`

## 2. Active Forensic Guardrails & High-Priority Security Invariants (`AUDIT-v2026.12.19-R3`)
Before editing code, contracts, or workflows in this repository, every autonomous agent MUST respect these verified findings from `audit-engine/catalog/ai-mcp-graph/code-graph/FORENSIC_DOSSIER.md`:

- **`SEC-CG-01` (CRITICAL) — `gateway/src/middleware/rateLimiter.ts:9-24`:** Non-atomic KV read-modify-write rate limiter permits concurrent bypass, fails open on `NaN` limits (`NaN >= limit` is `false` and persists `'NaN'`), and triggers self-DoS by exhausting Cloudflare Free Tier 1,000 KV writes/day in <4 minutes at 300 req/min with no `try/catch`.
- **`SEC-CG-02` (CRITICAL) — `.github/workflows/metarang-core.yml:37,55 & deploy-worker.yml:27`:** Syntax defect at `metarang-core.yml:55` (`${ secrets.GEMINI_API_KEY }` missing double braces) passes literal text instead of the secret; `:37` omits `security-gate` from `ai-spec-gate.needs`; `deploy-worker.yml:27` uses invalid step `if: ... && secrets.CLOUDFLARE_API_TOKEN != ''` and omits `permissions:`.
- **`SEC-CG-03` (HIGH) — `gateway/src/graph/d1Queries.ts:24,27-34,82-89,141,183-192`:** FTS5 `MATCH` syntax injection & semantic bug (`:141` preserves `-`, `.`, `AND/OR/NOT/NEAR` so hyphenated repo names like `code-graph` execute as `code NOT graph` and dots throw `SQLITE_ERROR`); unescaped `LIKE` wildcards (`:24`); three recursive CTEs use `UNION ALL` with no cycle guard (exponential $O(d^4)$ explosion).
- **`SEC-CG-04` (HIGH) — `gateway/src/index.ts:19-101,115-118 & contextGovernor.ts:12-41`:** Unauthenticated `POST /internal/alert-test` allows Bale spam via any `Fetcher` binding; unauthenticated/unthrottled `invalidateRepoCache` and `exportArchitectureGraph`; `Number.isNaN(requestedHops)` fails on string inputs producing `hops: NaN`; unsanitized docstrings/signatures enable indirect prompt injection with no aggregate response byte budget.

## 3. Mandatory Verification & Governance Workflow
- **No Direct Main Commits:** Every change requires an approved `WORLD-OF-METARANG/task-hub` `Task-UID`, DCO sign-off (`git commit -s`), valid `Citizen-ID`, and `Closes WORLD-OF-METARANG/code-graph#<issue>`.
- **Mandatory Local Verification Commands:**
  ```bash
  cd indexer && go test -v -race ./...
cd gateway && npm ci && npm run typecheck && npm test
  ```
- **Zero-Override Invariants:** Enforce strict `LF` line endings, 40-char Commit SHA pinning for all third-party GitHub Actions, sequential AI queueing (`ai-spec-gate.needs: [governance, security-gate]`), SHA-256 digests (`hashlib.sha256`), zero committed `.pyc` or runtime artifacts, and zero inline SAST or secret-scanner bypass annotations.
- **7-Language Parity & Task Handoff:** Keep root `README.md` synchronized with `docs/i18n/README.{fa,ar,ru,zh,tr,ja}.md` (`dir="rtl"` for `fa`/`ar`) and document deliverables in bilingual `docs/tasks/<TASK-UID>/README.md`.

## 4. Autonomous Gemini CLI & MCP Tooling
- Inspect `code-graph/snapshots/repos/code-graph.symbols.json` and call `get_repo_evidence_pack("code-graph")` on `audit-engine/mcp/polyrepo-stdio-server.mjs` or `dev_get_repo_topology_impact` on `ai-mcp-server` (`/mcp/dev`) before changing any contract, RPC signature, schema, or workflow boundary.
