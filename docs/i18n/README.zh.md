<!-- METARANG-7LANG-HEADER-START -->
<!-- METARANG-DOC-REV: 2026-12-20T20:34:06Z | 695573dbb0a5 -->
<div dir="ltr" lang="zh-CN" itemscope itemtype="https://schema.org/SoftwareSourceCode">
  <meta itemprop="name" content="WORLD-OF-METARANG / code-graph" />
  <meta itemprop="codeRepository" content="https://github.com/WORLD-OF-METARANG/code-graph" />
  <meta itemprop="programmingLanguage" content="Go, TypeScript, SQLite D1, FTS5" />
  <meta itemprop="license" content="https://www.gnu.org/licenses/agpl-3.0" />
  <meta itemprop="version" content="AUDIT-v2026.12.19-R3" />
  <meta itemprop="inLanguage" content="zh-CN" />

![Audit Version](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-audit-version.svg) ![Org Repo Readiness](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-stability.svg) ![8 Operational Flows](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-operational-flows.svg)

**官方语言 (7/7):** [English](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/README.md) · [فارسی](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.fa.md) · [العربية](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.ar.md) · [Русский](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.ru.md) · [简体中文](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.zh.md) · [Türkçe](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.tr.md) · [日本語](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.ja.md)

> **架构角色 (`ai-mcp-graph` · `REPO-009`)：** 面向 活跃仓库（41 个） **Metarang 国际开源元宇宙** (`WORLD-OF-METARANG`) 的多仓库 AST 符号索引器、跨仓库影响半径（Blast Radius）引擎、`task-hub` 3D 架构图导出器（`ArchitectureGraphV2`）以及基于 Cloudflare D1/FTS5 的私有边缘 RPC 网关（`CodeGraphRPC`）。
<!-- METARANG-7LANG-HEADER-END -->

# WORLD-OF-METARANG / `code-graph` (`REPO-009`)

面向 活跃仓库（41 个） **Metarang 国际开源元宇宙**（`GNU AGPL-3.0-only`）的官方无服务器**多仓库代码库知识图谱、临时 PR 影响半径引擎与边缘 RPC 服务**（`metarang-code-graph`），基于 Cloudflare Workers Free Tier 与 GitHub Actions 构建，服务于自主 AI 工程代理、合并前重构安全护栏及 **`100M+`** 并发用户生态规模。

---

## 1. 架构角色与四维治理分类（4D Taxonomy）

`WORLD-OF-METARANG/code-graph`（`REPO-009`）将零外部依赖的 **Go 1.23** 并发 AST/契约扫描器（`indexer/`）与 **TypeScript Cloudflare Worker**（`gateway/`，服务名 `metarang-code-graph`）相结合，提供 **D1 SQLite** 递归 CTE 查询、**FTS5 BM25** 全文符号检索、**KV** 缓存与限流、可选 **Workers AI** 以及私有 **Service Bindings**（`CodeGraphRPC` 与 `BaleRouterRPC`）。以下全部指标均直接依据基准提交 `819c3c1ae5a56a0af420f0f1dc61c61dd6a4d7c5`（`AUDIT-v2026.12.19-R3`）核验。

| 治理维度 | 核验真值 | 证据来源 |
| :--- | :--- | :--- |
| **仓库 ID 与标识** | `REPO-009` · `WORLD-OF-METARANG/code-graph` | `audit-engine/catalog/index-40-repos.json` |
| **科学分支** | `ai-mcp-graph`（`stage3-ai-mcp`，DNA 分组：`Edge Nervous System`） | `technical-analysis.json` (`2.3.0`) |
| **执行平面** | `Edge-Worker`（`cloudflare-edge-worker`）+ GitHub Actions Go CLI | `gateway/wrangler.toml`, `metarang.dna.json` |
| **关键等级与就绪度** | `Tier-1-Mission-Critical` · **`81%`**（`AUDIT-v2026.12.19-R3`） | `FORENSIC_DOSSIER.md` |
| **基准提交 SHA** | `819c3c1ae5a56a0af420f0f1dc61c61dd6a4d7c5`（`origin/main`） | `git rev-parse origin/main` |
| **代码库规模** | `45` 个文件（`0` 个 `.pyc`）· `1,702` 行源码/工作流 LOC（总计 `1,947` LOC） | 确定性 Git + AST 扫描 |
| **符号与自动化测试** | **`51`** 个 AST/工作流符号 · **`6`** 个测试文件中的 **`7`** 个用例（`245` LOC） | `code-graph.symbols.json` |
| **主要技术栈** | Go 1.23 标准库、TypeScript 5.8、D1/FTS5（`.md(16), .go(10), .ts(8), .json(5), .yml(5)`） | `go.mod`, `gateway/package.json` |
| **许可证与负责人** | `AGPL-3.0-only` · `@hosseinqadiri`（`HM-2000001`） | `LICENSE`, `.github/CODEOWNERS` |
| **原子锁对等仓库** | `ai-mcp-server`, `task-hub`, `repo-topology`, `ci-actions`, `github-bale-router`, `audit-engine` | 跨仓库 RPC 与工作流审计 |
| **外部消费域名** | `api.github.com`（App `6097802`）、`tapi.bale.ai`（`BaleRouterRPC`） | `incremental-index.yml`, `telemetry.ts` |

---

## 2. 跨仓库架构与执行拓扑

`code-graph` 通过两个无状态平面将繁重的多仓库解析与低延迟边缘查询完全解耦：

1. **Go 1.23 临时索引与叠加平面（`indexer/`）：** 零外部 Go 依赖。并发扫描 `.go`（`go/parser` + `go/ast`）、`.ts`/`.tsx`、`.proto` 与 `.sol` 文件，生成确定性 SHA-256 符号 ID（`sym_<16-hex>`），按 4 个优先级层级链接跨仓库契约（gRPC/Proto、Solidity/ABI、REST/OpenAPI、SDK 导出），在内存中计算 PR 影响半径叠加（`ComputeEphemeralOverlayWithPeers`），并直接从 `repo-topology` 导出 `ArchitectureGraphV2`（`2.0.0`）。
2. **私有边缘 RPC 服务平面（`gateway/`）：** Worker `metarang-code-graph` 配置 `workers_dev = false`（公网直接 HTTP 访问返回 `403`），通过 Cloudflare Service Bindings 向 `ai-mcp-server` 暴露 `CodeGraphRPC`（`WorkerEntrypoint`）。在 `CODE_GRAPH_DB` 上执行受限 D1 递归 CTE（默认 `2` 跳、硬上限 `4` 跳、最多 `40` 节点）及 FTS5 BM25 检索，并由 `contextGovernor.ts`、`CODE_GRAPH_KV` 与 `BaleRouterRPC` 统一治理。

### 系统架构流程图

```mermaid
flowchart LR
  subgraph SRC["多仓库数据源"]
    REPOS["41 个活跃开源仓库\n(Go · TS · Proto · Sol)"]
    TOPO["repo-topology\n(repos.json · edges.json)"]
    DNA["metarang.dna.json\n(atomic_lock_peers)"]
  end

  subgraph IDX["Go 1.23 索引器 (GitHub Actions)"]
    SCAN["scanner.go\nScanRepositoryConcurrent"]
    LINK["pipeline.go\nRunCrossRepoPipeline"]
    OVER["pr_blast_radius.go\nComputeEphemeralOverlay"]
    EXP["taskhub_graph.go\nBuildGraphFromTopologyDir"]
  end

  subgraph EDGE["Cloudflare Worker (metarang-code-graph)"]
    D1[("D1 SQLite + FTS5\nrepos · files · symbols · edges\nsymbols_fts · repo_topology_edges")]
    KV[("KV 命名空间\n影响缓存与限流")]
    RPC["CodeGraphRPC\n(WorkerEntrypoint)"]
    GOV["contextGovernor.ts\n边界治理与 SlicedSymbol"]
  end

  subgraph CONS["生态消费方"]
    MCP["ai-mcp-server\n(/mcp 与 /mcp/dev)"]
    HUB["task-hub\n(3D ArchitectureGraphV2)"]
    BALE["github-bale-router\n(BaleRouterRPC)"]
    CI["ci-actions@v2\n(PR 门禁)"]
  end

  REPOS --> SCAN --> LINK --> OVER --> CI
  DNA --> OVER
  TOPO --> EXP --> HUB
  LINK -. "规划中的 D1 批量 SQL (MR-CG-04)" .-> D1
  D1 <--> RPC
  KV <--> RPC
  RPC <--> GOV
  MCP <-->|"Service Binding"| RPC
  RPC -->|"notifyRepo"| BALE
  RPC -->|"exportTaskHubArchitectureGraph"| HUB
```

### 运行时 RPC 查询与临时 PR 告警时序图

```mermaid
sequenceDiagram
  autonumber
  participant Agent as ai-mcp-server / AI 代理
  participant RPC as CodeGraphRPC (index.ts)
  participant KV as checkRateLimit / 缓存 (KV)
  participant D1 as d1Queries.ts (D1 SQLite)
  participant Gov as contextGovernor.ts
  participant Bale as BaleRouterRPC

  Agent->>RPC: getBlastRadius(repo, symbolOrFile, maxHops, caller)
  RPC->>KV: checkRateLimit(env, caller.subject, caller.tier)
  alt 超出速率限制
    KV-->>RPC: { allowed: false, limit }
    RPC-->>Agent: { ok: false, error: "RATE_LIMIT_EXCEEDED" }
  else 允许访问
    RPC->>KV: get("cg:blast:...")
    alt 缓存命中
      KV-->>RPC: 缓存的 JSON 载荷
      RPC-->>Agent: { ok: true, cached: true, data }
    else 缓存未命中
      RPC->>D1: getBlastRadius(CODE_GRAPH_DB, repo, symbolOrFile, maxHops)
      D1->>Gov: enforceContextLimits(requestedHops, 2, 4, 40)
      D1->>D1: 在 symbols + files + edges 上执行递归 CTE
      D1->>Gov: sliceSymbolRow(row)（240 字符上限）
      D1-->>RPC: { seed, hops, truncated, impacted_repos, nodes }
      RPC->>KV: put(cacheKey, JSON, ttl=300s)
      RPC-->>Agent: { ok: true, cached: false, data }
    end
  end
  Agent->>RPC: POST /internal/alert-test（或严重异常钩子）
  RPC->>Bale: notifyBaleCritical -> notifyRepo("code-graph", msg)
  Bale-->>RPC: { ok: true, repo, chat_id }
```

---

## 3. 代码库解剖与完整导出符号表（全部 51 个符号）

目录结构：`indexer/`（Go 1.23 AST 扫描器、4 层链接器、PR 叠加器、拓扑导出器）、`gateway/`（Cloudflare Worker RPC 网关、D1 迁移、Vitest 测试）、`.github/workflows/`（5 条 CI/CD 工作流）及 `docs/`（议题包与任务交接文档）。`code-graph/snapshots/repos/code-graph.symbols.json`（提交 `819c3c1ae5a56a0af420f0f1dc61c61dd6a4d7c5`）索引的全部 **51** 个符号如下：

| # | 位置 | 符号名称 | 类型 | 职责说明 |
| :-: | :--- | :--- | :--- | :--- |
| 1 | `.github/workflows/deploy-worker.yml:1` | `Deploy Cloudflare Worker & D1 Migrations` | `workflow` | 测试、应用 D1 迁移并部署 `gateway/` |
| 2 | `.github/workflows/incremental-index.yml:1` | `Incremental Code-Graph Indexer` | `workflow` | 公开仓库校验（App `6097802`）与增量 Go 索引 |
| 3 | `.github/workflows/metarang-core.yml:1` | `MetaRang Unified Governance & CI` | `workflow` | 调用 `ci-actions@v2` 可复用治理门禁 |
| 4 | `.github/workflows/nightly-self-heal.yml:1` | `Nightly Self-Healing Graph Sync` | `workflow` | 每日 `02:00 UTC` 验证架构图导出 |
| 5 | `.github/workflows/pr-blast-radius-gate.yml:1` | `Code-Graph CI & Ephemeral PR Blast-Radius Gate` | `workflow` | Go 竞态测试、`pr-overlay` 与网关 CI |
| 6 | `gateway/src/graph/contextGovernor.ts:1` | `ContextLimits` | `interface` | `{ hops, maxNodes }` 遍历上限契约 |
| 7 | `gateway/src/graph/contextGovernor.ts:6` | `enforceContextLimits` | `function` | 将跳数限制在 `1..4`（默认 `2`） |
| 8 | `gateway/src/graph/contextGovernor.ts:20` | `SlicedSymbol` | `interface` | 面向 LLM 上下文窗口的精简符号 DTO |
| 9 | `gateway/src/graph/contextGovernor.ts:30` | `sliceSymbolRow` | `function` | 映射 D1 行并将文档注释截断至 240 字符 |
| 10 | `gateway/src/graph/d1Queries.ts:4` | `getBlastRadius` | `function` | 反向递归 CTE 计算受影响仓库集合 |
| 11 | `gateway/src/graph/d1Queries.ts:64` | `traceCallChain` | `function` | 正向递归 CTE 追踪出站调用链 |
| 12 | `gateway/src/graph/d1Queries.ts:116` | `findSymbolReferences` | `function` | 查询直接入站符号引用（`LIMIT 40`） |
| 13 | `gateway/src/graph/d1Queries.ts:136` | `searchSymbolsFTS5` | `function` | FTS5 BM25 全文检索（`LIMIT 25`） |
| 14 | `gateway/src/graph/d1Queries.ts:171` | `getRepoTopologyImpact` | `function` | 基于 `repo_topology_edges` 的递归 CTE |
| 15 | `gateway/src/graph/d1Queries.ts:217` | `exportArchitectureGraph` | `function` | 从 D1 生成 `ArchitectureGraphV2`（`2.0.0`） |
| 16 | `gateway/src/index.ts:18` | `CodeGraphRPC` | `class` | `WorkerEntrypoint<Env>`（暴露全部 8 个 RPC 方法） |
| 17 | `gateway/src/index.ts:84` | `CodeGraphRPC.exportArchitectureGraph` | `rpc_method` | 导出 JSON 格式 `ArchitectureGraphV2` |
| 18 | `gateway/src/index.ts:91` | `CodeGraphRPC.exportTaskHubArchitectureGraph` | `rpc_method` | `task-hub` 3D 视图导出别名 |
| 19 | `gateway/src/index.ts:96` | `CodeGraphRPC.invalidateRepoCache` | `rpc_method` | 按前缀 `cg:blast:<repo>:` 清理 KV 缓存 |
| 20 | `gateway/src/index.ts:105` | `CodeGraphRPC.fetch` | `rpc_method` | 处理 `/health`、`/internal/alert-test` 与默认 `403` |
| 21 | `gateway/src/middleware/rateLimiter.ts:3` | `checkRateLimit` | `function` | 基于 KV 的 1 分钟固定窗口限流器 |
| 22 | `gateway/src/middleware/telemetry.ts:3` | `logStructured` | `function` | 结构化 JSON 日志输出（`metarang-code-graph`） |
| 23 | `gateway/src/middleware/telemetry.ts:19` | `notifyBaleCritical` | `function` | 调用 `BALE_ROUTER.notifyRepo(...)` 发送告警 |
| 24 | `gateway/src/types/env.ts:1` | `BaleRouterRPC` | `interface` | Bale 告警 Service Binding 类型契约 |
| 25 | `gateway/src/types/env.ts:9` | `Env` | `interface` | Worker D1/KV/AI/Service 绑定与变量接口 |
| 26 | `gateway/src/types/env.ts:24` | `CallerTier` | `type` | 调用方层级类型（`"public" \| "internal"`） |
| 27 | `gateway/src/types/env.ts:26` | `ArchitectureGraphV2` | `interface` | `schema_version: "2.0.0"` 组织架构图契约 |
| 28 | `indexer/cmd/codegraph-indexer/main.go:17` | `dnaGuardDoc` | `struct` | 解析 DNA JSON 中的 `atomic_lock_peers` |
| 29 | `indexer/cmd/codegraph-indexer/main.go:23` | `defaultSeedGraph` | `function` | 6 节点 / 4 边兜底种子图 |
| 30 | `indexer/cmd/codegraph-indexer/main.go:41` | `main` | `function` | CLI 入口（`export`、`incremental`、`full`、`pr-overlay`） |
| 31 | `indexer/internal/exporter/taskhub_graph.go:14` | `topologyRepoEntry` | `struct` | `repos.json` 单仓库条目模型 |
| 32 | `indexer/internal/exporter/taskhub_graph.go:22` | `topologyReposWrapper` | `struct` | `{ repositories: [...] }` 兼容包装结构 |
| 33 | `indexer/internal/exporter/taskhub_graph.go:26` | `topologyEdgeEntry` | `struct` | `edges.json` 依赖边条目模型 |
| 34 | `indexer/internal/exporter/taskhub_graph.go:33` | `topologyEdgesDoc` | `struct` | 根文档 `{ edges: [...] }` |
| 35 | `indexer/internal/exporter/taskhub_graph.go:38` | `MapDomainLayerToGraphLayer` | `function` | 归一化层级为 `core/edge/external/repos` |
| 36 | `indexer/internal/exporter/taskhub_graph.go:59` | `MapRelationToCycle` | `function` | 映射关系到 `i18n/ci/ai-qa/task/runtime` 周期 |
| 37 | `indexer/internal/exporter/taskhub_graph.go:75` | `formatLabel` | `function` | 将仓库标识转为标题格式标签 |
| 38 | `indexer/internal/exporter/taskhub_graph.go:89` | `BuildGraphFromTopologyDir` | `function` | 加载、去重并排序拓扑图节点与边 |
| 39 | `indexer/internal/exporter/taskhub_graph.go:172` | `WriteArchitectureGraphV2` | `function` | 以 `0600` 权限写出 `ArchitectureGraphV2` JSON |
| 40 | `indexer/internal/linker/pipeline.go:14` | `RunCrossRepoPipeline` | `function` | 四层跨仓库符号链接管道 |
| 41 | `indexer/internal/model/graph.go:4` | `RepoNode` | `struct` | 对齐 `task-hub` v2.0.0 的节点结构 |
| 42 | `indexer/internal/model/graph.go:13` | `RepoEdge` | `struct` | 对齐 `task-hub` v2.0.0 的边结构 |
| 43 | `indexer/internal/model/graph.go:20` | `ArchitectureGraphV2` | `struct` | 顶层 Go 导出图文档结构 |
| 44 | `indexer/internal/model/graph.go:27` | `Symbol` | `struct` | 已索引的 AST/契约符号模型 |
| 45 | `indexer/internal/model/graph.go:41` | `Edge` | `struct` | 符号/仓库有向边（`Tier 1..4`） |
| 46 | `indexer/internal/overlay/pr_blast_radius.go:11` | `PRImpactReport` | `struct` | 临时 PR 影响半径报告 DTO |
| 47 | `indexer/internal/overlay/pr_blast_radius.go:24` | `ComputeEphemeralOverlay` | `function` | 调用 `ComputeEphemeralOverlayWithPeers`（`L29`）的封装 |
| 48 | `indexer/internal/scanner/scanner.go:28` | `makeSymbolID` | `function` | 生成确定性 SHA-256 `sym_<16-hex>` ID |
| 49 | `indexer/internal/scanner/scanner.go:34` | `ScanRepositoryConcurrent` | `function` | 并发多语言 AST/正则扫描器 |
| 50 | `indexer/internal/scanner/scanner.go:105` | `extractFileSymbols` | `function` | `.go` 分派至 AST，`.proto/.sol/.ts` 使用正则提取 |
| 51 | `indexer/internal/scanner/scanner.go:189` | `parseGoAST` | `function` | 基于 `go/ast` 提取 Go `func`/`type` 声明 |

---

## 4. `CodeGraphRPC` 与 D1 模式核验矩阵及调用示例

### 4.1 `CodeGraphRPC` 与 HTTP 接口矩阵

| 方法 / 路由 | 签名 / 行为 | 限流 / 缓存 | 取证核验说明 |
| :--- | :--- | :---: | :--- |
| `getBlastRadius` | `(repo, symbolOrFile, maxHops?, caller?)` | 是 / 300s KV | 反向 CTE（`1..4` 跳、`40` 节点）；与 `ai-mcp-server` 存在 `caller` 漂移 |
| `traceCallChain` | `(symbol, depth?, caller?)` | 是 / 否 | 正向 `UNION ALL` CTE，缺少环路保护（`SEC-CG-03`） |
| `findSymbolReferences` | `(symbol, caller?)` | 是 / 否 | 入站引用关联查询（`LIMIT 40`） |
| `searchSymbols` | `(query, repo?, caller?)` | 是 / 否 | FTS5 BM25（`LIMIT 25`）；`-`/`.`/运算符未加引号（`SEC-CG-03`） |
| `getRepoTopologyImpact` | `(repo, maxHops?, caller?)` | 是 / 否 | `d1Queries.ts:180` 硬编码 `maxNodes=39`，截断仓库 `audit-engine`（`REPO-040`） |
| `exportArchitectureGraph` | `(format: "json" = "json")` | **否 / 否** | 返回 `ArchitectureGraphV2`（`2.0.0`）；无限流（`SEC-CG-04`） |
| `exportTaskHubArchitectureGraph` | `()` | **否 / 否** | 委托调用 `exportArchitectureGraph("json")` |
| `invalidateRepoCache` | `(repoName: string)` | **否 / 写操作** | 删除 `cg:blast:<repoName>:*`；无鉴权（`SEC-CG-04`） |
| `ANY /health` · `POST /internal/alert-test` · `default` | 健康检查 JSON · Bale 测试 · `403` | 否 | `/internal/alert-test` 经由 `Fetcher` 可无鉴权触发（`SEC-CG-04`） |

> **已确认的跨仓库契约漂移：** `ai-mcp-server` 期望的服务名为 `metarang-code-graph-gateway`（与 `wrangler.toml:1` 的 `metarang-code-graph` 不一致），存在 3 处 RPC 签名错位及 `{ subject, tier }` 不匹配；`wrangler.toml:14,20` 保留未配置的占位 ID；`main.go` 尚未实现 D1 SQL 写入器（`incremental-index.yml` 与 `nightly-self-heal.yml` 仅为空操作桩）。

### 4.2 Cloudflare D1 SQLite 与 FTS5 迁移脚本

- **`0001_initial_graph.sql`：** 创建 `repos`（强约束 `is_public = 1`）、`files`、`symbols`、`edges`、虚拟表 `symbols_fts`（`porter unicode61`）、5 个 B-tree 索引及触发器 `trg_symbols_ai`、`trg_symbols_ad`、`trg_symbols_au`。
- **`0002_repo_topology_federation.sql`：** 为 `repos` 新增 `domain_layer`、`science_branch`、`ci_profile`、`migration_status` 4 列，并创建 `repo_topology_edges`（8 种周期与 3 个索引）。

### 4.3 Go CLI 与 TypeScript `CodeGraphRPC` 使用示例

```bash
# 从 repo-topology 导出 ArchitectureGraphV2 (v2.0.0)
cd indexer && go run ./cmd/codegraph-indexer --mode=export --topology-dir=../../repo-topology/topology --out=../architecture-graph.json

# 执行增量 AST 扫描（输出 JSON）
go run ./cmd/codegraph-indexer --mode=incremental --repo=code-graph --root=.. --out=../code-graph.index.json

# 计算内存临时 PR 影响半径叠加（零 D1 写入）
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

## 5. 精确的安装、同步、构建与测试命令

```bash
# Go 1.23 AST 索引器 — 静态检查、竞态检测测试与二进制构建
cd indexer && go vet ./... && go test -v -race ./... && go build -o ../codegraph-indexer ./cmd/codegraph-indexer

# Cloudflare Worker 网关 — 确定性依赖安装、类型检查与 Vitest 测试
cd ../gateway && npm ci && npm run typecheck && npm test

# 本地 D1 数据库迁移与 Wrangler 开发服务器
npx wrangler d1 migrations apply metarang-code-graph-db --local && npm run dev
```

**测试套件清单（`6` 个文件 · `7` 个用例 · `245` LOC）：** `scanner_test.go`、`pipeline_test.go`、`pr_blast_radius_test.go`、`taskhub_graph_test.go`（Go `testing`），以及 `gateway/tests/contextGovernor.test.ts` 与 `gateway/tests/topologyFederation.test.ts`（`vitest 3.1.1`）。

---

## 6. 环境与运行时配置矩阵

| 键 / 标志 | 位置与默认值 | 用途与审计状态 |
| :--- | :--- | :--- |
| `name` / `workers_dev` | `wrangler.toml:1,8` · `metarang-code-graph` / `false` | 私有 Worker 名称；禁用公网 `*.workers.dev` |
| `CODE_GRAPH_DB` | `wrangler.toml:11-15` · `metarang-code-graph-db` | D1 SQLite + FTS5 数据库（`:14` 为占位符 `REPLACE_WITH_D1_DATABASE_ID`） |
| `CODE_GRAPH_KV` | `wrangler.toml:18-20` · KV 绑定 | 影响缓存与限流存储（`:20` 为占位符 `REPLACE_WITH_KV_NAMESPACE_ID`） |
| `AI` / `BALE_ROUTER` | `wrangler.toml:23-30` · Workers AI / `BaleRouterRPC` | 可选免费 1 万 neurons/天；`metarang-github-bale-router` 告警 |
| `ORGANIZATION` / `SCHEMA_VERSION` | `[vars]` · `"WORLD-OF-METARANG"` / `"2.0.0"` | 组织命名空间与 `ArchitectureGraphV2` 模式版本 |
| `DEFAULT_MAX_HOPS` / `HARD_MAX_HOPS` / `MAX_NODES_PER_QUERY` | `[vars]` · `"2"` / `"4"` / `"40"` | 上下文治理器默认跳数、硬上限与节点上限 |
| `PUBLIC_RATE_LIMIT_PER_MIN` / `INTERNAL_RATE_LIMIT_PER_MIN` / `CACHE_TTL_SECONDS` | `[vars]` · `"30"` / `"300"` / `"300"` | 分级每分钟配额与 `cg:blast:*` 缓存过期秒数 |
| `--mode`, `--repo`, `--root`, `--changed-files`, `--dna`, `--topology-dir`, `--out` | `main.go:42-48` · 默认 `export`, `code-graph`, `.` | Go CLI 运行模式、扫描根目录、PR 差异、DNA 与拓扑路径 |
| `GOVERNANCE_APP_ID` / `GOVERNANCE_APP_PRIVATE_KEY` | CI 变量/密钥 · 默认 `6097802` | 在 `incremental-index.yml` 中签发短时效 GitHub App 令牌 |
| `CLOUDFLARE_API_TOKEN` / `CLOUDFLARE_ACCOUNT_ID` / `GEMINI_API_KEY` | GitHub Secrets | 远程 D1/Worker 部署（`deploy-worker.yml`）与 `ci-actions@v2` AI 门禁 |

---

## 7. `ci-actions@v2` 四重零妥协质量门禁与当前取证审计发现

`.github/workflows/metarang-core.yml` 调用 **`ci-actions@v2` 四重零妥协质量门禁**（`governance`、`auto-ci`、`security-gate`、`ai-spec-gate`）并与 `pr-blast-radius-gate.yml` 协同工作。刚性不变量强制要求第三方 GitHub Actions 锁定 40 位 Commit SHA、严格 `LF` 换行、`SHA-256` 摘要、AI 门禁串行排队（`ai-spec-gate.needs: [governance, security-gate]`），以及零内联 SAST/密钥扫描器绕过注解。

| 发现编号 | 严重性 | 精确位置 | 已验证取证证据（`819c3c1ae5a56a0af420f0f1dc61c61dd6a4d7c5`） |
| :--- | :---: | :--- | :--- |
| `SEC-CG-01` | **CRITICAL** | `gateway/src/middleware/rateLimiter.ts:9-24` | 非原子 KV 读-改-写允许并发绕过，在 `NaN` 限额下默认放行（`NaN >= limit` 为 `false`），且在 300 req/min 下无 `try/catch`，不到 4 分钟即可耗尽 Cloudflare 免费层每日 `1,000` 次 KV 写配额导致自致 DoS。 |
| `SEC-CG-02` | **CRITICAL** | `.github/workflows/metarang-core.yml:37,55` 与 `deploy-worker.yml:27` | `:55` 处的 `${ secrets.GEMINI_API_KEY }` 缺少双花括号导致传递字面文本；`:37` 遗漏 `ai-spec-gate.needs` 中的 `security-gate`；`deploy-worker.yml:27` 在步骤 `if:` 中非法引用 `secrets.*` 且缺失 `permissions:`。 |
| `SEC-CG-03` | **HIGH** | `gateway/src/graph/d1Queries.ts:24,27-34,82-89,141,183-192` | FTS5 `MATCH` 保留 `-`、`.`、`AND/OR/NOT/NEAR`（`code-graph` 被解析为 `code NOT graph`，点号触发 `SQLITE_ERROR`）；`LIKE` 通配符未转义（`:24`）；3 条 `UNION ALL` 递归 CTE 缺少环路保护（$O(d^4)$ 指数爆炸）。 |
| `SEC-CG-04` | **HIGH** | `gateway/src/index.ts:19-101,115-118` 与 `contextGovernor.ts:12-41` | 未鉴权 `POST /internal/alert-test` 可通过任意 `Fetcher` 刷屏 Bale；`invalidateRepoCache` 与 `exportArchitectureGraph` 无限流；`Number.isNaN` 对字符串跳数失效生成 `hops: NaN`；未清洗文档字符串存在间接提示注入风险。 |
| `SEC-CG-05` | **HIGH** | `indexer/internal/scanner/scanner.go:39-58,107-121,189-209` | 跟随符号链接读取仓库根目录外文件；先读取整个文件再检查 2 MiB 上限（`.go` 文件完全绕过上限）；`strings.Count` 导致 $O(M \cdot L)$ 二次方行号计算；按字节切片 `doc[:200]` 破坏波斯语/中文 UTF-8 字符。 |
| `SEC-CG-06` | **HIGH** | `indexer/`（12 个文件）与 `incremental-index.yml:38-41,52` | 12 处内联 Go 静态分析工具 `gosec` 的 `G304` 抑制注解违反 `ci-actions` 零妥协策略；`TARGET_REPO` 未经校验拼接至 `gh api` 路径；引用不存在的 `indexer/go.sum`。 |
| `PERF-CG-01` | **HIGH** | `gateway/migrations/0001_initial_graph.sql:64-87` | `symbols_fts` 将 `symbol_id` 标为 `UNINDEXED`，导致删除/更新触发器（`trg_symbols_ad`/`au`）在每次变更时全表扫描 FTS5；缺失 `symbols(qualified_name)`、`symbols(file_id)` 与 `files(path)` 索引。 |
| `PERF-CG-02` | **MEDIUM** | `pr_blast_radius.go:74-96` 与 `main.go:111-113` | `pr-overlay` 仅扫描本地单仓库（产生 `0` 条跨仓库边），每跳线性扫描 `baseEdges` 且无 `maxHops` 上限；CI 同步工作流未将结果持久化到 D1。 |
| `DEBT-CG-01` | **MEDIUM** | `gateway/package.json:13-14` 与 `gateway/tests/` | `@modelcontextprotocol/sdk` 与 `zod` 未被使用；`index.ts`、`rateLimiter.ts`、`telemetry.ts`、`sliceSymbolRow`、`d1Queries.ts` 中 4/6 函数及 `main.go` 测试覆盖率为 `0%`；39 仓库上限截断 `REPO-040`。 |

---

## 8. `task-hub` 议题优先流程、演进路线图（`MR-CG-01`..`05`）、XP 归因与五大治理金库

禁止直接向 `main` 提交。所有变更必须遵循 **`WORLD-OF-METARANG/task-hub`** 议题优先流程：（1）推送分支**之前**在仓库创建子议题、指派负责人并关联至 `task-hub` 父史诗；（2）使用 `git commit -s`（DCO）提交并在 PR 中声明 `Task-UID`、经 **时间隧道统一身份认证 (Time-Tunnel SSO)** 验证的 `Citizen-ID` 以及 `Closes WORLD-OF-METARANG/code-graph#<issue>`；（3）维护双语 `docs/tasks/<TASK-UID>/README.md`。合并后的 PR 将自动计入 **XP 贡献积分账本与国际工程履历**。

### 优先级工程演进路线图（`WORLD-OF-METARANG/task-hub`）

| 任务 UID | 优先级 | 演进事项 | 验收标准 |
| :--- | :---: | :--- | :--- |
| `MR-CG-01` | **P0** | 对齐 `CodeGraphRPC` 契约并锁定 `/internal/alert-test` | 统一 Worker 名称（`metarang-code-graph`）、RPC 签名与 `{ subject, tier }` 的 `zod` 校验；鉴权或移除 `/internal/alert-test` 与 `invalidateRepoCache`；改用 `Number.isFinite`。 |
| `MR-CG-02` | **P0** | 替换 KV 限流器并加固 FTS5 与 CTE | 迁移至 `[[ratelimits]]` / Durable Object；引用 FTS5 词元；转义 `LIKE`；为全部 3 条 CTE 添加环路守卫；限制并清洗 `SlicedSymbol`。 |
| `MR-CG-03` | **P1** | 修复全部 5 条 CI 工作流并移除 12 处 `G304` 注解 | 修复 `${{ secrets.GEMINI_API_KEY }}`、`ai-spec-gate.needs`、`deploy-worker.yml:27`、`TARGET_REPO` 校验、`$GH_BASE_REF` 引号及根目录边界验证。 |
| `MR-CG-04` | **P1** | 加固 Go 扫描器、外部内容 FTS5 与真实 D1 同步 | 拒绝符号链接、读取前通过 `os.Stat` 限额、$O(N)$ 行索引、基于 rune 的 UTF-8 安全截断、迁移 `0003`、提升 39 上限至 40+ 并写入 D1 批量 SQL。 |
| `MR-CG-05` | **P2** | 真实 SQLite/Miniflare 网关与索引器测试套件 | 覆盖全部 `CodeGraphRPC` 方法、FTS5 边界查询、环形 CTE、`sliceSymbolRow`、限流异常及 CLI/扫描器负向用例。 |

### 同步的五大治理金库（`AUDIT-v2026.12.19-R3`）

| 金库 | 治理仓库 | 权威产物路径 |
| :---: | :--- | :--- |
| **1** | [`WORLD-OF-METARANG/audit-engine`](https://github.com/WORLD-OF-METARANG/audit-engine) | `catalog/ai-mcp-graph/code-graph/FORENSIC_DOSSIER.md` 与 `technical-analysis.json` |
| **2** | [`WORLD-OF-METARANG/code-graph`](https://github.com/WORLD-OF-METARANG/code-graph) | `snapshots/repos/code-graph.symbols.json`（智能网格分支） |
| **3** | [`WORLD-OF-METARANG/repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) | `topology/agents-guides/code-graph.GEMINI.md`（同步镜像至 `./GEMINI.md`） |
| **4** | [`WORLD-OF-METARANG/executive-specs`](https://github.com/WORLD-OF-METARANG/executive-specs) | `architecture/dossiers/ai-mcp-graph/code-graph-charter.md` |
| **5** | [`WORLD-OF-METARANG/metarang-media`](https://github.com/WORLD-OF-METARANG/metarang-media) | `geo-dossiers/code-graph.md` 与 `llms.txt` |

</div>

---

<!-- METARANG-GOV-GRAPH:START -->
## 实时治理、跨仓库拓扑与主表（Master Sheet）图谱

![GOV-STAGE-11](https://img.shields.io/badge/Governance-PR_%E2%86%92_main_(ci--actions%40v2)-10b981)

- **规范角色与架构层:** `code-graph` · `edge` / `ai-codebase-intelligence` (`ci_profile: go-cloudflare-d1`) — Go AST symbol indexer & Cloudflare D1 FTS5 polyrepo code intelligence gateway | نمایه‌ساز AST با Go و درگاه هوش کدنویسی D1/FTS5 در کل مخازن متارنگ
- **GOV-STAGE-11 交付路径:** 标准受控 `PR -> main` 流程 (`dokploy_stage_enabled: false`)
- **治理控制平面仓库:** [`.github`](https://github.com/WORLD-OF-METARANG/.github) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`executive-specs`](https://github.com/WORLD-OF-METARANG/executive-specs) · [`repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) · [`code-graph`](https://github.com/WORLD-OF-METARANG/code-graph) · [`audit-engine`](https://github.com/WORLD-OF-METARANG/audit-engine) · [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`github-bale-router`](https://github.com/WORLD-OF-METARANG/github-bale-router) · [`core-algorithms`](https://github.com/WORLD-OF-METARANG/core-algorithms) · [动态治理宪章 `v2.3.0`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/constitution/governance-constitution.json)
- **上游提供方:** [`github-bale-router`](https://github.com/WORLD-OF-METARANG/github-bale-router) · [`repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub)
- **下游消费方（`LOCKSTEP` 协同节点）:** [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`multiverse-foundation`](https://github.com/WORLD-OF-METARANG/multiverse-foundation) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub)
- **已编目核心算法（`GOV-ALGO-10`）:** [`ALG-AI-01`](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/indexer/internal/linker/pipeline.go#L14-L93) (RunCrossRepoPipeline) · [`ALG-AI-02`](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/gateway/src/graph/d1Queries.ts#L4-L62) (getBlastRadius) · [中央注册表](https://github.com/WORLD-OF-METARANG/core-algorithms/blob/main/catalog/algorithms-registry.json)
- **10 标签页主 Google Sheet 实时公开链接（Commenter 权限）:** [1. `Discussions_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1003#gid=1003) · [2. `Repo_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=0#gid=0) · [3. `Issues_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1002#gid=1002) · [4. `Dashboard_Summary`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1001#gid=1001) · [5. `Repo_Readmes_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=656180027#gid=656180027) · [6. `Org_Audit_Snapshots`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1005#gid=1005) · [7. `Contributors_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=483767247#gid=483767247) · [8. `Forensic_Bugs_Tracker`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=491700838#gid=491700838) · [9. `Historical_Tasks_Catalog`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=25717900#gid=25717900) · [10. `Core_Algorithms_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1804485187#gid=1804485187)
<!-- METARANG-GOV-GRAPH:END -->
