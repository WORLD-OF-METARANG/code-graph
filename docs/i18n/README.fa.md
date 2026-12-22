<!-- METARANG-7LANG-HEADER-START -->
<!-- METARANG-DOC-REV: 2026-12-20T20:34:06Z | 695573dbb0a5 -->
<div dir="rtl" lang="fa-IR" itemscope itemtype="https://schema.org/SoftwareSourceCode">
  <meta itemprop="name" content="WORLD-OF-METARANG / code-graph" />
  <meta itemprop="codeRepository" content="https://github.com/WORLD-OF-METARANG/code-graph" />
  <meta itemprop="programmingLanguage" content="Go, TypeScript, SQLite D1, FTS5" />
  <meta itemprop="license" content="https://www.gnu.org/licenses/agpl-3.0" />
  <meta itemprop="version" content="AUDIT-v2026.12.19-R3" />
  <meta itemprop="inLanguage" content="fa-IR" />

![Audit Version](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-audit-version.svg) ![Org Repo Readiness](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-stability.svg) ![8 Operational Flows](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-operational-flows.svg)

**زبان‌های رسمی (۷/۷):** [English](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/README.md) · [فارسی](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.fa.md) · [العربية](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.ar.md) · [Русский](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.ru.md) · [简体中文](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.zh.md) · [Türkçe](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.tr.md) · [日本語](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.ja.md)

> **نقش معماری (`ai-mcp-graph` · `REPO-009`):** نمایه‌ساز چندمخزنی نمادهای AST، موتور محاسبه شعاع انفجار بین‌مخزنی، خروجی‌گیر گراف سه‌بعدی معماری `task-hub` (`ArchitectureGraphV2`) و دروازه خصوصی RPC لبه بر پایه Cloudflare D1/FTS5 (`CodeGraphRPC`) برای زیست‌بوم مخازن فعال (۴۱ مخزن با مدیریت پویا)ی **متاورس رنگ (متارنگ)** (`WORLD-OF-METARANG`).
<!-- METARANG-7LANG-HEADER-END -->

# WORLD-OF-METARANG / `code-graph` (`REPO-009`)

سرویس رسمی و بدون سرور **گراف دانش کدبیس چندمخزنی، موتور محاسبه شعاع انفجار موقت PR و دروازه RPC لبه** (`metarang-code-graph`) برای اکوسیستم متن‌باز **متاورس رنگ (متارنگ)** با مخازن فعال (۴۱ مخزن با مدیریت پویا) (`GNU AGPL-3.0-only`)، مهندسی‌شده برای عامل‌های خودمختار هوش مصنوعی، ایمنی بازآرایی پیش از ادغام و مقیاس **بیش از ۱۰۰ میلیون** کاربر هم‌زمان روی Cloudflare Workers Free Tier و GitHub Actions.

---

## ۱. نقش معماری و جدول طبقه‌بندی حاکمیتی چهاربعدی (4D Taxonomy)

مخزن `WORLD-OF-METARANG/code-graph` (`REPO-009`) یک اسکنر هم‌زمان AST و قرارداد به زبان **Go 1.23** بدون وابستگی خارجی (`indexer/`) را با یک **Cloudflare Worker به زبان TypeScript** (`gateway/`، با نام سرویس `metarang-code-graph`) ترکیب می‌کند که CTEهای بازگشتی **D1 SQLite**، جستجوی متنی **FTS5 BM25**، کش و محدودکننده نرخ **KV**، موتور اختیاری **Workers AI** و اتصال‌های خصوصی سرویس (**Service Bindings**: `CodeGraphRPC` و `BaleRouterRPC`) را ارائه می‌دهد. تمام مقادیر زیر مستقیماً بر اساس کامیت پایه `819c3c1ae5a56a0af420f0f1dc61c61dd6a4d7c5` (`AUDIT-v2026.12.19-R3`) راستی‌آزمایی شده‌اند.

| بُعد حاکمیتی | مقدار راستی‌آزمایی‌شده | منبع شواهد |
| :--- | :--- | :--- |
| **شناسه و اسلاگ مخزن** | `REPO-009` · `WORLD-OF-METARANG/code-graph` | `audit-engine/catalog/index-40-repos.json` |
| **شاخه علمی** | `ai-mcp-graph` (`stage3-ai-mcp`، گروه DNA: `Edge Nervous System`) | `technical-analysis.json` (`2.3.0`) |
| **صفحه اجرا** | `Edge-Worker` (`cloudflare-edge-worker`) + CLI زبان Go در GitHub Actions | `gateway/wrangler.toml`, `metarang.dna.json` |
| **سطح بحرانیت و آمادگی** | `Tier-1-Mission-Critical` · **`81%`** (`AUDIT-v2026.12.19-R3`) | `FORENSIC_DOSSIER.md` |
| **هش کامیت پایه** | `819c3c1ae5a56a0af420f0f1dc61c61dd6a4d7c5` (`origin/main`) | `git rev-parse origin/main` |
| **ابعاد کدبیس** | `45` فایل (`0` فایل `.pyc`) · `1,702` خط کد منبع و ورک‌فلو (`1,947` خط کل کد) | اسکن قطعی Git + AST |
| **نمادها و آزمون‌ها** | **`51`** نماد AST/ورک‌فلو · **`7`** آزمون در **`6`** فایل تست (`245` خط کد) | `code-graph.symbols.json` |
| **پشته فنی اصلی** | کتابخانه استاندارد Go 1.23، TypeScript 5.8، D1/FTS5 (`.md(16), .go(10), .ts(8), .json(5), .yml(5)`) | `go.mod`, `gateway/package.json` |
| **مجوز و مالکیت** | `AGPL-3.0-only` · `@hosseinqadiri` (`HM-2000001`) | `LICENSE`, `.github/CODEOWNERS` |
| **همتایان قفل اتمی** | `ai-mcp-server`, `task-hub`, `repo-topology`, `ci-actions`, `github-bale-router`, `audit-engine` | ممیزی RPC و ورک‌فلوهای بین‌مخزنی |
| **دامنه‌های مصرف‌شده** | `api.github.com` (اپلیکیشن `6097802`)، `tapi.bale.ai` (`BaleRouterRPC`) | `incremental-index.yml`, `telemetry.ts` |

---

## ۲. معماری بین‌مخزنی و توپولوژی اجرا

مخزن `code-graph` پردازش سنگین تحلیل چندمخزنی را از لایه پاسخ‌دهی کم‌تأخیر لبه در دو صفحه بدون وضعیت (Stateless) جدا می‌کند:

1. **صفحه نمایه‌سازی موقت و همپوشانی Go 1.23 (`indexer/`):** بدون هیچ وابستگی خارجی در Go. فایل‌های `.go` (`go/parser` + `go/ast`)، `.ts`/`.tsx`، `.proto` و `.sol` را به‌صورت هم‌زمان اسکن می‌کند، شناسه‌های قطعی SHA-256 (`sym_<16-hex>`) تولید می‌کند، قراردادهای بین‌مخزنی را در ۴ لایه اولویت (gRPC/Proto، Solidity/ABI، REST/OpenAPI و خروجی‌های SDK) متصل می‌سازد، همپوشانی شعاع انفجار PR را در حافظه اجرا می‌کند (`ComputeEphemeralOverlayWithPeers`) و گراف `ArchitectureGraphV2` (`2.0.0`) را از `repo-topology` تولید می‌کند.
2. **صفحه خصوصی RPC لبه (`gateway/`):** ورکر `metarang-code-graph` با تنظیم `workers_dev = false` (دسترسی HTTP عمومی کد `403` برمی‌گرداند)، کلاس `CodeGraphRPC` (`WorkerEntrypoint`) را از طریق Cloudflare Service Bindings در اختیار `ai-mcp-server` قرار می‌دهد. CTEهای بازگشتی محدودشده در D1 (پیش‌فرض `2` گام، سقف سخت `4` گام، حداکثر `40` گره) و جستجوی FTS5 BM25 روی `CODE_GRAPH_DB` اجرا می‌شوند و توسط `contextGovernor.ts`، `CODE_GRAPH_KV` و `BaleRouterRPC` مدیریت می‌گردند.

### فلوچارت معماری سامانه

```mermaid
flowchart LR
  subgraph SRC["منابع چندمخزنی"]
    REPOS["مخازن فعال (۴۱ مخزن با مدیریت پویا) عمومی\n(Go · TS · Proto · Sol)"]
    TOPO["repo-topology\n(repos.json · edges.json)"]
    DNA["metarang.dna.json\n(atomic_lock_peers)"]
  end

  subgraph IDX["نمایه‌ساز Go 1.23 (GitHub Actions)"]
    SCAN["scanner.go\nScanRepositoryConcurrent"]
    LINK["pipeline.go\nRunCrossRepoPipeline"]
    OVER["pr_blast_radius.go\nComputeEphemeralOverlay"]
    EXP["taskhub_graph.go\nBuildGraphFromTopologyDir"]
  end

  subgraph EDGE["Cloudflare Worker (metarang-code-graph)"]
    D1[("D1 SQLite + FTS5\nrepos · files · symbols · edges\nsymbols_fts · repo_topology_edges")]
    KV[("فضای KV\nکش شعاع انفجار و محدودیت نرخ")]
    RPC["CodeGraphRPC\n(WorkerEntrypoint)"]
    GOV["contextGovernor.ts\nمحدودیت‌ها و SlicedSymbol"]
  end

  subgraph CONS["مصرف‌کنندگان زیست‌بوم"]
    MCP["ai-mcp-server\n(/mcp و /mcp/dev)"]
    HUB["task-hub\n(نمایشگر سه‌بعدی ArchitectureGraphV2)"]
    BALE["github-bale-router\n(BaleRouterRPC)"]
    CI["ci-actions@v2\n(دروازه PR)"]
  end

  REPOS --> SCAN --> LINK --> OVER --> CI
  DNA --> OVER
  TOPO --> EXP --> HUB
  LINK -. "ورود دسته‌ای SQL به D1 (MR-CG-04)" .-> D1
  D1 <--> RPC
  KV <--> RPC
  RPC <--> GOV
  MCP <-->|"Service Binding"| RPC
  RPC -->|"notifyRepo"| BALE
  RPC -->|"exportTaskHubArchitectureGraph"| HUB
```

### دیاگرام توالی فراخوانی RPC و مسیر هشدار PR

```mermaid
sequenceDiagram
  autonumber
  participant Agent as ai-mcp-server / عامل هوش مصنوعی
  participant RPC as CodeGraphRPC (index.ts)
  participant KV as checkRateLimit / کش (KV)
  participant D1 as d1Queries.ts (D1 SQLite)
  participant Gov as contextGovernor.ts
  participant Bale as BaleRouterRPC

  Agent->>RPC: getBlastRadius(repo, symbolOrFile, maxHops, caller)
  RPC->>KV: checkRateLimit(env, caller.subject, caller.tier)
  alt عبور از سقف نرخ
    KV-->>RPC: { allowed: false, limit }
    RPC-->>Agent: { ok: false, error: "RATE_LIMIT_EXCEEDED" }
  else مجاز
    RPC->>KV: get("cg:blast:...")
    alt اصابت کش
      KV-->>RPC: خروجی JSON کش‌شده
      RPC-->>Agent: { ok: true, cached: true, data }
    else عدم اصابت کش
      RPC->>D1: getBlastRadius(CODE_GRAPH_DB, repo, symbolOrFile, maxHops)
      D1->>Gov: enforceContextLimits(requestedHops, 2, 4, 40)
      D1->>D1: اجرای CTE بازگشتی روی symbols + files + edges
      D1->>Gov: sliceSymbolRow(row) (سقف ۲۴۰ کاراکتر)
      D1-->>RPC: { seed, hops, truncated, impacted_repos, nodes }
      RPC->>KV: put(cacheKey, JSON, ttl=300s)
      RPC-->>Agent: { ok: true, cached: false, data }
    end
  end
  Agent->>RPC: POST /internal/alert-test (یا قلاب خطای بحرانی)
  RPC->>Bale: notifyBaleCritical -> notifyRepo("code-graph", msg)
  Bale-->>RPC: { ok: true, repo, chat_id }
```

---

## ۳. کالبدشکافی کدبیس و جدول کامل نمادهای نمایه‌شده (تمام ۵۱ نماد)

ساختار پوشه‌ها شامل `indexer/` (اسکنر AST زبان Go 1.23، لینکر ۴ لایه، همپوشانی PR و خروجی‌گیر توپولوژی)، `gateway/` (دروازه RPC کلودفلر، مایگریشن‌های D1 و تست‌های Vitest)، `.github/workflows/` (۵ ورک‌فلو CI/CD) و `docs/` (بسته ایشوها و مستندات تحویل تسک) است. فهرست کامل تمامی **۵۱** نماد ثبت‌شده در `code-graph/snapshots/repos/code-graph.symbols.json` (کامیت `819c3c1ae5a56a0af420f0f1dc61c61dd6a4d7c5`):

| # | مسیر و خط | نماد | نوع | نقش معماری |
| :-: | :--- | :--- | :--- | :--- |
| 1 | `.github/workflows/deploy-worker.yml:1` | `Deploy Cloudflare Worker & D1 Migrations` | `workflow` | اجرای تست، اعمال مایگریشن D1 و استقرار `gateway/` |
| 2 | `.github/workflows/incremental-index.yml:1` | `Incremental Code-Graph Indexer` | `workflow` | دروازه مخزن عمومی (اپ `6097802`) و نمایه‌ساز افزایشی Go |
| 3 | `.github/workflows/metarang-core.yml:1` | `MetaRang Unified Governance & CI` | `workflow` | فراخوانی دروازه‌های قابل استفاده مجدد `ci-actions@v2` |
| 4 | `.github/workflows/nightly-self-heal.yml:1` | `Nightly Self-Healing Graph Sync` | `workflow` | بررسی شبانه (`02:00 UTC`) خروجی گراف معماری |
| 5 | `.github/workflows/pr-blast-radius-gate.yml:1` | `Code-Graph CI & Ephemeral PR Blast-Radius Gate` | `workflow` | تست‌های race در Go، اجرای `pr-overlay` و CI دروازه |
| 6 | `gateway/src/graph/contextGovernor.ts:1` | `ContextLimits` | `interface` | قرارداد محدودیت پیمایش `{ hops, maxNodes }` |
| 7 | `gateway/src/graph/contextGovernor.ts:6` | `enforceContextLimits` | `function` | محدودسازی گام‌ها به بازه `1..4` (پیش‌فرض `2`) |
| 8 | `gateway/src/graph/contextGovernor.ts:20` | `SlicedSymbol` | `interface` | مدل فشرده و ایمن نماد برای پنجره زمینه LLM |
| 9 | `gateway/src/graph/contextGovernor.ts:30` | `sliceSymbolRow` | `function` | نگاشت ردیف D1 به `SlicedSymbol` با سقف ۲۴۰ کاراکتر داک‌استرینگ |
| 10 | `gateway/src/graph/d1Queries.ts:4` | `getBlastRadius` | `function` | CTE معکوس برای محاسبه مخازن متأثر |
| 11 | `gateway/src/graph/d1Queries.ts:64` | `traceCallChain` | `function` | CTE پیش‌رو برای ردیابی زنجیره فراخوانی خروجی |
| 12 | `gateway/src/graph/d1Queries.ts:116` | `findSymbolReferences` | `function` | بازیابی ارجاعات ورودی مستقیم (`LIMIT 40`) |
| 13 | `gateway/src/graph/d1Queries.ts:136` | `searchSymbolsFTS5` | `function` | جستجوی تمام‌متن FTS5 BM25 (`LIMIT 25`) |
| 14 | `gateway/src/graph/d1Queries.ts:171` | `getRepoTopologyImpact` | `function` | CTE بازگشتی روی جدول `repo_topology_edges` |
| 15 | `gateway/src/graph/d1Queries.ts:217` | `exportArchitectureGraph` | `function` | ساخت گراف `ArchitectureGraphV2` (`2.0.0`) از D1 |
| 16 | `gateway/src/index.ts:18` | `CodeGraphRPC` | `class` | نقطه ورود `WorkerEntrypoint<Env>` (شامل تمام ۸ متد RPC) |
| 17 | `gateway/src/index.ts:84` | `CodeGraphRPC.exportArchitectureGraph` | `rpc_method` | خروجی JSON از `ArchitectureGraphV2` |
| 18 | `gateway/src/index.ts:91` | `CodeGraphRPC.exportTaskHubArchitectureGraph` | `rpc_method` | نام مستعار خروجی برای نمایشگر سه‌بعدی `task-hub` |
| 19 | `gateway/src/index.ts:96` | `CodeGraphRPC.invalidateRepoCache` | `rpc_method` | حذف کلیدهای KV با پیشوند `cg:blast:<repo>:` |
| 20 | `gateway/src/index.ts:105` | `CodeGraphRPC.fetch` | `rpc_method` | هندلر HTTP برای `/health`، `/internal/alert-test` و `403` |
| 21 | `gateway/src/middleware/rateLimiter.ts:3` | `checkRateLimit` | `function` | محدودکننده نرخ ۱ دقیقه‌ای مبتنی بر KV |
| 22 | `gateway/src/middleware/telemetry.ts:3` | `logStructured` | `function` | ثبت لاگ ساختاریافته JSON (`metarang-code-graph`) |
| 23 | `gateway/src/middleware/telemetry.ts:19` | `notifyBaleCritical` | `function` | ارسال هشدار بحرانی از طریق `BALE_ROUTER.notifyRepo` |
| 24 | `gateway/src/types/env.ts:1` | `BaleRouterRPC` | `interface` | قرارداد Service Binding برای هشدارهای بله |
| 25 | `gateway/src/types/env.ts:9` | `Env` | `interface` | اتصال‌های D1/KV/AI/Service و متغیرهای ورکر |
| 26 | `gateway/src/types/env.ts:24` | `CallerTier` | `type` | نوع سطح فراخواننده (`"public" \| "internal"`) |
| 27 | `gateway/src/types/env.ts:26` | `ArchitectureGraphV2` | `interface` | قرارداد گراف سازمانی نسخه `2.0.0` |
| 28 | `indexer/cmd/codegraph-indexer/main.go:17` | `dnaGuardDoc` | `struct` | پارس‌کننده `atomic_lock_peers` از فایل DNA |
| 29 | `indexer/cmd/codegraph-indexer/main.go:23` | `defaultSeedGraph` | `function` | گراف پیش‌فرض ۶ گره‌ای و ۴ یالی در نبود توپولوژی |
| 30 | `indexer/cmd/codegraph-indexer/main.go:41` | `main` | `function` | مسیریاب CLI برای حالت‌های `export`، `incremental`، `full` و `pr-overlay` |
| 31 | `indexer/internal/exporter/taskhub_graph.go:14` | `topologyRepoEntry` | `struct` | مدل ورودی هر مخزن در `repos.json` |
| 32 | `indexer/internal/exporter/taskhub_graph.go:22` | `topologyReposWrapper` | `struct` | ساختار پوششی جایگزین `{ repositories: [...] }` |
| 33 | `indexer/internal/exporter/taskhub_graph.go:26` | `topologyEdgeEntry` | `struct` | مدل ورودی هر یال در `edges.json` |
| 34 | `indexer/internal/exporter/taskhub_graph.go:33` | `topologyEdgesDoc` | `struct` | سند ریشه `{ edges: [...] }` |
| 35 | `indexer/internal/exporter/taskhub_graph.go:38` | `MapDomainLayerToGraphLayer` | `function` | نگاشت لایه‌ها به `core/edge/external/repos` |
| 36 | `indexer/internal/exporter/taskhub_graph.go:59` | `MapRelationToCycle` | `function` | نگاشت روابط به چرخه‌های `i18n/ci/ai-qa/task/runtime` |
| 37 | `indexer/internal/exporter/taskhub_graph.go:75` | `formatLabel` | `function` | تبدیل اسلاگ مخزن به برچسب نمایشی استاندارد |
| 38 | `indexer/internal/exporter/taskhub_graph.go:89` | `BuildGraphFromTopologyDir` | `function` | بارگذاری، یکتاسازی و مرتب‌سازی گراف توپولوژی |
| 39 | `indexer/internal/exporter/taskhub_graph.go:172` | `WriteArchitectureGraphV2` | `function` | نوشتن JSON نسخه `ArchitectureGraphV2` با سطح دسترسی `0600` |
| 40 | `indexer/internal/linker/pipeline.go:14` | `RunCrossRepoPipeline` | `function` | لینکر ۴ لایه نمادهای بین‌مخزنی |
| 41 | `indexer/internal/model/graph.go:4` | `RepoNode` | `struct` | ساختار گره منطبق با اسکیمای `task-hub` v2.0.0 |
| 42 | `indexer/internal/model/graph.go:13` | `RepoEdge` | `struct` | ساختار یال منطبق با اسکیمای `task-hub` v2.0.0 |
| 43 | `indexer/internal/model/graph.go:20` | `ArchitectureGraphV2` | `struct` | ساختار کل سند خروجی گراف در Go |
| 44 | `indexer/internal/model/graph.go:27` | `Symbol` | `struct` | مدل نماد AST و قرارداد نمایه‌شده |
| 45 | `indexer/internal/model/graph.go:41` | `Edge` | `struct` | یال جهت‌دار نماد/مخزن (`Tier 1..4`) |
| 46 | `indexer/internal/overlay/pr_blast_radius.go:11` | `PRImpactReport` | `struct` | خروجی گزارش شعاع انفجار موقت PR |
| 47 | `indexer/internal/overlay/pr_blast_radius.go:24` | `ComputeEphemeralOverlay` | `function` | پوشش فراخوان `ComputeEphemeralOverlayWithPeers` (خط ۲۹) |
| 48 | `indexer/internal/scanner/scanner.go:28` | `makeSymbolID` | `function` | تولید شناسه قطعی SHA-256 به قالب `sym_<16-hex>` |
| 49 | `indexer/internal/scanner/scanner.go:34` | `ScanRepositoryConcurrent` | `function` | اسکنر هم‌زمان چندزبانه مبتنی بر AST و Regex |
| 50 | `indexer/internal/scanner/scanner.go:105` | `extractFileSymbols` | `function` | ارجاع `.go` به AST و استخراج regex برای `.proto/.sol/.ts` |
| 51 | `indexer/internal/scanner/scanner.go:189` | `parseGoAST` | `function` | استخراج بومی `func` و `type` در Go با `go/ast` |

---

## ۴. ماتریس اعتبارسنجی قراردادهای `CodeGraphRPC`، اسکیماهای D1 و نمونه‌های کاربردی

### ۴.۱ ماتریس سطح `CodeGraphRPC` و مسیرهای HTTP

| متد / مسیر | امضا / رفتار | محدودیت نرخ / کش | یادداشت‌های ممیزی قرارداد |
| :--- | :--- | :---: | :--- |
| `getBlastRadius` | `(repo, symbolOrFile, maxHops?, caller?)` | بله / کش ۳۰۰ ثانیه‌ای KV | CTE معکوس (`1..4` گام، `40` گره)؛ انحراف شیء `caller` با `ai-mcp-server` |
| `traceCallChain` | `(symbol, depth?, caller?)` | بله / خیر | CTE پیش‌رو با `UNION ALL`؛ فاقد محافظ حلقه (`SEC-CG-03`) |
| `findSymbolReferences` | `(symbol, caller?)` | بله / خیر | پیوند ارجاعات ورودی (`LIMIT 40`) |
| `searchSymbols` | `(query, repo?, caller?)` | بله / خیر | جستجوی FTS5 BM25 (`LIMIT 25`)؛ عملگرها و خط تیره نقل‌قول نشده‌اند (`SEC-CG-03`) |
| `getRepoTopologyImpact` | `(repo, maxHops?, caller?)` | بله / خیر | مقدار ثابت `maxNodes=39` در `d1Queries.ts:180` مخزن چهلم `audit-engine` (`REPO-040`) را برش می‌دهد |
| `exportArchitectureGraph` | `(format: "json" = "json")` | **خیر / خیر** | خروجی `ArchitectureGraphV2` (`2.0.0`)؛ بدون محدودیت نرخ (`SEC-CG-04`) |
| `exportTaskHubArchitectureGraph` | `()` | **خیر / خیر** | ارجاع مستقیم به `exportArchitectureGraph("json")` |
| `invalidateRepoCache` | `(repoName: string)` | **خیر / تغییردهنده** | حذف پیشوندی `cg:blast:<repoName>:*`؛ فاقد احراز هویت (`SEC-CG-04`) |
| `ANY /health` · `POST /internal/alert-test` · `default` | وضعیت سلامت · پینگ بله · `403` | خیر | مسیر `/internal/alert-test` بدون احراز هویت از طریق `Fetcher` (`SEC-CG-04`) |

> **انحراف‌های بین‌مخزنی راستی‌آزمایی‌شده:** مخزن `ai-mcp-server` نام سرویس `metarang-code-graph-gateway` را انتظار دارد (در برابر `metarang-code-graph` در `wrangler.toml:1`)، ۳ امضای RPC و ساختار `{ subject, tier }` دچار ناهمگونی است، خطوط `14` و `20` فایل `wrangler.toml` دارای مقادیر جایگزین تامین‌نشده هستند و `main.go` هنوز نویسنده SQL برای D1 ندارد (`incremental-index.yml` و `nightly-self-heal.yml` در حال حاضر خروجی را در D1 ذخیره نمی‌کنند).

### ۴.۲ مایگریشن‌های Cloudflare D1 SQLite و FTS5

- **`0001_initial_graph.sql`:** ایجاد جداول `repos` (با قید سخت `is_public = 1`)، `files`، `symbols`، `edges`، جدول مجازی `symbols_fts` (`porter unicode61`)، ۵ ایندکس B-tree و تریگرهای `trg_symbols_ai`، `trg_symbols_ad` و `trg_symbols_au`.
- **`0002_repo_topology_federation.sql`:** افزودن ۴ ستون `domain_layer`، `science_branch`، `ci_profile` و `migration_status` به `repos` و ایجاد جدول `repo_topology_edges` (۸ چرخه و ۳ ایندکس).

### ۴.۳ نمونه‌های کاربردی Go CLI و TypeScript `CodeGraphRPC`

```bash
# خروجی گراف ArchitectureGraphV2 (v2.0.0) از repo-topology
cd indexer && go run ./cmd/codegraph-indexer --mode=export --topology-dir=../../repo-topology/topology --out=../architecture-graph.json

# اجرای نمایه‌سازی افزایشی AST (خروجی JSON)
go run ./cmd/codegraph-indexer --mode=incremental --repo=code-graph --root=.. --out=../code-graph.index.json

# محاسبه شعاع انفجار موقت PR در حافظه (بدون نوشتن در D1)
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

## ۵. دستورات دقیق نصب، همگام‌سازی، ساخت و آزمون

```bash
# نمایه‌ساز AST زبان Go 1.23 — بررسی ایستا، تست با تشخیص race و ساخت باینری
cd indexer && go vet ./... && go test -v -race ./... && go build -o ../codegraph-indexer ./cmd/codegraph-indexer

# دروازه Cloudflare Worker — نصب قطعی، بررسی تایپ و اجرای تست‌های Vitest
cd ../gateway && npm ci && npm run typecheck && npm test

# اعمال مایگریشن محلی D1 و اجرای سرور توسعه Wrangler
npx wrangler d1 migrations apply metarang-code-graph-db --local && npm run dev
```

**فهرست مجموعه آزمون (`6` فایل · `7` آزمون · `245` خط کد):** فایل‌های `scanner_test.go`، `pipeline_test.go`، `pr_blast_radius_test.go` و `taskhub_graph_test.go` (تست Go) به همراه `gateway/tests/contextGovernor.test.ts` و `gateway/tests/topologyFederation.test.ts` (`vitest 3.1.1`).

---

## ۶. ماتریس پیکربندی محیط و زمان اجرا

| کلید / پرچم | مکان و مقدار پیش‌فرض | کاربرد و وضعیت ممیزی |
| :--- | :--- | :--- |
| `name` / `workers_dev` | `wrangler.toml:1,8` · `metarang-code-graph` / `false` | نام ورکر خصوصی؛ مسدودسازی دسترسی عمومی `*.workers.dev` |
| `CODE_GRAPH_DB` | `wrangler.toml:11-15` · `metarang-code-graph-db` | پایگاه داده D1 + FTS5 (خط ۱۴ دارای مقدار جایگزین `REPLACE_WITH_D1_DATABASE_ID`) |
| `CODE_GRAPH_KV` | `wrangler.toml:18-20` · اتصال KV | کش شعاع انفجار و محدودیت نرخ (خط ۲۰ دارای مقدار جایگزین `REPLACE_WITH_KV_NAMESPACE_ID`) |
| `AI` / `BALE_ROUTER` | `wrangler.toml:23-30` · Workers AI / `BaleRouterRPC` | هوش مصنوعی اختیاری ۱۰ هزار نورون/روز؛ هشدارهای `metarang-github-bale-router` |
| `ORGANIZATION` / `SCHEMA_VERSION` | `[vars]` · `"WORLD-OF-METARANG"` / `"2.0.0"` | فضای نام سازمان و نسخه اسکیمای `ArchitectureGraphV2` |
| `DEFAULT_MAX_HOPS` / `HARD_MAX_HOPS` / `MAX_NODES_PER_QUERY` | `[vars]` · `"2"` / `"4"` / `"40"` | سقف پیمایش و حداکثر گره‌های بازگشتی در کنترل‌کننده زمینه |
| `PUBLIC_RATE_LIMIT_PER_MIN` / `INTERNAL_RATE_LIMIT_PER_MIN` / `CACHE_TTL_SECONDS` | `[vars]` · `"30"` / `"300"` / `"300"` | سهمیه نرخ لایه‌بندی‌شده و زمان نگهداری کش `cg:blast:*` |
| `--mode`, `--repo`, `--root`, `--changed-files`, `--dna`, `--topology-dir`, `--out` | `main.go:42-48` · پیش‌فرض `export`, `code-graph`, `.` | حالت اجرا، ریشه اسکن، فایل‌های تغییری، مسیر DNA و توپولوژی در Go CLI |
| `GOVERNANCE_APP_ID` / `GOVERNANCE_APP_PRIVATE_KEY` | متغیر/راز CI · پیش‌فرض `6097802` | صدور توکن کوتاه‌عمر GitHub App در `incremental-index.yml` |
| `CLOUDFLARE_API_TOKEN` / `CLOUDFLARE_ACCOUNT_ID` / `GEMINI_API_KEY` | رازهای GitHub | استقرار از راه دور D1/Worker (`deploy-worker.yml`) و دروازه‌های AI در `ci-actions@v2` |

---

## ۷. دروازه‌های چهارگانه بدون استثنای `ci-actions@v2` و یافته‌های فعال ممیزی

ورک‌فلو `.github/workflows/metarang-core.yml` **دروازه‌های چهارگانه بدون استثنای `ci-actions@v2`** (`governance`، `auto-ci`، `security-gate` و `ai-spec-gate`) را در کنار `pr-blast-radius-gate.yml` اجرا می‌کند. قوانین غیرقابل مذاکره شامل پین کردن ۴۰ کاراکتری SHA برای اکشن‌های شخص ثالث، پایان خط `LF`، استفاده از `SHA-256`، صف‌بندی متوالی هوش مصنوعی (`ai-spec-gate.needs: [governance, security-gate]`) و ممنوعیت مطلق دستورات دور زدن اسکنر امنیتی است.

| شناسه یافته | شدت | مکان دقیق | شواهد راستی‌آزمایی‌شده (`819c3c1ae5a56a0af420f0f1dc61c61dd6a4d7c5`) |
| :--- | :---: | :--- | :--- |
| `SEC-CG-01` | **CRITICAL** | `gateway/src/middleware/rateLimiter.ts:9-24` | خواندن-تغییر-نوشتن غیراتمی در KV امکان دور زدن هم‌زمان می‌دهد، در حالت `NaN` باز می‌ماند (`NaN >= limit` مقدار `false` دارد) و سهمیه `1,000` نوشتن روزانه رایگان KV را در کمتر از ۴ دقیقه با نرخ ۳۰۰ درخواست/دقیقه بدون `try/catch` تمام می‌کند. |
| `SEC-CG-02` | **CRITICAL** | `.github/workflows/metarang-core.yml:37,55` و `deploy-worker.yml:27` | خطای نحوی `${ secrets.GEMINI_API_KEY }` در خط ۵۵ (نبود آکولاد دوتایی) متن خام را عبور می‌دهد؛ خط ۳۷ `security-gate` را از `ai-spec-gate.needs` حذف کرده است؛ خط ۲۷ `deploy-worker.yml` شرط نامعتبر `secrets.*` در `if:` دارد و فاقد `permissions:` است. |
| `SEC-CG-03` | **HIGH** | `gateway/src/graph/d1Queries.ts:24,27-34,82-89,141,183-192` | تزریق نحوی و باگ معنایی FTS5 `MATCH` (حفظ `-`، `.` و `AND/OR/NOT/NEAR` سبب می‌شود `code-graph` به‌صورت `code NOT graph` اجرا شود و نقطه خطای `SQLITE_ERROR` بدهد)؛ کاراکترهای wildcard در `LIKE` اسکپ نشده‌اند؛ سه CTE با `UNION ALL` فاقد محافظ حلقه هستند (انفجار نمایی $O(d^4)$). |
| `SEC-CG-04` | **HIGH** | `gateway/src/index.ts:19-101,115-118` و `contextGovernor.ts:12-41` | مسیر بدون احراز هویت `POST /internal/alert-test` امکان هرزنامه بله از طریق `Fetcher` می‌دهد؛ متدهای `invalidateRepoCache` و `exportArchitectureGraph` بدون محدودیت هستند؛ `Number.isNaN` روی ورودی رشته‌ای `hops: NaN` می‌سازد؛ داک‌استرینگ‌های پاک‌سازی‌نشده ریسک تزریق غیرمستقیم پرامپت دارند. |
| `SEC-CG-05` | **HIGH** | `indexer/internal/scanner/scanner.go:39-58,107-121,189-209` | اسکنر Go پیوندهای نمادین (symlink) خارج از ریشه مخزن را دنبال می‌کند، کل فایل را پیش از بررسی سقف ۲ مگابایت می‌خواند (و برای `.go` سقف را کاملاً دور می‌زند)، شمارش خطوط $O(M \cdot L)$ با `strings.Count` دارد و برش بایتی `doc[:200]` متن UTF-8 فارسی/چینی را خراب می‌کند. |
| `SEC-CG-06` | **HIGH** | `indexer/` (۱۲ فایل) و `incremental-index.yml:38-41,52` | ۱۲ حاشیه‌نویسی سرکوب ایستا برای قاعده `G304` ابزار `gosec` در `main.go`، `scanner.go`، `taskhub_graph.go` و تست‌ها ناقض سیاست عدم استثنای `ci-actions` است؛ متغیر `TARGET_REPO` بدون اعتبارسنجی در `gh api` تزریق می‌شود و به فایل ناموجود `indexer/go.sum` ارجاع داده شده است. |
| `PERF-CG-01` | **HIGH** | `gateway/migrations/0001_initial_graph.sql:64-87` | ستون `symbol_id` در `symbols_fts` به‌صورت `UNINDEXED` تعریف شده و باعث اسکن کامل جدول FTS5 در تریگرهای `trg_symbols_ad`/`au` می‌شود؛ ایندکس‌های `symbols(qualified_name)`، `symbols(file_id)` و `files(path)` وجود ندارند. |
| `PERF-CG-02` | **MEDIUM** | `pr_blast_radius.go:74-96` و `main.go:111-113` | حالت `pr-overlay` فقط مخزن محلی را اسکن می‌کند (`0` یال بین‌مخزنی)، در هر گام پیمایش خطی روی `baseEdges` بدون سقف بالایی `maxHops` انجام می‌دهد و ورک‌فلوهای همگام‌سازی خروجی را در D1 ذخیره نمی‌کنند. |
| `DEBT-CG-01` | **MEDIUM** | `gateway/package.json:13-14` و `gateway/tests/` | وابستگی‌های استفاده‌نشده `@modelcontextprotocol/sdk` و `zod`؛ پوشش تست `0%` روی `index.ts`، `rateLimiter.ts`، `telemetry.ts`، `sliceSymbolRow`، ۴ مورد از ۶ تابع `d1Queries.ts` و `main.go`؛ سقف پویای مخازن فعال (۴۱ مخزن) باعث حذف `REPO-040` می‌شود. |

---

## ۸. گردش کار Issue-First در `task-hub`، نقشه راه (`MR-CG-01`..`05`)، امتیاز XP و ۵ خزانه حاکمیتی

کامیت مستقیم روی شاخه `main` ممنوع است. هر تغییر باید از طریق نقطه ورود واحد در **`WORLD-OF-METARANG/task-hub`** انجام شود: (۱) ایجاد، تخصیص و اتصال ایشو زیرمجموعه به اپیک والد در `task-hub` **پیش از** پوش کردن شاخه؛ (۲) ثبت کامیت با `git commit -s` (امضای DCO) و درج `Task-UID`، شناسه `Citizen-ID` احراز هویت‌شده با **احراز هویت یکپارچه تونل زمان (SSO)** و `Closes WORLD-OF-METARANG/code-graph#<issue>`؛ (۳) تکمیل مستند دوزبانه `docs/tasks/<TASK-UID>/README.md`. پول‌ریکوئست‌های ادغام‌شده به‌طور خودکار در **دفترکل منصفانه امتیاز XP و رزومه بین‌المللی** ثبت می‌شوند.

### نقشه راه اولویت‌بندی‌شده اصلاح و تکامل (`WORLD-OF-METARANG/task-hub`)

| شناسه تسک | اولویت | ابتکار مهندسی | معیارهای پذیرش |
| :--- | :---: | :--- | :--- |
| `MR-CG-01` | **P0** | هم‌ترازی قرارداد `CodeGraphRPC` و ایمن‌سازی `/internal/alert-test` | یکپارچه‌سازی نام ورکر (`metarang-code-graph`)، امضاهای RPC و اعتبارسنجی `zod` برای `{ subject, tier }`؛ محدودسازی یا حذف `/internal/alert-test` و `invalidateRepoCache`؛ استفاده از `Number.isFinite`. |
| `MR-CG-02` | **P0** | جایگزینی محدودکننده KV و مقاوم‌سازی FTS5 و CTEها | مهاجرت به `[[ratelimits]]` یا Durable Object؛ نقل‌قول توکن‌های FTS5؛ اسکپ کردن `LIKE`؛ افزودن محافظ حلقه به هر ۳ CTE بازگشتی؛ محدودسازی و پاک‌سازی `SlicedSymbol`. |
| `MR-CG-03` | **P1** | اصلاح ۵ ورک‌فلو CI و حذف ۱۲ حاشیه‌نویسی `G304` | اصلاح `${{ secrets.GEMINI_API_KEY }}`، افزودن `security-gate` به `ai-spec-gate.needs`، اصلاح خط ۲۷ `deploy-worker.yml`، اعتبارسنجی `TARGET_REPO`، نقل‌قول `$GH_BASE_REF` و بررسی مهار مسیر ریشه. |
| `MR-CG-04` | **P1** | مقاوم‌سازی اسکنر Go، FTS5 با محتوای خارجی و اتصال واقعی D1 | رد پیوندهای نمادین، بررسی حجم پیش از خواندن با `os.Stat`، نمایه‌سازی خط $O(N)$، برش امن UTF-8 بر پایه rune، مایگریشن `0003`، افزایش سقف پویای ۴۱+ مخزن و نوشتن SQL دسته‌ای در D1. |
| `MR-CG-05` | **P2** | آزمون‌های واقعی SQLite/Miniflare برای دروازه و نمایه‌ساز | پوشش تمام متدهای `CodeGraphRPC`، کوئری‌های حساس FTS5، CTEهای حلقوی، `sliceSymbolRow`، خطاهای محدودیت نرخ و آزمون‌های منفی CLI/اسکنر. |

### ۵ خزانه حاکمیتی همگام‌سازی‌شده (`AUDIT-v2026.12.19-R3`)

| خزانه | مخزن حاکمیتی | مسیر سند مرجع |
| :---: | :--- | :--- |
| **۱** | [`WORLD-OF-METARANG/audit-engine`](https://github.com/WORLD-OF-METARANG/audit-engine) | `catalog/ai-mcp-graph/code-graph/FORENSIC_DOSSIER.md` و `technical-analysis.json` |
| **۲** | [`WORLD-OF-METARANG/code-graph`](https://github.com/WORLD-OF-METARANG/code-graph) | `snapshots/repos/code-graph.symbols.json` (در شاخه مش هوشمندی) |
| **۳** | [`WORLD-OF-METARANG/repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) | `topology/agents-guides/code-graph.GEMINI.md` (آینه‌شده در `./GEMINI.md`) |
| **۴** | [`WORLD-OF-METARANG/executive-specs`](https://github.com/WORLD-OF-METARANG/executive-specs) | `architecture/dossiers/ai-mcp-graph/code-graph-charter.md` |
| **۵** | [`WORLD-OF-METARANG/metarang-media`](https://github.com/WORLD-OF-METARANG/metarang-media) | `geo-dossiers/code-graph.md` و `llms.txt` |

---

<!-- METARANG-GOV-GRAPH:START -->
## گراف زندهٔ حاکمیت، توپولوژی میان‌مخزنی و گوگل‌شیت مرکزی

![GOV-STAGE-11](https://img.shields.io/badge/Governance-PR_%E2%86%92_main_(ci--actions%40v2)-10b981)

- **نقش رسمی و لایهٔ معماری:** `code-graph` · `edge` / `ai-codebase-intelligence` (`ci_profile: go-cloudflare-d1`) — Go AST symbol indexer & Cloudflare D1 FTS5 polyrepo code intelligence gateway | نمایه‌ساز AST با Go و درگاه هوش کدنویسی D1/FTS5 در کل مخازن متارنگ
- **مسیر تحویل GOV-STAGE-11:** مسیر استاندارد `PR -> main` با گیت‌های حاکمیتی (`dokploy_stage_enabled: false`)
- **مخزن‌های صفحهٔ کنترل حاکمیت:** [`.github`](https://github.com/WORLD-OF-METARANG/.github) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`executive-specs`](https://github.com/WORLD-OF-METARANG/executive-specs) · [`repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) · [`code-graph`](https://github.com/WORLD-OF-METARANG/code-graph) · [`audit-engine`](https://github.com/WORLD-OF-METARANG/audit-engine) · [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`github-bale-router`](https://github.com/WORLD-OF-METARANG/github-bale-router) · [`core-algorithms`](https://github.com/WORLD-OF-METARANG/core-algorithms) · [قانون اساسی زنده `v2.3.0`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/constitution/governance-constitution.json)
- **تأمین‌کنندگان بالادستی:** [`github-bale-router`](https://github.com/WORLD-OF-METARANG/github-bale-router) · [`repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub)
- **مصرف‌کنندگان پایین‌دستی (همتایان `LOCKSTEP`):** [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`multiverse-foundation`](https://github.com/WORLD-OF-METARANG/multiverse-foundation) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub)
- **الگوریتم‌های ثبت‌شدهٔ هسته (`GOV-ALGO-10`):** [`ALG-AI-01`](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/indexer/internal/linker/pipeline.go#L14-L93) (RunCrossRepoPipeline) · [`ALG-AI-02`](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/gateway/src/graph/d1Queries.ts#L4-L62) (getBlastRadius) · [رجیستری مرکزی](https://github.com/WORLD-OF-METARANG/core-algorithms/blob/main/catalog/algorithms-registry.json)
- **گوگل‌شیت مرکزی ۱۰ تبه (لینک‌های مستقیم عمومی با سطح Commenter):** [1. `Discussions_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1003#gid=1003) · [2. `Repo_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=0#gid=0) · [3. `Issues_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1002#gid=1002) · [4. `Dashboard_Summary`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1001#gid=1001) · [5. `Repo_Readmes_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=656180027#gid=656180027) · [6. `Org_Audit_Snapshots`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1005#gid=1005) · [7. `Contributors_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=483767247#gid=483767247) · [8. `Forensic_Bugs_Tracker`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=491700838#gid=491700838) · [9. `Historical_Tasks_Catalog`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=25717900#gid=25717900) · [10. `Core_Algorithms_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1804485187#gid=1804485187)
<!-- METARANG-GOV-GRAPH:END -->

</div>
