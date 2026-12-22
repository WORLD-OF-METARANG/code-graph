<!-- METARANG-7LANG-HEADER-START -->
<!-- METARANG-DOC-REV: 2026-12-20T20:34:06Z | 695573dbb0a5 -->
<div dir="ltr" lang="ja-JP" itemscope itemtype="https://schema.org/SoftwareSourceCode">
  <meta itemprop="name" content="WORLD-OF-METARANG / code-graph" />
  <meta itemprop="codeRepository" content="https://github.com/WORLD-OF-METARANG/code-graph" />
  <meta itemprop="programmingLanguage" content="Go, TypeScript, SQLite D1, FTS5" />
  <meta itemprop="license" content="https://www.gnu.org/licenses/agpl-3.0" />
  <meta itemprop="version" content="AUDIT-v2026.12.19-R3" />
  <meta itemprop="inLanguage" content="ja-JP" />

![Audit Version](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-audit-version.svg) ![Org Repo Readiness](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-stability.svg) ![8 Operational Flows](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-operational-flows.svg)

**公式言語 (7/7):** [English](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/README.md) · [فارسی](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.fa.md) · [العربية](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.ar.md) · [Русский](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.ru.md) · [简体中文](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.zh.md) · [Türkçe](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.tr.md) · [日本語](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.ja.md)

> **アーキテクチャ役割 (`ai-mcp-graph` · `REPO-009`):** 全アクティブ・リポジトリ（41）構成の **Metarang オープンソースメタバース** (`WORLD-OF-METARANG`) を支えるポリレポ AST シンボルインデクサ、リポジトリ横断ブラスト半径（影響範囲）エンジン、`task-hub` 3D アーキテクチャグラフ出力器（`ArchitectureGraphV2`）、およびプライベート Cloudflare D1/FTS5 エッジ RPC ゲートウェイ（`CodeGraphRPC`）。
<!-- METARANG-7LANG-HEADER-END -->

# WORLD-OF-METARANG / `code-graph` (`REPO-009`)

全アクティブ・リポジトリ（41）構成の **Metarang オープンソースメタバース**（`GNU AGPL-3.0-only`）向け公式サーバーレス**ポリレポコードベース知識グラフ・一時 PR 影響範囲エンジン・エッジ RPC サービス**（`metarang-code-graph`）。Cloudflare Workers Free Tier と GitHub Actions 上で、自律 AI エージェント、マージ前リファクタリング安全ガード、および **`100M+`** 同時利用規模のエコシステム運用を支援します。

---

## 1. アーキテクチャ役割と 4 次元ガバナンス分類（4D Taxonomy）

`WORLD-OF-METARANG/code-graph`（`REPO-009`）は、外部依存ゼロの **Go 1.23** 並列 AST/コントラクトスキャナ（`indexer/`）と、**D1 SQLite** 再帰 CTE、**FTS5 BM25** 全文検索、**KV** キャッシュ・レート制限、オプションの **Workers AI**、およびプライベート **Service Bindings**（`CodeGraphRPC` / `BaleRouterRPC`）を提供する **TypeScript Cloudflare Worker**（`gateway/`、`metarang-code-graph`）を統合します。以下の全指標はベースラインコミット `819c3c1ae5a56a0af420f0f1dc61c61dd6a4d7c5`（`AUDIT-v2026.12.19-R3`）に対して直接検証されています。

| ガバナンス次元 | 検証済み実測値 | 根拠ソース |
| :--- | :--- | :--- |
| **リポジトリ ID / スラッグ** | `REPO-009` · `WORLD-OF-METARANG/code-graph` | `audit-engine/catalog/index-40-repos.json` |
| **科学ブランチ** | `ai-mcp-graph`（`stage3-ai-mcp`、DNA グループ：`Edge Nervous System`） | `technical-analysis.json` (`2.3.0`) |
| **実行プレーン** | `Edge-Worker`（`cloudflare-edge-worker`）+ GitHub Actions Go CLI | `gateway/wrangler.toml`, `metarang.dna.json` |
| **重要度・準備度** | `Tier-1-Mission-Critical` · **`81%`**（`AUDIT-v2026.12.19-R3`） | `FORENSIC_DOSSIER.md` |
| **ベースライン SHA** | `819c3c1ae5a56a0af420f0f1dc61c61dd6a4d7c5`（`origin/main`） | `git rev-parse origin/main` |
| **コードベース規模** | `45` ファイル（`.pyc` は `0`）· ソース/ワークフロー `1,702` LOC（合計 `1,947` LOC） | 決定論的 Git + AST スキャン |
| **シンボル・自動テスト** | **`51`** AST/ワークフローシンボル · **`6`** テストファイル中 **`7`** テスト（`245` LOC） | `code-graph.symbols.json` |
| **主要スタック** | Go 1.23 標準ライブラリ、TypeScript 5.8、D1/FTS5（`.md(16), .go(10), .ts(8), .json(5), .yml(5)`） | `go.mod`, `gateway/package.json` |
| **ライセンス・所有者** | `AGPL-3.0-only` · `@hosseinqadiri`（`HM-2000001`） | `LICENSE`, `.github/CODEOWNERS` |
| **アトミックロック対等リポジトリ** | `ai-mcp-server`, `task-hub`, `repo-topology`, `ci-actions`, `github-bale-router`, `audit-engine` | リポジトリ横断 RPC・CI 監査 |
| **利用外部ドメイン** | `api.github.com`（App `6097802`）、`tapi.bale.ai`（`BaleRouterRPC`） | `incremental-index.yml`, `telemetry.ts` |

---

## 2. リポジトリ横断アーキテクチャと実行トポロジ

`code-graph` は重いポリレポ構文解析と低遅延エッジクエリ応答を 2 つのステートレスプレーンに分離します。

1. **一時 Go 1.23 インデクシングプレーン（`indexer/`）：** 外部 Go 依存ゼロ。`.go`（`go/parser` + `go/ast`）、`.ts`/`.tsx`、`.proto`、`.sol` を並列走査し、決定論的 SHA-256 シンボル ID（`sym_<16-hex>`）を生成。4 段階優先度（gRPC/Proto、Solidity/ABI、REST/OpenAPI、SDK エクスポート）でリポジトリ間コントラクトを結合し、インメモリ PR 影響範囲オーバーレイ（`ComputeEphemeralOverlayWithPeers`）を実行し、`repo-topology` から `ArchitectureGraphV2`（`2.0.0`）を出力します。
2. **プライベートエッジ RPC プレーン（`gateway/`）：** Worker `metarang-code-graph` は `workers_dev = false` を設定（パブリック HTTP には `403` を返却）し、Cloudflare Service Bindings 経由で `CodeGraphRPC`（`WorkerEntrypoint`）を `ai-mcp-server` へ提供します。上限付き D1 再帰 CTE（既定 `2` ホップ、最大 `4` ホップ、最大 `40` ノード）および FTS5 BM25 検索を `CODE_GRAPH_DB` 上で実行し、`contextGovernor.ts`、`CODE_GRAPH_KV`、`BaleRouterRPC` で制御します。

### システムアーキテクチャ・フローチャート

```mermaid
flowchart LR
  subgraph SRC["ポリレポ入力ソース"]
    REPOS["40 公開リポジトリ\n(Go · TS · Proto · Sol)"]
    TOPO["repo-topology\n(repos.json · edges.json)"]
    DNA["metarang.dna.json\n(atomic_lock_peers)"]
  end

  subgraph IDX["Go 1.23 インデクサ (GitHub Actions)"]
    SCAN["scanner.go\nScanRepositoryConcurrent"]
    LINK["pipeline.go\nRunCrossRepoPipeline"]
    OVER["pr_blast_radius.go\nComputeEphemeralOverlay"]
    EXP["taskhub_graph.go\nBuildGraphFromTopologyDir"]
  end

  subgraph EDGE["Cloudflare Worker (metarang-code-graph)"]
    D1[("D1 SQLite + FTS5\nrepos · files · symbols · edges\nsymbols_fts · repo_topology_edges")]
    KV[("KV 名前空間\n影響キャッシュ・レート制限")]
    RPC["CodeGraphRPC\n(WorkerEntrypoint)"]
    GOV["contextGovernor.ts\n上限制御・SlicedSymbol"]
  end

  subgraph CONS["エコシステム利用者"]
    MCP["ai-mcp-server\n(/mcp と /mcp/dev)"]
    HUB["task-hub\n(3D ArchitectureGraphV2)"]
    BALE["github-bale-router\n(BaleRouterRPC)"]
    CI["ci-actions@v2\n(PR ゲート)"]
  end

  REPOS --> SCAN --> LINK --> OVER --> CI
  DNA --> OVER
  TOPO --> EXP --> HUB
  LINK -. "計画中 D1 バッチ SQL (MR-CG-04)" .-> D1
  D1 <--> RPC
  KV <--> RPC
  RPC <--> GOV
  MCP <-->|"Service Binding"| RPC
  RPC -->|"notifyRepo"| BALE
  RPC -->|"exportTaskHubArchitectureGraph"| HUB
```

### 実行時 RPC クエリ・一時 PR アラートシーケンス図

```mermaid
sequenceDiagram
  autonumber
  participant Agent as ai-mcp-server / AI エージェント
  participant RPC as CodeGraphRPC (index.ts)
  participant KV as checkRateLimit / キャッシュ (KV)
  participant D1 as d1Queries.ts (D1 SQLite)
  participant Gov as contextGovernor.ts
  participant Bale as BaleRouterRPC

  Agent->>RPC: getBlastRadius(repo, symbolOrFile, maxHops, caller)
  RPC->>KV: checkRateLimit(env, caller.subject, caller.tier)
  alt レート制限超過
    KV-->>RPC: { allowed: false, limit }
    RPC-->>Agent: { ok: false, error: "RATE_LIMIT_EXCEEDED" }
  else 許可
    RPC->>KV: get("cg:blast:...")
    alt キャッシュヒット
      KV-->>RPC: キャッシュ済み JSON
      RPC-->>Agent: { ok: true, cached: true, data }
    else キャッシュミス
      RPC->>D1: getBlastRadius(CODE_GRAPH_DB, repo, symbolOrFile, maxHops)
      D1->>Gov: enforceContextLimits(requestedHops, 2, 4, 40)
      D1->>D1: symbols + files + edges 上の再帰 CTE 実行
      D1->>Gov: sliceSymbolRow(row)（240 文字上限）
      D1-->>RPC: { seed, hops, truncated, impacted_repos, nodes }
      RPC->>KV: put(cacheKey, JSON, ttl=300s)
      RPC-->>Agent: { ok: true, cached: false, data }
    end
  end
  Agent->>RPC: POST /internal/alert-test（または重大障害フック）
  RPC->>Bale: notifyBaleCritical -> notifyRepo("code-graph", msg)
  Bale-->>RPC: { ok: true, repo, chat_id }
```

---

## 3. コードベース構造と全エクスポートシンボル一覧（全 51 シンボル）

ディレクトリ構成：`indexer/`（Go 1.23 AST スキャナ、4 層リンカ、PR オーバーレイ、トポロジ出力器）、`gateway/`（Cloudflare Worker RPC ゲートウェイ、D1 マイグレーション、Vitest テスト）、`.github/workflows/`（5 本の CI/CD ワークフロー）、`docs/`（イシューパック・タスク引き継ぎ文書）。`code-graph/snapshots/repos/code-graph.symbols.json`（コミット `819c3c1ae5a56a0af420f0f1dc61c61dd6a4d7c5`）に記録された全 **51** シンボル：

| # | 位置 | シンボル | 種別 | 役割 |
| :-: | :--- | :--- | :--- | :--- |
| 1 | `.github/workflows/deploy-worker.yml:1` | `Deploy Cloudflare Worker & D1 Migrations` | `workflow` | テスト・D1 マイグレーション適用・`gateway/` デプロイ |
| 2 | `.github/workflows/incremental-index.yml:1` | `Incremental Code-Graph Indexer` | `workflow` | 公開リポジトリ検証（App `6097802`）＋増分 Go インデクサ |
| 3 | `.github/workflows/metarang-core.yml:1` | `MetaRang Unified Governance & CI` | `workflow` | 再利用可能 `ci-actions@v2` ゲート呼び出し |
| 4 | `.github/workflows/nightly-self-heal.yml:1` | `Nightly Self-Healing Graph Sync` | `workflow` | 毎日 `02:00 UTC` のグラフ出力検証 |
| 5 | `.github/workflows/pr-blast-radius-gate.yml:1` | `Code-Graph CI & Ephemeral PR Blast-Radius Gate` | `workflow` | Go race テスト、`pr-overlay`、ゲートウェイ CI |
| 6 | `gateway/src/graph/contextGovernor.ts:1` | `ContextLimits` | `interface` | `{ hops, maxNodes }` 探索上限制約 |
| 7 | `gateway/src/graph/contextGovernor.ts:6` | `enforceContextLimits` | `function` | ホップ数を `1..4`（既定 `2`）にクランプ |
| 8 | `gateway/src/graph/contextGovernor.ts:20` | `SlicedSymbol` | `interface` | LLM コンテキスト保護用の軽量シンボル DTO |
| 9 | `gateway/src/graph/contextGovernor.ts:30` | `sliceSymbolRow` | `function` | D1 行を 240 文字 docstring 上限付きで変換 |
| 10 | `gateway/src/graph/d1Queries.ts:4` | `getBlastRadius` | `function` | 影響リポジトリを算出する逆方向再帰 CTE |
| 11 | `gateway/src/graph/d1Queries.ts:64` | `traceCallChain` | `function` | 呼び出しチェーンを辿る順方向再帰 CTE |
| 12 | `gateway/src/graph/d1Queries.ts:116` | `findSymbolReferences` | `function` | 直接の被参照シンボル検索（`LIMIT 40`） |
| 13 | `gateway/src/graph/d1Queries.ts:136` | `searchSymbolsFTS5` | `function` | FTS5 BM25 全文シンボル検索（`LIMIT 25`） |
| 14 | `gateway/src/graph/d1Queries.ts:171` | `getRepoTopologyImpact` | `function` | `repo_topology_edges` 上の再帰 CTE |
| 15 | `gateway/src/graph/d1Queries.ts:217` | `exportArchitectureGraph` | `function` | D1 から `ArchitectureGraphV2`（`2.0.0`）を構築 |
| 16 | `gateway/src/index.ts:18` | `CodeGraphRPC` | `class` | `WorkerEntrypoint<Env>`（全 8 RPC メソッド公開） |
| 17 | `gateway/src/index.ts:84` | `CodeGraphRPC.exportArchitectureGraph` | `rpc_method` | JSON 形式 `ArchitectureGraphV2` 出力 |
| 18 | `gateway/src/index.ts:91` | `CodeGraphRPC.exportTaskHubArchitectureGraph` | `rpc_method` | `task-hub` 3D ビューア向け出力エイリアス |
| 19 | `gateway/src/index.ts:96` | `CodeGraphRPC.invalidateRepoCache` | `rpc_method` | プレフィックス `cg:blast:<repo>:` の KV キー削除 |
| 20 | `gateway/src/index.ts:105` | `CodeGraphRPC.fetch` | `rpc_method` | `/health`、`/internal/alert-test`、`403` の HTTP ハンドラ |
| 21 | `gateway/src/middleware/rateLimiter.ts:3` | `checkRateLimit` | `function` | 1 分固定バケット KV レートリミッタ |
| 22 | `gateway/src/middleware/telemetry.ts:3` | `logStructured` | `function` | 構造化 JSON ロガー（`metarang-code-graph`） |
| 23 | `gateway/src/middleware/telemetry.ts:19` | `notifyBaleCritical` | `function` | `BALE_ROUTER.notifyRepo(...)` 通知送出 |
| 24 | `gateway/src/types/env.ts:1` | `BaleRouterRPC` | `interface` | Bale 通知用 Service Binding コントラクト |
| 25 | `gateway/src/types/env.ts:9` | `Env` | `interface` | Worker D1/KV/AI/Service バインディングおよび環境変数 |
| 26 | `gateway/src/types/env.ts:24` | `CallerTier` | `type` | 呼び出し元ティア型（`"public" \| "internal"`） |
| 27 | `gateway/src/types/env.ts:26` | `ArchitectureGraphV2` | `interface` | `schema_version: "2.0.0"` 組織グラフ契約 |
| 28 | `indexer/cmd/codegraph-indexer/main.go:17` | `dnaGuardDoc` | `struct` | DNA JSON から `atomic_lock_peers` を解析 |
| 29 | `indexer/cmd/codegraph-indexer/main.go:23` | `defaultSeedGraph` | `function` | 6 ノード / 4 エッジのフォールバック種グラフ |
| 30 | `indexer/cmd/codegraph-indexer/main.go:41` | `main` | `function` | CLI ルータ（`export`、`incremental`、`full`、`pr-overlay`） |
| 31 | `indexer/internal/exporter/taskhub_graph.go:14` | `topologyRepoEntry` | `struct` | `repos.json` リポジトリ要素モデル |
| 32 | `indexer/internal/exporter/taskhub_graph.go:22` | `topologyReposWrapper` | `struct` | `{ repositories: [...] }` フォールバックラッパ |
| 33 | `indexer/internal/exporter/taskhub_graph.go:26` | `topologyEdgeEntry` | `struct` | `edges.json` エッジ要素モデル |
| 34 | `indexer/internal/exporter/taskhub_graph.go:33` | `topologyEdgesDoc` | `struct` | ルート `{ edges: [...] }` ドキュメント |
| 35 | `indexer/internal/exporter/taskhub_graph.go:38` | `MapDomainLayerToGraphLayer` | `function` | レイヤを `core/edge/external/repos` へ正規化 |
| 36 | `indexer/internal/exporter/taskhub_graph.go:59` | `MapRelationToCycle` | `function` | 関係を `i18n/ci/ai-qa/task/runtime` サイクルへ対応付け |
| 37 | `indexer/internal/exporter/taskhub_graph.go:75` | `formatLabel` | `function` | リポジトリスラッグを表示ラベルへ整形 |
| 38 | `indexer/internal/exporter/taskhub_graph.go:89` | `BuildGraphFromTopologyDir` | `function` | トポロジを読み込み重複排除・ソートして構築 |
| 39 | `indexer/internal/exporter/taskhub_graph.go:172` | `WriteArchitectureGraphV2` | `function` | `0600` 権限で `ArchitectureGraphV2` JSON を書き出し |
| 40 | `indexer/internal/linker/pipeline.go:14` | `RunCrossRepoPipeline` | `function` | 4 層リポジトリ横断シンボルリンカ |
| 41 | `indexer/internal/model/graph.go:4` | `RepoNode` | `struct` | `task-hub` v2.0.0 ノード構造体 |
| 42 | `indexer/internal/model/graph.go:13` | `RepoEdge` | `struct` | `task-hub` v2.0.0 エッジ構造体 |
| 43 | `indexer/internal/model/graph.go:20` | `ArchitectureGraphV2` | `struct` | Go 側トップレベル出力ドキュメント |
| 44 | `indexer/internal/model/graph.go:27` | `Symbol` | `struct` | AST/コントラクト索引シンボルモデル |
| 45 | `indexer/internal/model/graph.go:41` | `Edge` | `struct` | 有向シンボル/リポジトリエッジ（`Tier 1..4`） |
| 46 | `indexer/internal/overlay/pr_blast_radius.go:11` | `PRImpactReport` | `struct` | 一時 PR 影響範囲レポート DTO |
| 47 | `indexer/internal/overlay/pr_blast_radius.go:24` | `ComputeEphemeralOverlay` | `function` | `ComputeEphemeralOverlayWithPeers`（`L29`）へのラッパ |
| 48 | `indexer/internal/scanner/scanner.go:28` | `makeSymbolID` | `function` | 決定論的 SHA-256 `sym_<16-hex>` ID 生成 |
| 49 | `indexer/internal/scanner/scanner.go:34` | `ScanRepositoryConcurrent` | `function` | 並列多言語 AST/正規表現スキャナ |
| 50 | `indexer/internal/scanner/scanner.go:105` | `extractFileSymbols` | `function` | `.go` は AST、`.proto/.sol/.ts` は正規表現へ振り分け |
| 51 | `indexer/internal/scanner/scanner.go:189` | `parseGoAST` | `function` | 標準 `go/ast` による `func`/`type` 抽出器 |

---

## 4. `CodeGraphRPC`・D1 スキーマ検証マトリクスと利用例

### 4.1 `CodeGraphRPC`・HTTP サーフェス検証マトリクス

| メソッド / ルート | シグネチャ / 挙動 | レート制限 / キャッシュ | フォレンジック検証メモ |
| :--- | :--- | :---: | :--- |
| `getBlastRadius` | `(repo, symbolOrFile, maxHops?, caller?)` | あり / 300 秒 KV | 逆 CTE（`1..4` ホップ、`40` ノード）；`ai-mcp-server` と `caller` 不整合 |
| `traceCallChain` | `(symbol, depth?, caller?)` | あり / なし | 順方向 `UNION ALL` CTE；循環ガード欠如（`SEC-CG-03`） |
| `findSymbolReferences` | `(symbol, caller?)` | あり / なし | 被参照結合検索（`LIMIT 40`） |
| `searchSymbols` | `(query, repo?, caller?)` | あり / なし | FTS5 BM25（`LIMIT 25`）；`-`/`.`/演算子が未クォート（`SEC-CG-03`） |
| `getRepoTopologyImpact` | `(repo, maxHops?, caller?)` | あり / なし | `d1Queries.ts:180` が `maxNodes=39` を固定し 41 構成の `audit-engine`（`REPO-040`）を切り捨て |
| `exportArchitectureGraph` | `(format: "json" = "json")` | **なし / なし** | `ArchitectureGraphV2`（`2.0.0`）を返却；無制限（`SEC-CG-04`） |
| `exportTaskHubArchitectureGraph` | `()` | **なし / なし** | `exportArchitectureGraph("json")` へ委譲 |
| `invalidateRepoCache` | `(repoName: string)` | **なし / 更新系** | `cg:blast:<repoName>:*` を削除；未認証（`SEC-CG-04`） |
| `ANY /health` · `POST /internal/alert-test` · `default` | ヘルス JSON · Bale 疎通 · `403` | なし | `/internal/alert-test` は任意の `Fetcher` から未認証実行可能（`SEC-CG-04`） |

> **検証済みリポジトリ横断ドリフト：** `ai-mcp-server` はサービス名 `metarang-code-graph-gateway` を期待（`wrangler.toml:1` は `metarang-code-graph`）、3 件の RPC シグネチャずれと `{ subject, tier }` 不一致があり、`wrangler.toml:14,20` に未プロビジョニングのプレースホルダ ID が残存、`main.go` には D1 SQL 書き込み処理が未実装（`incremental-index.yml` / `nightly-self-heal.yml` は非永続スタブ）。

### 4.2 Cloudflare D1 SQLite・FTS5 マイグレーション

- **`0001_initial_graph.sql`：** `repos`（`is_public = 1` 制約）、`files`、`symbols`、`edges`、仮想テーブル `symbols_fts`（`porter unicode61`）、5 本の B-tree インデックス、およびトリガ `trg_symbols_ai`・`trg_symbols_ad`・`trg_symbols_au` を作成。
- **`0002_repo_topology_federation.sql`：** `repos` に `domain_layer`、`science_branch`、`ci_profile`、`migration_status` を追加し、`repo_topology_edges`（8 サイクル・3 インデックス）を作成。

### 4.3 Go CLI および TypeScript `CodeGraphRPC` 利用スニペット

```bash
# repo-topology から ArchitectureGraphV2 (v2.0.0) をエクスポート
cd indexer && go run ./cmd/codegraph-indexer --mode=export --topology-dir=../../repo-topology/topology --out=../architecture-graph.json

# 増分 AST スキャンを実行（JSON 出力）
go run ./cmd/codegraph-indexer --mode=incremental --repo=code-graph --root=.. --out=../code-graph.index.json

# インメモリ一時 PR 影響範囲オーバーレイを計算（D1 書き込みゼロ）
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

## 5. 正確なインストール・同期・ビルド・テストコマンド

```bash
# Go 1.23 AST インデクサ — vet・競合検出テスト・バイナリビルド
cd indexer && go vet ./... && go test -v -race ./... && go build -o ../codegraph-indexer ./cmd/codegraph-indexer

# Cloudflare Worker ゲートウェイ — 決定論的インストール・型検査・Vitest
cd ../gateway && npm ci && npm run typecheck && npm test

# ローカル D1 マイグレーション適用と Wrangler 開発サーバ起動
npx wrangler d1 migrations apply metarang-code-graph-db --local && npm run dev
```

**自動テスト一覧（`6` ファイル・`7` テスト・`245` LOC）：** `scanner_test.go`、`pipeline_test.go`、`pr_blast_radius_test.go`、`taskhub_graph_test.go`（Go `testing`）、および `gateway/tests/contextGovernor.test.ts`、`gateway/tests/topologyFederation.test.ts`（`vitest 3.1.1`）。

---

## 6. 環境・ランタイム設定マトリクス

| キー / フラグ | 場所・既定値 | 用途と監査状況 |
| :--- | :--- | :--- |
| `name` / `workers_dev` | `wrangler.toml:1,8` · `metarang-code-graph` / `false` | プライベート Worker 名；公開 `*.workers.dev` を無効化 |
| `CODE_GRAPH_DB` | `wrangler.toml:11-15` · `metarang-code-graph-db` | D1 SQLite + FTS5 DB（`:14` は未設定 `REPLACE_WITH_D1_DATABASE_ID`） |
| `CODE_GRAPH_KV` | `wrangler.toml:18-20` · KV バインディング | 影響キャッシュ・レート制限（`:20` は未設定 `REPLACE_WITH_KV_NAMESPACE_ID`） |
| `AI` / `BALE_ROUTER` | `wrangler.toml:23-30` · Workers AI / `BaleRouterRPC` | 任意 1 万ニューロン/日 AI；`metarang-github-bale-router` 通知 |
| `ORGANIZATION` / `SCHEMA_VERSION` | `[vars]` · `"WORLD-OF-METARANG"` / `"2.0.0"` | 組織名前空間と `ArchitectureGraphV2` スキーマ版 |
| `DEFAULT_MAX_HOPS` / `HARD_MAX_HOPS` / `MAX_NODES_PER_QUERY` | `[vars]` · `"2"` / `"4"` / `"40"` | コンテキスト制御の探索ホップ数・ノード上限 |
| `PUBLIC_RATE_LIMIT_PER_MIN` / `INTERNAL_RATE_LIMIT_PER_MIN` / `CACHE_TTL_SECONDS` | `[vars]` · `"30"` / `"300"` / `"300"` | ティア別分単位レート制限と `cg:blast:*` キャッシュ TTL |
| `--mode`, `--repo`, `--root`, `--changed-files`, `--dna`, `--topology-dir`, `--out` | `main.go:42-48` · 既定 `export`, `code-graph`, `.` | Go CLI 実行モード・スキャンルート・PR 差分・DNA・トポロジ経路 |
| `GOVERNANCE_APP_ID` / `GOVERNANCE_APP_PRIVATE_KEY` | CI 変数/シークレット · 既定 `6097802` | `incremental-index.yml` で短期 GitHub App トークンを発行 |
| `CLOUDFLARE_API_TOKEN` / `CLOUDFLARE_ACCOUNT_ID` / `GEMINI_API_KEY` | GitHub Secrets | リモート D1/Worker 配備（`deploy-worker.yml`）と `ci-actions@v2` AI ゲート |

---

## 7. `ci-actions@v2` 4段階ゼロオーバーライド品質ゲートと現行フォレンジック監査指摘

`.github/workflows/metarang-core.yml` は `pr-blast-radius-gate.yml` と連携して **`ci-actions@v2` 4段階ゼロオーバーライド品質ゲート**（`governance`、`auto-ci`、`security-gate`、`ai-spec-gate`）を実行します。不変要件としてサードパーティ Action の 40 文字 Commit SHA 固定、厳密な `LF` 改行、`SHA-256` ダイジェスト、AI ゲートの逐次キューイング（`ai-spec-gate.needs: [governance, security-gate]`）、およびインライン SAST/シークレットスキャナ回避記述の全面禁止が強制されます。

| 指摘 ID | 重大度 | 正確な箇所 | 検証済みフォレンジック根拠（`819c3c1ae5a56a0af420f0f1dc61c61dd6a4d7c5`） |
| :--- | :---: | :--- | :--- |
| `SEC-CG-01` | **CRITICAL** | `gateway/src/middleware/rateLimiter.ts:9-24` | 非アトミックな KV read-modify-write により並列迂回が可能、`NaN` 上限でフェイルオープン（`NaN >= limit` が `false`）、`try/catch` 不在のまま 300 req/min で 4 分未満に Free Tier の日次 `1,000` KV 書き込み枠を枯渇。 |
| `SEC-CG-02` | **CRITICAL** | `.github/workflows/metarang-core.yml:37,55`・`deploy-worker.yml:27` | `:55` の `${ secrets.GEMINI_API_KEY }` が二重波括弧欠落でリテラル文字列を送信；`:37` で `ai-spec-gate.needs` から `security-gate` が欠落；`deploy-worker.yml:27` がステップ `if:` で無効な `secrets.*` を参照し `permissions:` を省略。 |
| `SEC-CG-03` | **HIGH** | `gateway/src/graph/d1Queries.ts:24,27-34,82-89,141,183-192` | FTS5 `MATCH` が `-`、`.`、`AND/OR/NOT/NEAR` を温存（`code-graph` が `code NOT graph` となりドットは `SQLITE_ERROR`）；`LIKE` ワイルドカード未エスケープ（`:24`）；3 つの `UNION ALL` 再帰 CTE に循環ガード不在（$O(d^4)$ 爆発）。 |
| `SEC-CG-04` | **HIGH** | `gateway/src/index.ts:19-101,115-118`・`contextGovernor.ts:12-41` | 未認証 `POST /internal/alert-test` が任意の `Fetcher` 経由で Bale スパムを許容；無制限な `invalidateRepoCache` / `exportArchitectureGraph`；`Number.isNaN` が文字列ホップで `hops: NaN` を生成；未サニタイズ docstring による間接プロンプトインジェクション懸念。 |
| `SEC-CG-05` | **HIGH** | `indexer/internal/scanner/scanner.go:39-58,107-121,189-209` | リポジトリ外のシンボリックリンクを追従し、2 MiB 検査前にファイル全体を読み込み（`.go` では上限完全迂回）、`strings.Count` による $O(M \cdot L)$ 行数計算を行い、バイトスライス `doc[:200]` でペルシャ語・日本語など UTF-8 を破損。 |
| `SEC-CG-06` | **HIGH** | `indexer/`（12 ファイル）・`incremental-index.yml:38-41,52` | 12 件のインライン `gosec` `G304` 抑制アノテーションが `ci-actions` ゼロオーバーライド方針に違反；未検証の `TARGET_REPO` を `gh api` パスに補間；存在しない `indexer/go.sum` を参照。 |
| `PERF-CG-01` | **HIGH** | `gateway/migrations/0001_initial_graph.sql:64-87` | `symbols_fts` が `symbol_id UNINDEXED` のため削除/更新トリガ（`trg_symbols_ad`/`au`）が毎回 FTS5 全表走査を実行；`symbols(qualified_name)`・`symbols(file_id)`・`files(path)` のインデックス欠如。 |
| `PERF-CG-02` | **MEDIUM** | `pr_blast_radius.go:74-96`・`main.go:111-113` | `pr-overlay` はローカル単一リポジトリのみ走査（横断エッジ `0` 件）、各ホップで上限なく `baseEdges` を線形走査；CI 同期ワークフローが D1 へ永続化しない。 |
| `DEBT-CG-01` | **MEDIUM** | `gateway/package.json:13-14`・`gateway/tests/` | 未使用の `@modelcontextprotocol/sdk` と `zod`；`index.ts`、`rateLimiter.ts`、`telemetry.ts`、`sliceSymbolRow`、`d1Queries.ts` の 4/6 関数、および `main.go` がテストカバレッジ `0%`；39 リポジトリ上限で `REPO-040` が欠落。 |

---

## 8. `task-hub` イシュー優先ワークフロー、ロードマップ（`MR-CG-01`..`05`）、XP 貢献台帳と 5 ガバナンス金庫

`main` への直接コミットは禁止されています。すべての変更は **`WORLD-OF-METARANG/task-hub`** のイシュー優先ワークフローに従います：（1）プッシュ**前**にリポジトリサブイシューを作成・担当割当し親 `task-hub` エピックへ紐付け；（2）`git commit -s`（DCO）で署名し `Task-UID`、**タイムトンネル統合認証 (Time-Tunnel SSO)** 認証済み `Citizen-ID`、`Closes WORLD-OF-METARANG/code-graph#<issue>` を記載；（3）バイリンガル引き継ぎ `docs/tasks/<TASK-UID>/README.md` を作成。マージ済み PR は自動的に **XP貢献台帳および国際エンジニア実績** へ記録されます。

### 優先度付きエンジニアリング改善ロードマップ（`WORLD-OF-METARANG/task-hub`）

| タスク UID | 優先度 | 施策 | 受け入れ基準 |
| :--- | :---: | :--- | :--- |
| `MR-CG-01` | **P0** | `CodeGraphRPC` 契約整合と `/internal/alert-test` 保護 | Worker 名（`metarang-code-graph`）、RPC シグネチャ、`{ subject, tier }` の `zod` 検証を統一；`/internal/alert-test` と `invalidateRepoCache` を認証化または削除；`Number.isFinite` 採用。 |
| `MR-CG-02` | **P0** | KV リミッタ置換と FTS5/CTE 堅牢化 | `[[ratelimits]]` / Durable Object へ移行；FTS5 トークン引用、`LIKE` エスケープ、全 3 CTE への循環ガード追加、`SlicedSymbol` サニタイズと上限設定。 |
| `MR-CG-03` | **P1** | 全 5 CI ワークフロー修正と 12 件の `G304` 抑制除去 | `${{ secrets.GEMINI_API_KEY }}`、`ai-spec-gate.needs`、`deploy-worker.yml:27`、`TARGET_REPO` 検証、`$GH_BASE_REF` 引用、およびルート包含検証へ置換。 |
| `MR-CG-04` | **P1** | Go スキャナ堅牢化・外部コンテンツ FTS5・実 D1 同期 | シンボリックリンク拒否、読込前 `os.Stat` 上限、$O(N)$ 行索引、rune 単位 UTF-8 切り詰め、マイグレーション `0003`、41+ リポジトリ上限、D1 バッチ SQL 出力。 |
| `MR-CG-05` | **P2** | 実 SQLite/Miniflare ゲートウェイ＆インデクサテスト整備 | 全 `CodeGraphRPC` メソッド、FTS5 境界クエリ、循環 CTE、`sliceSymbolRow`、レート制限障害、CLI/スキャナ異常系を網羅。 |

### 同期済み 5 ガバナンス金庫（`AUDIT-v2026.12.19-R3`）

| 金庫 | ガバナンスリポジトリ | 正式成果物パス |
| :---: | :--- | :--- |
| **1** | [`WORLD-OF-METARANG/audit-engine`](https://github.com/WORLD-OF-METARANG/audit-engine) | `catalog/ai-mcp-graph/code-graph/FORENSIC_DOSSIER.md`・`technical-analysis.json` |
| **2** | [`WORLD-OF-METARANG/code-graph`](https://github.com/WORLD-OF-METARANG/code-graph) | `snapshots/repos/code-graph.symbols.json`（インテリジェンスメッシュブランチ） |
| **3** | [`WORLD-OF-METARANG/repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) | `topology/agents-guides/code-graph.GEMINI.md`（`./GEMINI.md` へミラー） |
| **4** | [`WORLD-OF-METARANG/executive-specs`](https://github.com/WORLD-OF-METARANG/executive-specs) | `architecture/dossiers/ai-mcp-graph/code-graph-charter.md` |
| **5** | [`WORLD-OF-METARANG/metarang-media`](https://github.com/WORLD-OF-METARANG/metarang-media) | `geo-dossiers/code-graph.md`・`llms.txt` |

</div>

---

<!-- METARANG-GOV-GRAPH:START -->
## ライブ・ガバナンス、リポジトリ間トポロジー＆マスターシート・グラフ

![GOV-STAGE-11](https://img.shields.io/badge/Governance-PR_%E2%86%92_main_(ci--actions%40v2)-10b981)

- **標準ロールとアーキテクチャ層:** `code-graph` · `edge` / `ai-codebase-intelligence` (`ci_profile: go-cloudflare-d1`) — Go AST symbol indexer & Cloudflare D1 FTS5 polyrepo code intelligence gateway | نمایه‌ساز AST با Go و درگاه هوش کدنویسی D1/FTS5 در کل مخازن متارنگ
- **GOV-STAGE-11 デリバリー経路:** 標準ガバナンス保護 `PR -> main` (`dokploy_stage_enabled: false`)
- **ガバナンス制御プレーン:** [`.github`](https://github.com/WORLD-OF-METARANG/.github) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`executive-specs`](https://github.com/WORLD-OF-METARANG/executive-specs) · [`repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) · [`code-graph`](https://github.com/WORLD-OF-METARANG/code-graph) · [`audit-engine`](https://github.com/WORLD-OF-METARANG/audit-engine) · [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`github-bale-router`](https://github.com/WORLD-OF-METARANG/github-bale-router) · [`core-algorithms`](https://github.com/WORLD-OF-METARANG/core-algorithms) · [リビング憲法 `v2.3.0`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/constitution/governance-constitution.json)
- **上流プロバイダー:** [`github-bale-router`](https://github.com/WORLD-OF-METARANG/github-bale-router) · [`repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub)
- **下流コンシューマー（`LOCKSTEP` ピア）:** [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`multiverse-foundation`](https://github.com/WORLD-OF-METARANG/multiverse-foundation) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub)
- **登録済みコアアルゴリズム（`GOV-ALGO-10`）:** [`ALG-AI-01`](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/indexer/internal/linker/pipeline.go#L14-L93) (RunCrossRepoPipeline) · [`ALG-AI-02`](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/gateway/src/graph/d1Queries.ts#L4-L62) (getBlastRadius) · [中央レジストリ](https://github.com/WORLD-OF-METARANG/core-algorithms/blob/main/catalog/algorithms-registry.json)
- **ライブ 10 タブ Master Google Sheet（公開コメント権限ディープリンク）:** [1. `Discussions_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1003#gid=1003) · [2. `Repo_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=0#gid=0) · [3. `Issues_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1002#gid=1002) · [4. `Dashboard_Summary`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1001#gid=1001) · [5. `Repo_Readmes_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=656180027#gid=656180027) · [6. `Org_Audit_Snapshots`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1005#gid=1005) · [7. `Contributors_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=483767247#gid=483767247) · [8. `Forensic_Bugs_Tracker`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=491700838#gid=491700838) · [9. `Historical_Tasks_Catalog`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=25717900#gid=25717900) · [10. `Core_Algorithms_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1804485187#gid=1804485187)
<!-- METARANG-GOV-GRAPH:END -->
