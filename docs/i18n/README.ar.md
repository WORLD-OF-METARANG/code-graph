<!-- METARANG-7LANG-HEADER-START -->
<!-- METARANG-DOC-REV: 2026-12-20T20:34:06Z | 695573dbb0a5 -->
<div dir="rtl" lang="ar-SA" itemscope itemtype="https://schema.org/SoftwareSourceCode">
  <meta itemprop="name" content="WORLD-OF-METARANG / code-graph" />
  <meta itemprop="codeRepository" content="https://github.com/WORLD-OF-METARANG/code-graph" />
  <meta itemprop="programmingLanguage" content="Go, TypeScript, SQLite D1, FTS5" />
  <meta itemprop="license" content="https://www.gnu.org/licenses/agpl-3.0" />
  <meta itemprop="version" content="AUDIT-v2026.12.19-R3" />
  <meta itemprop="inLanguage" content="ar-SA" />

![Audit Version](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-audit-version.svg) ![Org Repo Readiness](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-stability.svg) ![8 Operational Flows](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-operational-flows.svg)

**اللغات الرسمية (7/7):** [English](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/README.md) · [فارسی](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.fa.md) · [العربية](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.ar.md) · [Русский](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.ru.md) · [简体中文](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.zh.md) · [Türkçe](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.tr.md) · [日本語](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.ja.md)

> **الدور المعماري (`ai-mcp-graph` · `REPO-009`):** مفهرس رموز AST متعدد المستودعات، محرك حساب نطاق التأثير (Blast Radius) عبر المستودعات، مصدّر مخطط البنية ثلاثي الأبعاد لـ `task-hub` (`ArchitectureGraphV2`)، وبوابة RPC حافية خاصة على Cloudflare D1/FTS5 (`CodeGraphRPC`) لمنظومة **عالم متارنغ (ميتافيرس الألوان)** المكوّنة من 41 مستودعًا نشطًا.
<!-- METARANG-7LANG-HEADER-END -->

# WORLD-OF-METARANG / `code-graph` (`REPO-009`)

الخدمة الرسمية الخالية من الخوادم لـ **الرسم البياني المعرفي متعدد المستودعات، محرك نطاق تأثير طلبات الدمج المؤقت، وبوابة RPC الحافية** (`metarang-code-graph`) لمنظومة **عالم متارنغ (ميتافيرس الألوان)** مفتوحة المصدر المكوّنة من 41 مستودعًا نشطًا (`GNU AGPL-3.0-only`)، مصممة لدعم وكلاء الذكاء الاصطناعي المستقلين، وأمان إعادة الهيكلة قبل الدمج، ومقياس **أكثر من 100 مليون** مستخدم متزامن على Cloudflare Workers Free Tier وGitHub Actions.

---

## 1. الدور المعماري وجدول التصنيف الحوكمي رباعي الأبعاد (4D Taxonomy)

يجمع المستودع `WORLD-OF-METARANG/code-graph` (`REPO-009`) بين ماسح متزامن لـ AST والعقود بلغة **Go 1.23** خالٍ من التبعيات الخارجية (`indexer/`) وعامل **Cloudflare Worker بلغة TypeScript** (`gateway/`، باسم الخدمة `metarang-code-graph`) يقدّم استعلامات CTE العودية على **D1 SQLite**، والبحث النصي الكامل **FTS5 BM25**، والتخزين المؤقت وتحديد المعدل عبر **KV**، وخيار **Workers AI**، وروابط الخدمة الخاصة (**Service Bindings**: `CodeGraphRPC` و`BaleRouterRPC`). تم التحقق من جميع القيم أدناه مباشرة مقابل الالتزام المرجعي `819c3c1ae5a56a0af420f0f1dc61c61dd6a4d7c5` (`AUDIT-v2026.12.19-R3`).

| البعد الحوكمي | القيمة الموثّقة | مصدر الدليل |
| :--- | :--- | :--- |
| **معرّف واسم المستودع** | `REPO-009` · `WORLD-OF-METARANG/code-graph` | `audit-engine/catalog/index-40-repos.json` |
| **الفرع العلمي** | `ai-mcp-graph` (`stage3-ai-mcp`، مجموعة DNA: `Edge Nervous System`) | `technical-analysis.json` (`2.3.0`) |
| **مستوى التنفيذ** | `Edge-Worker` (`cloudflare-edge-worker`) + أداة Go CLI في GitHub Actions | `gateway/wrangler.toml`, `metarang.dna.json` |
| **مستوى الحرج والجاهزية** | `Tier-1-Mission-Critical` · **`81%`** (`AUDIT-v2026.12.19-R3`) | `FORENSIC_DOSSIER.md` |
| **تجزئة الالتزام المرجعي** | `819c3c1ae5a56a0af420f0f1dc61c61dd6a4d7c5` (`origin/main`) | `git rev-parse origin/main` |
| **حجم قاعدة الشيفرة** | `45` ملفًا (`0` ملفات `.pyc`) · `1,702` سطر مصدر وسير عمل (`1,947` سطرًا إجماليًا) | فحص Git + AST الحتمي |
| **الرموز والاختبارات** | **`51`** رمز AST/سير عمل · **`7`** اختبارات في **`6`** ملفات اختبار (`245` سطرًا) | `code-graph.symbols.json` |
| **الحزمة التقنية الأساسية** | مكتبة Go 1.23 القياسية، TypeScript 5.8، D1/FTS5 (`.md(16), .go(10), .ts(8), .json(5), .yml(5)`) | `go.mod`, `gateway/package.json` |
| **الرخصة والملكية** | `AGPL-3.0-only` · `@hosseinqadiri` (`HM-2000001`) | `LICENSE`, `.github/CODEOWNERS` |
| **أقران القفل الذري** | `ai-mcp-server`, `task-hub`, `repo-topology`, `ci-actions`, `github-bale-router`, `audit-engine` | تدقيق RPC وسير العمل عبر المستودعات |
| **النطاقات الخارجية المستهلكة** | `api.github.com` (التطبيق `6097802`)، `tapi.bale.ai` (`BaleRouterRPC`) | `incremental-index.yml`, `telemetry.ts` |

---

## 2. البنية المعمارية عبر المستودعات وطوبولوجيا التنفيذ

يفصل `code-graph` التحليل الثقيل متعدد المستودعات عن طبقة الاستعلام الحافية منخفضة الكمون عبر مستويين عديمي الحالة:

1. **مستوى الفهرسة المؤقتة والتراكب بلغة Go 1.23 (`indexer/`):** بدون أي تبعيات Go خارجية. يمسح ملفات `.go` (`go/parser` + `go/ast`) و`.ts`/`.tsx` و`.proto` و`.sol` بالتوازي، ويولّد معرّفات رموز حتمية بتجزئة SHA-256 (`sym_<16-hex>`)، ويربط العقود عبر المستودعات ضمن 4 مستويات أولوية (gRPC/Proto وSolidity/ABI وREST/OpenAPI وصادرات SDK)، وينفّذ حساب نطاق تأثير PR في الذاكرة (`ComputeEphemeralOverlayWithPeers`)، ويصدّر `ArchitectureGraphV2` (`2.0.0`) من `repo-topology`.
2. **مستوى بوابة RPC الحافية الخاصة (`gateway/`):** يضبط العامل `metarang-code-graph` الخيار `workers_dev = false` (تعيد الطلبات العامة `403`)، ويكشف `CodeGraphRPC` (`WorkerEntrypoint`) عبر Cloudflare Service Bindings إلى `ai-mcp-server`. تُنفَّذ استعلامات CTE العودية المحدودة على D1 (افتراضي `2` قفزة، حد أقصى `4` قفزات، حد أقصى `40` عقدة) والبحث النصي FTS5 BM25 على `CODE_GRAPH_DB` بإدارة `contextGovernor.ts` و`CODE_GRAPH_KV` و`BaleRouterRPC`.

### مخطط تدفق البنية المعمارية

```mermaid
flowchart LR
  subgraph SRC["مصادر المستودعات المتعددة"]
    REPOS["41 مستودعًا نشطًا عامًا\n(Go · TS · Proto · Sol)"]
    TOPO["repo-topology\n(repos.json · edges.json)"]
    DNA["metarang.dna.json\n(atomic_lock_peers)"]
  end

  subgraph IDX["مفهرس Go 1.23 (GitHub Actions)"]
    SCAN["scanner.go\nScanRepositoryConcurrent"]
    LINK["pipeline.go\nRunCrossRepoPipeline"]
    OVER["pr_blast_radius.go\nComputeEphemeralOverlay"]
    EXP["taskhub_graph.go\nBuildGraphFromTopologyDir"]
  end

  subgraph EDGE["Cloudflare Worker (metarang-code-graph)"]
    D1[("D1 SQLite + FTS5\nrepos · files · symbols · edges\nsymbols_fts · repo_topology_edges")]
    KV[("مساحة KV\nذاكرة التأثير وتحديد المعدل")]
    RPC["CodeGraphRPC\n(WorkerEntrypoint)"]
    GOV["contextGovernor.ts\nالحدود وSlicedSymbol"]
  end

  subgraph CONS["مستهلكو المنظومة"]
    MCP["ai-mcp-server\n(/mcp و /mcp/dev)"]
    HUB["task-hub\n(عارض ArchitectureGraphV2 ثلاثي الأبعاد)"]
    BALE["github-bale-router\n(BaleRouterRPC)"]
    CI["ci-actions@v2\n(بوابة PR)"]
  end

  REPOS --> SCAN --> LINK --> OVER --> CI
  DNA --> OVER
  TOPO --> EXP --> HUB
  LINK -. "إدخال SQL دفعي إلى D1 (MR-CG-04)" .-> D1
  D1 <--> RPC
  KV <--> RPC
  RPC <--> GOV
  MCP <-->|"Service Binding"| RPC
  RPC -->|"notifyRepo"| BALE
  RPC -->|"exportTaskHubArchitectureGraph"| HUB
```

### مخطط تسلسل استعلام RPC وتنبيهات PR المؤقتة

```mermaid
sequenceDiagram
  autonumber
  participant Agent as ai-mcp-server / وكيل الذكاء الاصطناعي
  participant RPC as CodeGraphRPC (index.ts)
  participant KV as checkRateLimit / الذاكرة المؤقتة (KV)
  participant D1 as d1Queries.ts (D1 SQLite)
  participant Gov as contextGovernor.ts
  participant Bale as BaleRouterRPC

  Agent->>RPC: getBlastRadius(repo, symbolOrFile, maxHops, caller)
  RPC->>KV: checkRateLimit(env, caller.subject, caller.tier)
  alt تجاوز الحد
    KV-->>RPC: { allowed: false, limit }
    RPC-->>Agent: { ok: false, error: "RATE_LIMIT_EXCEEDED" }
  else مسموح
    RPC->>KV: get("cg:blast:...")
    alt إصابة الذاكرة المؤقتة
      KV-->>RPC: حمولة JSON مخبأة
      RPC-->>Agent: { ok: true, cached: true, data }
    else إخفاق الذاكرة المؤقتة
      RPC->>D1: getBlastRadius(CODE_GRAPH_DB, repo, symbolOrFile, maxHops)
      D1->>Gov: enforceContextLimits(requestedHops, 2, 4, 40)
      D1->>D1: تنفيذ CTE عودي على symbols + files + edges
      D1->>Gov: sliceSymbolRow(row) (حد 240 حرفًا)
      D1-->>RPC: { seed, hops, truncated, impacted_repos, nodes }
      RPC->>KV: put(cacheKey, JSON, ttl=300s)
      RPC-->>Agent: { ok: true, cached: false, data }
    end
  end
  Agent->>RPC: POST /internal/alert-test (أو خطاف خطأ حرج)
  RPC->>Bale: notifyBaleCritical -> notifyRepo("code-graph", msg)
  Bale-->>RPC: { ok: true, repo, chat_id }
```

---

## 3. تشريح قاعدة الشيفرة والجدول الكامل للرموز المفهرسة (جميع الرموز الـ 51)

توزيع المجلدات: `indexer/` (ماسح AST بلغة Go 1.23، رابط رباعي المستويات، تراكب PR، ومصدّر الطوبولوجيا)، `gateway/` (بوابة RPC لـ Cloudflare Worker، ترحيلات D1، واختبارات Vitest)، `.github/workflows/` (5 مسارات CI/CD)، و`docs/` (حزم القضايا ووثائق تسليم المهام). جميع الرموز الـ **51** المفهرسة في `code-graph/snapshots/repos/code-graph.symbols.json` (`819c3c1ae5a56a0af420f0f1dc61c61dd6a4d7c5`):

| # | المسار والسطر | الرمز | النوع | الدور المعماري |
| :-: | :--- | :--- | :--- | :--- |
| 1 | `.github/workflows/deploy-worker.yml:1` | `Deploy Cloudflare Worker & D1 Migrations` | `workflow` | يختبر ويطبّق ترحيلات D1 وينشر `gateway/` |
| 2 | `.github/workflows/incremental-index.yml:1` | `Incremental Code-Graph Indexer` | `workflow` | بوابة المستودع العام (التطبيق `6097802`) + مفهرس Go |
| 3 | `.github/workflows/metarang-core.yml:1` | `MetaRang Unified Governance & CI` | `workflow` | يستدعي بوابات `ci-actions@v2` القابلة لإعادة الاستخدام |
| 4 | `.github/workflows/nightly-self-heal.yml:1` | `Nightly Self-Healing Graph Sync` | `workflow` | فحص يومي (`02:00 UTC`) لتصدير مخطط البنية |
| 5 | `.github/workflows/pr-blast-radius-gate.yml:1` | `Code-Graph CI & Ephemeral PR Blast-Radius Gate` | `workflow` | اختبارات race لـ Go وتراكب `pr-overlay` وفحص البوابة |
| 6 | `gateway/src/graph/contextGovernor.ts:1` | `ContextLimits` | `interface` | عقد حدود الاجتياز `{ hops, maxNodes }` |
| 7 | `gateway/src/graph/contextGovernor.ts:6` | `enforceContextLimits` | `function` | يقيّد القفزات ضمن `1..4` (الافتراضي `2`) |
| 8 | `gateway/src/graph/contextGovernor.ts:20` | `SlicedSymbol` | `interface` | نموذج رمز مضغوط وآمن لنافذة سياق LLM |
| 9 | `gateway/src/graph/contextGovernor.ts:30` | `sliceSymbolRow` | `function` | يحوّل صف D1 إلى `SlicedSymbol` بحد 240 حرفًا للوثائق |
| 10 | `gateway/src/graph/d1Queries.ts:4` | `getBlastRadius` | `function` | CTE عكسي يحسب المستودعات المتأثرة |
| 11 | `gateway/src/graph/d1Queries.ts:64` | `traceCallChain` | `function` | CTE أمامي يتتبع سلسلة الاستدعاءات الصادرة |
| 12 | `gateway/src/graph/d1Queries.ts:116` | `findSymbolReferences` | `function` | البحث عن المراجع الواردة المباشرة (`LIMIT 40`) |
| 13 | `gateway/src/graph/d1Queries.ts:136` | `searchSymbolsFTS5` | `function` | بحث نصي كامل FTS5 BM25 (`LIMIT 25`) |
| 14 | `gateway/src/graph/d1Queries.ts:171` | `getRepoTopologyImpact` | `function` | CTE عودي على `repo_topology_edges` |
| 15 | `gateway/src/graph/d1Queries.ts:217` | `exportArchitectureGraph` | `function` | يبني `ArchitectureGraphV2` (`2.0.0`) من D1 |
| 16 | `gateway/src/index.ts:18` | `CodeGraphRPC` | `class` | نقطة دخول `WorkerEntrypoint<Env>` (جميع أساليب RPC الـ 8) |
| 17 | `gateway/src/index.ts:84` | `CodeGraphRPC.exportArchitectureGraph` | `rpc_method` | يصدّر `ArchitectureGraphV2` بصيغة JSON |
| 18 | `gateway/src/index.ts:91` | `CodeGraphRPC.exportTaskHubArchitectureGraph` | `rpc_method` | اسم مستعار للتصدير لعارض `task-hub` ثلاثي الأبعاد |
| 19 | `gateway/src/index.ts:96` | `CodeGraphRPC.invalidateRepoCache` | `rpc_method` | يحذف مفاتيح KV ببادئة `cg:blast:<repo>:` |
| 20 | `gateway/src/index.ts:105` | `CodeGraphRPC.fetch` | `rpc_method` | معالج HTTP لمسارات `/health` و`/internal/alert-test` و`403` |
| 21 | `gateway/src/middleware/rateLimiter.ts:3` | `checkRateLimit` | `function` | محدد معدل بدلو دقيقة واحدة عبر KV |
| 22 | `gateway/src/middleware/telemetry.ts:3` | `logStructured` | `function` | مسجل JSON مهيكل (`metarang-code-graph`) |
| 23 | `gateway/src/middleware/telemetry.ts:19` | `notifyBaleCritical` | `function` | يستدعي `BALE_ROUTER.notifyRepo(...)` |
| 24 | `gateway/src/types/env.ts:1` | `BaleRouterRPC` | `interface` | عقد ربط الخدمة لتنبيهات Bale |
| 25 | `gateway/src/types/env.ts:9` | `Env` | `interface` | روابط D1/KV/AI/Service ومتغيرات العامل |
| 26 | `gateway/src/types/env.ts:24` | `CallerTier` | `type` | فئة المستدعي (`"public" \| "internal"`) |
| 27 | `gateway/src/types/env.ts:26` | `ArchitectureGraphV2` | `interface` | عقد مخطط المنظمة إصدار `2.0.0` |
| 28 | `indexer/cmd/codegraph-indexer/main.go:17` | `dnaGuardDoc` | `struct` | يحلّل `atomic_lock_peers` من ملف DNA |
| 29 | `indexer/cmd/codegraph-indexer/main.go:23` | `defaultSeedGraph` | `function` | مخطط بذري احتياطي من 6 عقد و4 حواف |
| 30 | `indexer/cmd/codegraph-indexer/main.go:41` | `main` | `function` | موجّه CLI لأوضاع `export` و`incremental` و`full` و`pr-overlay` |
| 31 | `indexer/internal/exporter/taskhub_graph.go:14` | `topologyRepoEntry` | `struct` | نموذج إدخال مستودع في `repos.json` |
| 32 | `indexer/internal/exporter/taskhub_graph.go:22` | `topologyReposWrapper` | `struct` | غلاف بديل `{ repositories: [...] }` |
| 33 | `indexer/internal/exporter/taskhub_graph.go:26` | `topologyEdgeEntry` | `struct` | نموذج إدخال حافة في `edges.json` |
| 34 | `indexer/internal/exporter/taskhub_graph.go:33` | `topologyEdgesDoc` | `struct` | وثيقة الجذر `{ edges: [...] }` |
| 35 | `indexer/internal/exporter/taskhub_graph.go:38` | `MapDomainLayerToGraphLayer` | `function` | يطبع الطبقات إلى `core/edge/external/repos` |
| 36 | `indexer/internal/exporter/taskhub_graph.go:59` | `MapRelationToCycle` | `function` | يربط العلاقات بدورات `i18n/ci/ai-qa/task/runtime` |
| 37 | `indexer/internal/exporter/taskhub_graph.go:75` | `formatLabel` | `function` | يحوّل اسم المستودع إلى عنوان عرض |
| 38 | `indexer/internal/exporter/taskhub_graph.go:89` | `BuildGraphFromTopologyDir` | `function` | يحمّل ويزيل التكرار ويرتّب مخطط الطوبولوجيا |
| 39 | `indexer/internal/exporter/taskhub_graph.go:172` | `WriteArchitectureGraphV2` | `function` | يكتب JSON لـ `ArchitectureGraphV2` بصلاحية `0600` |
| 40 | `indexer/internal/linker/pipeline.go:14` | `RunCrossRepoPipeline` | `function` | رابط رموز رباعي المستويات عبر المستودعات |
| 41 | `indexer/internal/model/graph.go:4` | `RepoNode` | `struct` | بنية العقدة المتوافقة مع `task-hub` v2.0.0 |
| 42 | `indexer/internal/model/graph.go:13` | `RepoEdge` | `struct` | بنية الحافة المتوافقة مع `task-hub` v2.0.0 |
| 43 | `indexer/internal/model/graph.go:20` | `ArchitectureGraphV2` | `struct` | مستند التصدير الأعلى بلغة Go |
| 44 | `indexer/internal/model/graph.go:27` | `Symbol` | `struct` | نموذج الرمز المفهرس من AST والعقود |
| 45 | `indexer/internal/model/graph.go:41` | `Edge` | `struct` | حافة موجّهة بين الرموز/المستودعات (`Tier 1..4`) |
| 46 | `indexer/internal/overlay/pr_blast_radius.go:11` | `PRImpactReport` | `struct` | تقرير نطاق تأثير PR المؤقت |
| 47 | `indexer/internal/overlay/pr_blast_radius.go:24` | `ComputeEphemeralOverlay` | `function` | غلاف يستدعي `ComputeEphemeralOverlayWithPeers` (`L29`) |
| 48 | `indexer/internal/scanner/scanner.go:28` | `makeSymbolID` | `function` | معرّف SHA-256 حتمي بصيغة `sym_<16-hex>` |
| 49 | `indexer/internal/scanner/scanner.go:34` | `ScanRepositoryConcurrent` | `function` | ماسح متزامن متعدد اللغات لـ AST وRegex |
| 50 | `indexer/internal/scanner/scanner.go:105` | `extractFileSymbols` | `function` | يوجّه `.go` إلى AST ويستخرج `.proto/.sol/.ts` بـ regex |
| 51 | `indexer/internal/scanner/scanner.go:189` | `parseGoAST` | `function` | مستخرج أصلي لـ `func` و`type` عبر `go/ast` |

---

## 4. مصفوفة التحقق من عقود `CodeGraphRPC` ومخططات D1 وأمثلة الاستخدام

### 4.1 مصفوفة واجهة `CodeGraphRPC` ومسارات HTTP

| الدالة / المسار | التوقيع / السلوك | تحديد المعدل / التخزين المؤقت | ملاحظات التدقيق الجنائي |
| :--- | :--- | :---: | :--- |
| `getBlastRadius` | `(repo, symbolOrFile, maxHops?, caller?)` | نعم / KV لمدة 300 ثانية | CTE عكسي (`1..4` قفزات، `40` عقدة)؛ انحراف `caller` مع `ai-mcp-server` |
| `traceCallChain` | `(symbol, depth?, caller?)` | نعم / لا | CTE أمامي بـ `UNION ALL`؛ يفتقر لحارس الدورات (`SEC-CG-03`) |
| `findSymbolReferences` | `(symbol, caller?)` | نعم / لا | ربط المراجع الواردة (`LIMIT 40`) |
| `searchSymbols` | `(query, repo?, caller?)` | نعم / لا | FTS5 BM25 (`LIMIT 25`)؛ الرموز `-`/`.` والعوامل غير محاطة بعلامات اقتباس (`SEC-CG-03`) |
| `getRepoTopologyImpact` | `(repo, maxHops?, caller?)` | نعم / لا | يثبّت `maxNodes=39` (`d1Queries.ts:180`) مما يقتطع المستودع الأربعين `audit-engine` (`REPO-040`) |
| `exportArchitectureGraph` | `(format: "json" = "json")` | **لا / لا** | يعيد `ArchitectureGraphV2` (`2.0.0`)؛ غير خاضع لتحديد المعدل (`SEC-CG-04`) |
| `exportTaskHubArchitectureGraph` | `()` | **لا / لا** | اختصار يستدعي `exportArchitectureGraph("json")` |
| `invalidateRepoCache` | `(repoName: string)` | **لا / تعديل** | يحذف `cg:blast:<repoName>:*`؛ غير مصادق عليه (`SEC-CG-04`) |
| `ANY /health` · `POST /internal/alert-test` · `default` | JSON للصحة · إشعار Bale · `403` | لا | `/internal/alert-test` غير مصادق عبر `Fetcher` (`SEC-CG-04`) |

> **الانحرافات الموثّقة عبر المستودعات:** يتوقع `ai-mcp-server` اسم الخدمة `metarang-code-graph-gateway` (مقابل `metarang-code-graph` في `wrangler.toml:1`)، وتوجد 3 تواقيع RPC مزاحة وتباين في `{ subject, tier }`، وتحتوي الأسطر `14,20` في `wrangler.toml` على معرّفات بديلة غير مهيّأة، ويفتقر `main.go` إلى كاتب SQL لـ D1 (حيث تعمل `incremental-index.yml` و`nightly-self-heal.yml` كقوالب غير حافظة).

### 4.2 ترحيلات Cloudflare D1 SQLite وFTS5

- **`0001_initial_graph.sql`:** ينشئ جداول `repos` (بشرط `is_public = 1`) و`files` و`symbols` و`edges` والجدول الافتراضي `symbols_fts` (`porter unicode61`)، و5 فهارس B-tree، والمشغّلات `trg_symbols_ai` و`trg_symbols_ad` و`trg_symbols_au`.
- **`0002_repo_topology_federation.sql`:** يضيف الأعمدة `domain_layer` و`science_branch` و`ci_profile` و`migration_status` إلى `repos` وينشئ جدول `repo_topology_edges` (8 دورات و3 فهارس).

### 4.3 مقتطفات استخدام Go CLI وTypeScript `CodeGraphRPC`

```bash
# تصدير ArchitectureGraphV2 (v2.0.0) من repo-topology
cd indexer && go run ./cmd/codegraph-indexer --mode=export --topology-dir=../../repo-topology/topology --out=../architecture-graph.json

# تشغيل الفهرسة التزايدية لـ AST (مخرج JSON)
go run ./cmd/codegraph-indexer --mode=incremental --repo=code-graph --root=.. --out=../code-graph.index.json

# حساب تراكب نطاق تأثير PR في الذاكرة (صفر كتابات على D1)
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

## 5. أوامر التثبيت والمزامنة والبناء والاختبار الدقيقة

```bash
# مفهرس AST بلغة Go 1.23 — فحص ساكن، اختبارات مع كاشف السباق وبناء الثنائي
cd indexer && go vet ./... && go test -v -race ./... && go build -o ../codegraph-indexer ./cmd/codegraph-indexer

# بوابة Cloudflare Worker — تثبيت حتمي، فحص الأنواع واختبارات Vitest
cd ../gateway && npm ci && npm run typecheck && npm test

# تطبيق ترحيلات D1 محليًا وتشغيل خادم تطوير Wrangler
npx wrangler d1 migrations apply metarang-code-graph-db --local && npm run dev
```

**حزمة الاختبارات (`6` ملفات · `7` اختبارات · `245` سطرًا):** `scanner_test.go` و`pipeline_test.go` و`pr_blast_radius_test.go` و`taskhub_graph_test.go` (اختبارات Go)، بالإضافة إلى `gateway/tests/contextGovernor.test.ts` و`gateway/tests/topologyFederation.test.ts` (`vitest 3.1.1`).

---

## 6. مصفوفة إعدادات البيئة ووقت التشغيل

| المفتاح / الراية | الموقع والقيمة الافتراضية | الغرض وحالة التدقيق |
| :--- | :--- | :--- |
| `name` / `workers_dev` | `wrangler.toml:1,8` · `metarang-code-graph` / `false` | اسم العامل الخاص؛ يعطّل الوصول العام لـ `*.workers.dev` |
| `CODE_GRAPH_DB` | `wrangler.toml:11-15` · `metarang-code-graph-db` | قاعدة بيانات D1 + FTS5 (السطر `:14` يحتوي `REPLACE_WITH_D1_DATABASE_ID`) |
| `CODE_GRAPH_KV` | `wrangler.toml:18-20` · ربط KV | ذاكرة التأثير وتحديد المعدل (السطر `:20` يحتوي `REPLACE_WITH_KV_NAMESPACE_ID`) |
| `AI` / `BALE_ROUTER` | `wrangler.toml:23-30` · Workers AI / `BaleRouterRPC` | خيار 10 آلاف خلية عصبية/يوم؛ تنبيهات `metarang-github-bale-router` |
| `ORGANIZATION` / `SCHEMA_VERSION` | `[vars]` · `"WORLD-OF-METARANG"` / `"2.0.0"` | مساحة اسم المنظمة وإصدار مخطط `ArchitectureGraphV2` |
| `DEFAULT_MAX_HOPS` / `HARD_MAX_HOPS` / `MAX_NODES_PER_QUERY` | `[vars]` · `"2"` / `"4"` / `"40"` | حدود الاجتياز والعقد القصوى في حاكم السياق |
| `PUBLIC_RATE_LIMIT_PER_MIN` / `INTERNAL_RATE_LIMIT_PER_MIN` / `CACHE_TTL_SECONDS` | `[vars]` · `"30"` / `"300"` / `"300"` | حصص المعدل متعددة الفئات ومدة صلاحية ذاكرة `cg:blast:*` |
| `--mode`, `--repo`, `--root`, `--changed-files`, `--dna`, `--topology-dir`, `--out` | `main.go:42-48` · الافتراضي `export`, `code-graph`, `.` | وضع التشغيل وجذر المسح وفروق PR ومسارات DNA والطوبولوجيا |
| `GOVERNANCE_APP_ID` / `GOVERNANCE_APP_PRIVATE_KEY` | متغيرات/أسرار CI · افتراضي `6097802` | إصدار رمز GitHub App قصير العمر في `incremental-index.yml` |
| `CLOUDFLARE_API_TOKEN` / `CLOUDFLARE_ACCOUNT_ID` / `GEMINI_API_KEY` | أسرار GitHub | نشر D1/Worker عن بُعد (`deploy-worker.yml`) وبوابات الذكاء الاصطناعي في `ci-actions@v2` |

---

## 7. بوابات الجودة والأمان الأربع `ci-actions@v2` ونتائج التدقيق النشطة

يستدعي `.github/workflows/metarang-core.yml` **بوابات الجودة والأمان الأربع `ci-actions@v2`** (`governance` و`auto-ci` و`security-gate` و`ai-spec-gate`) إلى جانب `pr-blast-radius-gate.yml`. تفرض الثوابت تثبيت SHA من 40 محرفًا لكل إجراءات الطرف الثالث، ونهايات الأسطر `LF`، وتجزئات `SHA-256`، والاصطفاف التسلسلي للذكاء الاصطناعي (`ai-spec-gate.needs: [governance, security-gate]`)، ومنعًا تامًا لتوجيهات تجاوز الماسحات الأمنية داخل الشيفرة.

| معرّف النتيجة | الخطورة | الموقع الدقيق | الدليل الجنائي الموثّق (`819c3c1ae5a56a0af420f0f1dc61c61dd6a4d7c5`) |
| :--- | :---: | :--- | :--- |
| `SEC-CG-01` | **CRITICAL** | `gateway/src/middleware/rateLimiter.ts:9-24` | القراءة-التعديل-الكتابة غير الذرية في KV تسمح بالتجاوز المتزامن، وتفشل بشكل مفتوح مع `NaN` (`NaN >= limit` تكون `false`)، وتستنزف حد الخطة المجانية البالغ `1,000` عملية كتابة KV يوميًا في أقل من 4 دقائق عند 300 طلب/دقيقة دون `try/catch`. |
| `SEC-CG-02` | **CRITICAL** | `.github/workflows/metarang-core.yml:37,55` و`deploy-worker.yml:27` | خطأ صياغة `${ secrets.GEMINI_API_KEY }` في `:55` (أقواس مزدوجة ناقصة) يمرّر نصًا حرفيًا؛ السطر `:37` يغفل `security-gate` من `ai-spec-gate.needs`؛ السطر `:27` في `deploy-worker.yml` يستخدم `secrets.*` غير الصالح في `if:` ويغفل `permissions:`. |
| `SEC-CG-03` | **HIGH** | `gateway/src/graph/d1Queries.ts:24,27-34,82-89,141,183-192` | حقن صيغة FTS5 `MATCH` وخلل دلالي (`:141` يبقي `-` و`.` و`AND/OR/NOT/NEAR` فيُنفَّذ `code-graph` كـ `code NOT graph` وتسبّب النقاط `SQLITE_ERROR`)؛ عدم تهريب محارف `LIKE` (`:24`)؛ ثلاث استعلامات CTE بـ `UNION ALL` بلا حارس دورات (تضخم أسي $O(d^4)$). |
| `SEC-CG-04` | **HIGH** | `gateway/src/index.ts:19-101,115-118` و`contextGovernor.ts:12-41` | مسار `POST /internal/alert-test` غير مصادق يتيح إغراق Bale عبر أي `Fetcher`؛ `invalidateRepoCache` و`exportArchitectureGraph` بلا تقييد؛ `Number.isNaN` يفشل مع سلاسل القفزات فينتج `hops: NaN`؛ نصوص التوثيق غير المعقمة تتيح حقن أوامر غير مباشر للنماذج. |
| `SEC-CG-05` | **HIGH** | `indexer/internal/scanner/scanner.go:39-58,107-121,189-209` | يتبع الماسح الروابط الرمزية (symlinks) خارج جذر المستودع، ويقرأ الملف كاملًا قبل فحص حد 2 ميجابايت (ويتجاوزه تمامًا لملفات `.go`)، ويستخدم عدّ أسطر تربيعي $O(M \cdot L)$ عبر `strings.Count`، ويقتطع UTF-8 بالبايت (`doc[:200]`) مفسدًا النصوص العربية/الفارسية/الآسيوية. |
| `SEC-CG-06` | **HIGH** | `indexer/` (12 ملفًا) و`incremental-index.yml:38-41,52` | 12 تعليقًا مضمّنًا لقمع قاعدة `G304` في أداة التحليل `gosec` عبر `main.go` و`scanner.go` و`taskhub_graph.go` والاختبارات تخالف سياسة عدم الاستثناء في `ci-actions`؛ تضمين `TARGET_REPO` دون تحقق في `gh api` والإشارة إلى ملف غير موجود `indexer/go.sum`. |
| `PERF-CG-01` | **HIGH** | `gateway/migrations/0001_initial_graph.sql:64-87` | وسم `symbol_id` كـ `UNINDEXED` في `symbols_fts` يجعل مشغّلات الحذف والتحديث (`trg_symbols_ad`/`au`) تنفّذ مسحًا كاملًا للجدول عند كل تعديل؛ غياب فهارس `symbols(qualified_name)` و`symbols(file_id)` و`files(path)`. |
| `PERF-CG-02` | **MEDIUM** | `pr_blast_radius.go:74-96` و`main.go:111-113` | يمسح `pr-overlay` المستودع المحلي فقط (`0` حواف عبر المستودعات)، ويمسح `baseEdges` خطيًا لكل قفزة بلا حد أعلى لـ `maxHops`؛ ومسارات المزامنة في CI لا تحفظ المخرجات في D1. |
| `DEBT-CG-01` | **MEDIUM** | `gateway/package.json:13-14` و`gateway/tests/` | تبعيتان غير مستخدمتين (`@modelcontextprotocol/sdk` و`zod`)؛ تغطية اختبار `0%` على `index.ts` و`rateLimiter.ts` و`telemetry.ts` و`sliceSymbolRow` و4 من أصل 6 دوال في `d1Queries.ts` و`main.go`؛ حد 39 مستودعًا يسقط `REPO-040`. |

---

## 8. سير عمل القضايا أولًا في `task-hub`، خارطة الطريق (`MR-CG-01`..`05`)، سجل XP والخزائن الحوكمية الخمس

الالتزام المباشر على `main` محظور. يتبع كل تعديل سير عمل القضايا أولًا في **`WORLD-OF-METARANG/task-hub`**: (1) إنشاء القضية الفرعية وتعيينها وربطها بالملحمة الأب في `task-hub` **قبل** الدفع؛ (2) الالتزام بتوقيع `git commit -s` (DCO) وإدراج `Task-UID` ومعرّف `Citizen-ID` عبر **بوابة الدخول الموحد نفق الزمن (SSO)** و`Closes WORLD-OF-METARANG/code-graph#<issue>`؛ (3) توثيق التسليم ثنائي اللغة في `docs/tasks/<TASK-UID>/README.md`. تسجّل طلبات الدمج المقبولة تلقائيًا في **سجل نقاط الخبرة XP والسيرة الدولية**.

### خارطة طريق المعالجة والتطوير (`WORLD-OF-METARANG/task-hub`)

| معرّف المهمة | الأولوية | المبادرة | معايير القبول |
| :--- | :---: | :--- | :--- |
| `MR-CG-01` | **P0** | مواءمة عقد `CodeGraphRPC` وإغلاق `/internal/alert-test` | توحيد اسم العامل (`metarang-code-graph`) وتواقيع RPC والتحقق من `{ subject, tier }` بـ `zod`؛ تقييد أو إزالة `/internal/alert-test` و`invalidateRepoCache`؛ اعتماد `Number.isFinite`. |
| `MR-CG-02` | **P0** | استبدال محدد KV وتحصين FTS5 وCTEs | الانتقال إلى `[[ratelimits]]` أو Durable Object؛ اقتباس رموز FTS5؛ تهريب `LIKE`؛ إضافة حراس دورات لجميع CTEs الثلاث؛ تقييد وتعقيم `SlicedSymbol`. |
| `MR-CG-03` | **P1** | إصلاح مسارات CI الخمسة وإزالة 12 تعليق `G304` | تصحيح `${{ secrets.GEMINI_API_KEY }}` وإضافة `security-gate` إلى `ai-spec-gate.needs` وإصلاح `deploy-worker.yml:27` والتحقق من `TARGET_REPO` واقتباس `$GH_BASE_REF` والتحقق من احتواء المسار الجذري. |
| `MR-CG-04` | **P1** | تحصين ماسح Go واعتماد FTS5 بمحتوى خارجي ومزامنة D1 | رفض الروابط الرمزية وفحص الحجم المسبق عبر `os.Stat` وفهرسة الأسطر $O(N)$ والاقتطاع الآمن لـ UTF-8 بالمحارف والترحيل `0003` ورفع سقف 39 إلى 40+ وكتابة دفعات SQL لـ D1. |
| `MR-CG-05` | **P2** | اختبارات SQLite/Miniflare حقيقية للبوابة والمفهرس | تغطية جميع دوال `CodeGraphRPC` واستعلامات FTS5 الحدية والدورات في CTE و`sliceSymbolRow` وأعطال محدد المعدل والحالات السلبية لـ CLI والماسح. |

### الخزائن الحوكمية الخمس المتزامنة (`AUDIT-v2026.12.19-R3`)

| الخزينة | المستودع الحوكمي | مسار المخرج المعتمد |
| :---: | :--- | :--- |
| **1** | [`WORLD-OF-METARANG/audit-engine`](https://github.com/WORLD-OF-METARANG/audit-engine) | `catalog/ai-mcp-graph/code-graph/FORENSIC_DOSSIER.md` و`technical-analysis.json` |
| **2** | [`WORLD-OF-METARANG/code-graph`](https://github.com/WORLD-OF-METARANG/code-graph) | `snapshots/repos/code-graph.symbols.json` (على فرع شبكة الذكاء) |
| **3** | [`WORLD-OF-METARANG/repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) | `topology/agents-guides/code-graph.GEMINI.md` (منعكس في `./GEMINI.md`) |
| **4** | [`WORLD-OF-METARANG/executive-specs`](https://github.com/WORLD-OF-METARANG/executive-specs) | `architecture/dossiers/ai-mcp-graph/code-graph-charter.md` |
| **5** | [`WORLD-OF-METARANG/metarang-media`](https://github.com/WORLD-OF-METARANG/metarang-media) | `geo-dossiers/code-graph.md` و`llms.txt` |

---

<!-- METARANG-GOV-GRAPH:START -->
## مخطط الحوكمة الحي وطوبولوجيا المستودعات وجدول البيانات المركزي

![GOV-STAGE-11](https://img.shields.io/badge/Governance-PR_%E2%86%92_main_(ci--actions%40v2)-10b981)

- **الدور المعماري والطبقة:** `code-graph` · `edge` / `ai-codebase-intelligence` (`ci_profile: go-cloudflare-d1`) — Go AST symbol indexer & Cloudflare D1 FTS5 polyrepo code intelligence gateway | نمایه‌ساز AST با Go و درگاه هوش کدنویسی D1/FTS5 در کل مخازن متارنگ
- **مسار التسليم GOV-STAGE-11:** مسار قياسي محكوم بالبوابات `PR -> main` (`dokploy_stage_enabled: false`)
- **مستودعات مستوى التحكم الحوكمي:** [`.github`](https://github.com/WORLD-OF-METARANG/.github) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`executive-specs`](https://github.com/WORLD-OF-METARANG/executive-specs) · [`repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) · [`code-graph`](https://github.com/WORLD-OF-METARANG/code-graph) · [`audit-engine`](https://github.com/WORLD-OF-METARANG/audit-engine) · [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`github-bale-router`](https://github.com/WORLD-OF-METARANG/github-bale-router) · [`core-algorithms`](https://github.com/WORLD-OF-METARANG/core-algorithms) · [الدستور الحي `v2.3.0`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/constitution/governance-constitution.json)
- **المزودون الأعلى (Upstream):** [`github-bale-router`](https://github.com/WORLD-OF-METARANG/github-bale-router) · [`repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub)
- **المستهلكون الأدنى (أقران `LOCKSTEP`):** [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`multiverse-foundation`](https://github.com/WORLD-OF-METARANG/multiverse-foundation) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub)
- **الخوارزميات الأساسية المسجلة (`GOV-ALGO-10`):** [`ALG-AI-01`](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/indexer/internal/linker/pipeline.go#L14-L93) (RunCrossRepoPipeline) · [`ALG-AI-02`](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/gateway/src/graph/d1Queries.ts#L4-L62) (getBlastRadius) · [السجل المركزي](https://github.com/WORLD-OF-METARANG/core-algorithms/blob/main/catalog/algorithms-registry.json)
- **جدول Google المركزي ذو 10 علامات تبويب (روابط مباشرة للتعليق):** [1. `Discussions_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1003#gid=1003) · [2. `Repo_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=0#gid=0) · [3. `Issues_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1002#gid=1002) · [4. `Dashboard_Summary`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1001#gid=1001) · [5. `Repo_Readmes_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=656180027#gid=656180027) · [6. `Org_Audit_Snapshots`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1005#gid=1005) · [7. `Contributors_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=483767247#gid=483767247) · [8. `Forensic_Bugs_Tracker`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=491700838#gid=491700838) · [9. `Historical_Tasks_Catalog`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=25717900#gid=25717900) · [10. `Core_Algorithms_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1804485187#gid=1804485187)
<!-- METARANG-GOV-GRAPH:END -->

</div>
