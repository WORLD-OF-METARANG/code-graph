# AI Agent Engineering Guide — `WORLD-OF-METARANG/code-graph` (`REPO-007`)

## 0. Autonomous Preflight Bootloader
Before designing, editing, or opening Pull Requests in `WORLD-OF-METARANG/code-graph`, AI agents MUST run live preflight discovery:
- **Local CLI Preflight:** `PYTHONDONTWRITEBYTECODE=1 python3 ../task-hub/scripts/metarang_preflight.py --repos code-graph`
- **Edge MCP Tool (`/mcp/dev`):** `metarang_get_live_governance_context({ "repos": ["code-graph"] })`
- **Living Constitution (`v2.9.0`):** `WORLD-OF-METARANG/executive-specs/constitution/governance-constitution.json`

This repository is the federated Go AST Indexer & Cloudflare D1/FTS5 Blast-Radius Gateway for the **WORLD-OF-METARANG** hyperscale open-source mesh (`100M+` concurrent user architecture; active repositories resolved dynamically from `WORLD-OF-METARANG/task-hub/schema/repo-registry.json` with zero hardcoded repository counts per `AE-HC-02`). Machine-readable specifications reside in `metarang.dna.json` (`dna_schema_version: 2.1.0`).

## 1. Architectural Identity & Criticality
- **Layer / Group:** `edge` / `Edge Nervous System` (`ai-mcp-graph`)
- **Criticality Tier:** `Tier-1-Core-Runtime` (`GNU AGPL-3.0-only`)
- **Deployment Plane:** `cloudflare-edge-worker`

## 2. Pre-Merge Atomic Refactor & AST-Lock Guards
- **Atomic Lock Peers:** `ai-mcp-server`, `task-hub`, `repo-topology`, `ci-actions`, `core-algorithms`
- **AST-Locked Core Algorithms (`CG-ALGO-01`):** Preserve `RunCrossRepoPipeline` in `indexer/internal/linker/pipeline.go` (`ALG-AI-01`) and `getBlastRadius` in `gateway/src/graph/d1Queries.ts` (`ALG-AI-02`).
- **Governance Rule:** Every Pull Request MUST link an active `WORLD-OF-METARANG/task-hub` Issue (`METARANG-HUB-META`), include a valid `Citizen-ID`, check DCO/License boxes, and pass `ci-actions@v2` + `code-graph` blast-radius verification.

## 3. Mandatory Verification Commands
- `cd indexer && go test -race ./...`
- `cd gateway && npm ci && npm test`
