# [EPIC] WORLD-OF-METARANG Serverless Code-Graph MCP (Phase 1 — Free Tier & 3 Benchmark Repos)

**Labels:** `epic`, `code-graph`, `mcp`, `cloudflare-d1`, `go`, `typescript`
**DRI & Final Approval:** Hossein Qadiri (`@hosseinqadiri`)
**Target Organization:** `WORLD-OF-METARANG` (Public Repos Only — Zero Dedicated Server Load)

---

## 🇬🇧 English Specification
Build and deploy `WORLD-OF-METARANG/code-graph` on **Cloudflare Workers Free Tier (D1 + FTS5 + KV + optional Workers AI)** + **GitHub Actions (Go + Tree-sitter Indexer)**, federated privately behind `WORLD-OF-METARANG/ai-mcp-server` (`https://mcp.metarang.com/mcp`) via Cloudflare Service Bindings (`CodeGraphRPC`).

### Existing Infrastructure Reused (Zero Rebuild)
- **GitHub Auth:** `world-of-metarang-governance-app` (App ID `6097802`, short-lived read-only tokens).
- **Webhooks:** `world-of-metarang-governance-worker` (v2.3.1) dispatching `code-graph-push`.
- **Alerts:** `metarang-github-bale-router` via `BaleRouterRPC.notifyRepo(repoName, text, meta)`.
- **3D Viewer Schema:** `WORLD-OF-METARANG/task-hub/schema/architecture-graph.json` (`schema_version: "2.0.0"`).
- **CI Gate:** `WORLD-OF-METARANG/ci-actions@v2` (`reusable-ai-spec-gate.yml`).

### Sub-Issues (Benchmark-First Delivery)
- [ ] **[CG-1]** Cloudflare D1 + FTS5 Schema, `CodeGraphRPC` Worker & `ai-mcp-server` Service Binding Federation
- [ ] **[CG-2]** Go Tree-sitter Parsers & 4-Tier Cross-Repo Linker for 3 Benchmark Repos (`core-microservices`, `app-reactjs`, `blockchain-abi`)
- [ ] **[CG-3]** `export_architecture_graph` (`schema_version: "2.0.0"`) Sync with `task-hub` Three.js Viewer & `BaleRouterRPC` Alerts
- [ ] **[CG-4]** Ephemeral PR Diff-Overlay & `ci-actions@v2` (`reusable-ai-spec-gate.yml`) Blast-Radius Integration

---

## 🇮🇷 مشخصات فارسی
طراحی و پیاده‌سازی زیرساخت بدون سرور (Serverless) گراف دانش کدبیس **`WORLD-OF-METARANG/code-graph`** بر پایه **Cloudflare Free Tier (D1 + FTS5 + KV)** و **GitHub Actions (Go Indexer)** با صفر بار روی سرورهای اختصاصی Dokploy/ESXi و اتصال خصوصی از طریق Service Binding به دروازه `ai-mcp-server` (`https://mcp.metarang.com/mcp`).

### معیار پذیرش کلان (DRI Gate)
- ایندکس افزایشی زیر ۱۵ تا ۳۰ ثانیه روی ۳ مخزن پایلوت (`core-microservices`، `app-reactjs` و `blockchain-abi`).
- عدم دسترسی عمومی مستقیم (`workers_dev = false`) و اعمال دقیق Context Governance (حداکثر ۴ هاپ و ۴۰ گره، خروجی صرفاً Signature).
- ارسال خودکار گزارش‌های خطا و خلاصه ممیزی به تیم‌ها از طریق `BaleRouterRPC`.
