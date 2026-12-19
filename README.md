<!-- METARANG-7LANG-HEADER-START -->
<div itemscope itemtype="https://schema.org/SoftwareSourceCode">
  <meta itemprop="name" content="WORLD-OF-METARANG / code-graph" />
  <meta itemprop="codeRepository" content="https://github.com/WORLD-OF-METARANG/code-graph" />
  <meta itemprop="programmingLanguage" content="TypeScript, Go AST, Cloudflare D1" />
  <meta itemprop="version" content="AUDIT-v2026.12.19-R3" />
  <meta itemprop="inLanguage" content="en-US" />
</div>

![Audit Version](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-audit-version.svg) ![40-Repo Readiness](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-stability.svg) ![8 Operational Flows](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-operational-flows.svg)

**Official Languages (7/7):** [English](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/README.md) · [فارسی](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.fa.md) · [العربية](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.ar.md) · [Русский](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.ru.md) · [简体中文](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.zh.md) · [Türkçe](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.tr.md) · [日本語](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.ja.md)
> **Architectural Role (`Task, Algorithms & Code Graph`):** Abstract syntax tree (AST) indexer and cross-repository blast-radius dependency analytics engine on Cloudflare D1.
<!-- METARANG-7LANG-HEADER-END -->

# WORLD-OF-METARANG / `code-graph`

[![License: AGPL v3](https://img.shields.io/badge/License-AGPL%20v3-blue.svg)](https://www.gnu.org/licenses/agpl-3.0)
[![Stack](https://img.shields.io/badge/Stack-Go%20Indexer%20%2B%20TS%20Cloudflare%20Worker-00ADD8.svg)](#architecture)
[![Storage](https://img.shields.io/badge/Storage-Cloudflare%20D1%20%2B%20FTS5%20(Free%20Tier)-F38020.svg)](#cloudflare-free-tier-design)

Official **Zero-Server / Serverless Codebase Knowledge Graph & MCP Service** for the **WORLD-OF-METARANG** open-source organization (39 active public repositories).

---

## Architecture (Cloudflare Free Tier + GitHub Actions)

- **Zero Dedicated Server Load:** Heavy AST parsing and cross-repo linking run ephemerally in **GitHub Actions** (free for public repos) using the **Go Indexer**; serving runs natively on **Cloudflare Workers (Free Tier)**.
- **Graph + Search Storage:** **Cloudflare D1** (5 GB free storage, 5M reads/day) stores symbols, edges, and call chains with bounded Recursive CTEs (`default: 2 hops`, `hard max: 4 hops`, `max 40 nodes`) + **D1 FTS5 (BM25)** for fast full-text symbol search + optional **Cloudflare Workers AI** (10,000 free neurons/day) for query expansion.
- **Native Service Binding Federation:** `workers_dev = false`. Exposed internally via `CodeGraphRPC` (`WorkerEntrypoint`) to `WORLD-OF-METARANG/ai-mcp-server` (`https://mcp.metarang.com/mcp`) with zero external HMAC overhead.
- **Existing Infrastructure Reuse (Zero Rebuild):**
  - **GitHub Auth:** `world-of-metarang-governance-app` (App ID `6097802`, short-lived read-only tokens).
  - **Alerts & Team Dispatch:** `metarang-github-bale-router` via `BaleRouterRPC.notifyRepo(...)`.
  - **3D Topology Viewer Export:** `export_architecture_graph` outputs exact `schema_version: "2.0.0"` compatible with `WORLD-OF-METARANG/task-hub/schema/architecture-graph.json`.
  - **CI/CD PR Gate:** Ephemeral in-memory PR diff-overlay integrated with `WORLD-OF-METARANG/ci-actions@v2` (`reusable-ai-spec-gate.yml`).

## Phase 1 Benchmark Repositories
1. `core-microservices` (Go + gRPC / Protobuf)
2. `app-reactjs` (TypeScript + REST/ABI consumer)
3. `blockchain-abi` (Solidity / ABI bridge)

## Quick Start (Local Development)

### 1. Go Indexer
```bash
cd indexer
go test ./...
go run ./cmd/codegraph-indexer --mode=export --repos=core-microservices,app-reactjs,blockchain-abi
```

### 2. Cloudflare Worker (MCP Gateway + D1)
```bash
cd gateway
npm install
npx wrangler d1 migrations apply code-graph-db --local
npm run dev
```

## Issue Pack
Ready-to-publish Epic & Sub-Issues (Bilingual EN/FA) for the 3 benchmark repositories are located in `docs/issues/`.
