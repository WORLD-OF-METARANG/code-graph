<!-- METARANG-7LANG-HEADER-START -->
<!-- METARANG-DOC-REV: 2026-12-20T20:34:06Z | 695573dbb0a5 -->
<div dir="ltr" lang="tr-TR" itemscope itemtype="https://schema.org/SoftwareSourceCode">
  <meta itemprop="name" content="WORLD-OF-METARANG / code-graph" />
  <meta itemprop="codeRepository" content="https://github.com/WORLD-OF-METARANG/code-graph" />
  <meta itemprop="programmingLanguage" content="Go, TypeScript, SQLite D1, FTS5" />
  <meta itemprop="license" content="https://www.gnu.org/licenses/agpl-3.0" />
  <meta itemprop="version" content="AUDIT-v2026.12.19-R3" />
  <meta itemprop="inLanguage" content="tr-TR" />

![Audit Version](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-audit-version.svg) ![Org Repo Readiness](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-stability.svg) ![8 Operational Flows](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-operational-flows.svg)

**Resmi Diller (7/7):** [English](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/README.md) · [فارسی](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.fa.md) · [العربية](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.ar.md) · [Русский](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.ru.md) · [简体中文](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.zh.md) · [Türkçe](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.tr.md) · [日本語](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.ja.md)

> **Mimari Rol (`ai-mcp-graph` · `REPO-009`):** aktif (41 depoluk) **Metarang Açık Kaynak Metaverse** (`WORLD-OF-METARANG`) ekosistemi için çoklu depo AST sembol indeksleyici, depolar arası etki yarıçapı (Blast Radius) motoru, `task-hub` 3B mimari graf dışa aktarıcısı (`ArchitectureGraphV2`) ve özel Cloudflare D1/FTS5 uç RPC ağ geçidi (`CodeGraphRPC`).
<!-- METARANG-7LANG-HEADER-END -->

# WORLD-OF-METARANG / `code-graph` (`REPO-009`)

aktif (41 depoluk) **Metarang Açık Kaynak Metaverse** (`GNU AGPL-3.0-only`) ekosistemi için resmi sunucusuz **Çoklu Depo Kod Tabanı Bilgi Grafı, Geçici PR Etki Yarıçapı Motoru ve Uç RPC Servisi** (`metarang-code-graph`); otonom yapay zekâ ajanları, birleştirme öncesi yeniden düzenleme güvenliği ve Cloudflare Workers Free Tier + GitHub Actions üzerinde **`100M+`** eşzamanlı kullanıcı ölçeği için tasarlanmıştır.

---

## 1. Mimari Rol ve 4B Yönetişim Taksonomisi (4D Taxonomy)

`WORLD-OF-METARANG/code-graph` (`REPO-009`), harici bağımlılığı olmayan **Go 1.23** eşzamanlı AST/sözleşme tarayıcısını (`indexer/`) **D1 SQLite** özyinelemeli CTE sorguları, **FTS5 BM25** tam metin araması, **KV** önbellek/hız sınırlama, isteğe bağlı **Workers AI** ve özel **Service Bindings** (`CodeGraphRPC` / `BaleRouterRPC`) sunan **TypeScript Cloudflare Worker** (`gateway/`, `metarang-code-graph`) ile birleştirir. Aşağıdaki tüm değerler doğrudan `819c3c1ae5a56a0af420f0f1dc61c61dd6a4d7c5` temel commit'ine (`AUDIT-v2026.12.19-R3`) karşı doğrulanmıştır.

| Yönetişim Boyutu | Doğrulanmış Gerçek Değer | Kanıt Kaynağı |
| :--- | :--- | :--- |
| **Depo Kimliği ve Adı** | `REPO-009` · `WORLD-OF-METARANG/code-graph` | `audit-engine/catalog/index-40-repos.json` |
| **Bilim Dalı** | `ai-mcp-graph` (`stage3-ai-mcp`, DNA grubu: `Edge Nervous System`) | `technical-analysis.json` (`2.3.0`) |
| **Çalıştırma Düzlemi** | `Edge-Worker` (`cloudflare-edge-worker`) + GitHub Actions Go CLI | `gateway/wrangler.toml`, `metarang.dna.json` |
| **Kritiklik ve Hazırlık** | `Tier-1-Mission-Critical` · **`81%`** (`AUDIT-v2026.12.19-R3`) | `FORENSIC_DOSSIER.md` |
| **Temel Commit SHA** | `819c3c1ae5a56a0af420f0f1dc61c61dd6a4d7c5` (`origin/main`) | `git rev-parse origin/main` |
| **Kod Tabanı Boyutu** | `45` dosya (`0` `.pyc`) · `1,702` kaynak/iş akışı LOC (`1,947` toplam LOC) | Deterministik Git + AST taraması |
| **Semboller ve Testler** | **`51`** AST/iş akışı sembolü · **`6`** test dosyasında **`7`** test (`245` LOC) | `code-graph.symbols.json` |
| **Birincil Teknoloji Yığını** | Go 1.23 stdlib, TypeScript 5.8, D1/FTS5 (`.md(16), .go(10), .ts(8), .json(5), .yml(5)`) | `go.mod`, `gateway/package.json` |
| **Lisans ve Sahiplik** | `AGPL-3.0-only` · `@hosseinqadiri` (`HM-2000001`) | `LICENSE`, `.github/CODEOWNERS` |
| **Atomik Kilit Eşleri** | `ai-mcp-server`, `task-hub`, `repo-topology`, `ci-actions`, `github-bale-router`, `audit-engine` | Depolar arası RPC ve iş akışı denetimi |
| **Tüketilen Dış Alanlar** | `api.github.com` (Uygulama `6097802`), `tapi.bale.ai` (`BaleRouterRPC`) | `incremental-index.yml`, `telemetry.ts` |

---

## 2. Depolar Arası Mimari ve Yürütme Topolojisi

`code-graph`, yoğun çoklu depo ayrıştırma işlemini düşük gecikmeli uç sorgu sunumundan iki durumsuz düzlemle ayırır:

1. **Geçici Go 1.23 İndeksleme Düzlemi (`indexer/`):** Harici Go bağımlılığı yoktur. `.go` (`go/parser` + `go/ast`), `.ts`/`.tsx`, `.proto` ve `.sol` dosyalarını eşzamanlı tarar, deterministik SHA-256 sembol kimlikleri (`sym_<16-hex>`) üretir, depolar arası sözleşmeleri 4 öncelik katmanında (gRPC/Proto, Solidity/ABI, REST/OpenAPI, SDK dışa aktarımları) bağlar, bellek içi PR etki yarıçapı katmanını (`ComputeEphemeralOverlayWithPeers`) çalıştırır ve `repo-topology` verisinden `ArchitectureGraphV2` (`2.0.0`) çıktısı üretir.
2. **Özel Uç RPC Düzlemi (`gateway/`):** `metarang-code-graph` Worker'ı `workers_dev = false` olarak yapılandırılır (doğrudan herkese açık HTTP erişimi `403` döner) ve `CodeGraphRPC` (`WorkerEntrypoint`) sınıfını Cloudflare Service Bindings üzerinden `ai-mcp-server` hizmetine sunar. Sınırlı D1 özyinelemeli CTE sorguları (varsayılan `2`, üst sınır `4` atlama, en fazla `40` düğüm) ve FTS5 BM25 araması `CODE_GRAPH_DB` üzerinde çalışır; `contextGovernor.ts`, `CODE_GRAPH_KV` ve `BaleRouterRPC` tarafından yönetilir.

### Sistem Mimarisi Akış Diyagramı

```mermaid
flowchart LR
  subgraph SRC["Çoklu Depo Kaynakları"]
    REPOS["41 Aktif Açık Depo\n(Go · TS · Proto · Sol)"]
    TOPO["repo-topology\n(repos.json · edges.json)"]
    DNA["metarang.dna.json\n(atomic_lock_peers)"]
  end

  subgraph IDX["Go 1.23 İndeksleyici (GitHub Actions)"]
    SCAN["scanner.go\nScanRepositoryConcurrent"]
    LINK["pipeline.go\nRunCrossRepoPipeline"]
    OVER["pr_blast_radius.go\nComputeEphemeralOverlay"]
    EXP["taskhub_graph.go\nBuildGraphFromTopologyDir"]
  end

  subgraph EDGE["Cloudflare Worker (metarang-code-graph)"]
    D1[("D1 SQLite + FTS5\nrepos · files · symbols · edges\nsymbols_fts · repo_topology_edges")]
    KV[("KV Alanı\nEtki Önbelleği ve Hız Sınırı")]
    RPC["CodeGraphRPC\n(WorkerEntrypoint)"]
    GOV["contextGovernor.ts\nSınırlar ve SlicedSymbol"]
  end

  subgraph CONS["Ekosistem Tüketicileri"]
    MCP["ai-mcp-server\n(/mcp ve /mcp/dev)"]
    HUB["task-hub\n(3B ArchitectureGraphV2)"]
    BALE["github-bale-router\n(BaleRouterRPC)"]
    CI["ci-actions@v2\n(PR Kapısı)"]
  end

  REPOS --> SCAN --> LINK --> OVER --> CI
  DNA --> OVER
  TOPO --> EXP --> HUB
  LINK -. "Planlanan D1 Toplu SQL (MR-CG-04)" .-> D1
  D1 <--> RPC
  KV <--> RPC
  RPC <--> GOV
  MCP <-->|"Service Binding"| RPC
  RPC -->|"notifyRepo"| BALE
  RPC -->|"exportTaskHubArchitectureGraph"| HUB
```

### Çalışma Zamanı RPC ve Geçici PR Uyarı Sıra Diyagramı

```mermaid
sequenceDiagram
  autonumber
  participant Agent as ai-mcp-server / Yapay Zekâ Ajanı
  participant RPC as CodeGraphRPC (index.ts)
  participant KV as checkRateLimit / Önbellek (KV)
  participant D1 as d1Queries.ts (D1 SQLite)
  participant Gov as contextGovernor.ts
  participant Bale as BaleRouterRPC

  Agent->>RPC: getBlastRadius(repo, symbolOrFile, maxHops, caller)
  RPC->>KV: checkRateLimit(env, caller.subject, caller.tier)
  alt Hız sınırı aşıldı
    KV-->>RPC: { allowed: false, limit }
    RPC-->>Agent: { ok: false, error: "RATE_LIMIT_EXCEEDED" }
  else İzin verildi
    RPC->>KV: get("cg:blast:...")
    alt Önbellek isabeti
      KV-->>RPC: önbellekteki JSON
      RPC-->>Agent: { ok: true, cached: true, data }
    else Önbellek ıskası
      RPC->>D1: getBlastRadius(CODE_GRAPH_DB, repo, symbolOrFile, maxHops)
      D1->>Gov: enforceContextLimits(requestedHops, 2, 4, 40)
      D1->>D1: symbols + files + edges üzerinde özyinelemeli CTE
      D1->>Gov: sliceSymbolRow(row) (240 karakter sınırı)
      D1-->>RPC: { seed, hops, truncated, impacted_repos, nodes }
      RPC->>KV: put(cacheKey, JSON, ttl=300s)
      RPC-->>Agent: { ok: true, cached: false, data }
    end
  end
  Agent->>RPC: POST /internal/alert-test (veya kritik hata kancası)
  RPC->>Bale: notifyBaleCritical -> notifyRepo("code-graph", msg)
  Bale-->>RPC: { ok: true, repo, chat_id }
```

---

## 3. Kod Tabanı Anatomisi ve Eksiksiz Dışa Aktarılan Semboller Tablosu (Tüm 51 Sembol)

Dizin yapısı: `indexer/` (Go 1.23 AST tarayıcısı, 4 katmanlı bağlayıcı, PR katmanı, topoloji dışa aktarıcısı), `gateway/` (Cloudflare Worker RPC ağ geçidi, D1 geçişleri, Vitest testleri), `.github/workflows/` (5 CI/CD iş akışı) ve `docs/` (görev paketleri ve teslim belgeleri). `code-graph/snapshots/repos/code-graph.symbols.json` (`819c3c1ae5a56a0af420f0f1dc61c61dd6a4d7c5`) içindeki **51** sembolün tamamı:

| # | Konum | Sembol | Tür | Görev |
| :-: | :--- | :--- | :--- | :--- |
| 1 | `.github/workflows/deploy-worker.yml:1` | `Deploy Cloudflare Worker & D1 Migrations` | `workflow` | Test eder, D1 geçişlerini uygular ve `gateway/` dağıtır |
| 2 | `.github/workflows/incremental-index.yml:1` | `Incremental Code-Graph Indexer` | `workflow` | Açık depo doğrulaması (App `6097802`) + artımlı Go indeksleyici |
| 3 | `.github/workflows/metarang-core.yml:1` | `MetaRang Unified Governance & CI` | `workflow` | Yeniden kullanılabilir `ci-actions@v2` kapılarını çağırır |
| 4 | `.github/workflows/nightly-self-heal.yml:1` | `Nightly Self-Healing Graph Sync` | `workflow` | Günlük `02:00 UTC` graf dışa aktarım kontrolü |
| 5 | `.github/workflows/pr-blast-radius-gate.yml:1` | `Code-Graph CI & Ephemeral PR Blast-Radius Gate` | `workflow` | Go race testleri, `pr-overlay` ve ağ geçidi CI |
| 6 | `gateway/src/graph/contextGovernor.ts:1` | `ContextLimits` | `interface` | `{ hops, maxNodes }` gezinme sınırı sözleşmesi |
| 7 | `gateway/src/graph/contextGovernor.ts:6` | `enforceContextLimits` | `function` | Atlamaları `1..4` aralığına (varsayılan `2`) sabitler |
| 8 | `gateway/src/graph/contextGovernor.ts:20` | `SlicedSymbol` | `interface` | LLM bağlam penceresi için kompakt sembol DTO'su |
| 9 | `gateway/src/graph/contextGovernor.ts:30` | `sliceSymbolRow` | `function` | D1 satırını 240 karakterlik docstring sınırıyla eşler |
| 10 | `gateway/src/graph/d1Queries.ts:4` | `getBlastRadius` | `function` | Etkilenen depoları hesaplayan ters CTE |
| 11 | `gateway/src/graph/d1Queries.ts:64` | `traceCallChain` | `function` | Giden çağrı zincirini izleyen ileri CTE |
| 12 | `gateway/src/graph/d1Queries.ts:116` | `findSymbolReferences` | `function` | Doğrudan gelen sembol referansları (`LIMIT 40`) |
| 13 | `gateway/src/graph/d1Queries.ts:136` | `searchSymbolsFTS5` | `function` | FTS5 BM25 tam metin araması (`LIMIT 25`) |
| 14 | `gateway/src/graph/d1Queries.ts:171` | `getRepoTopologyImpact` | `function` | `repo_topology_edges` üzerinde özyinelemeli CTE |
| 15 | `gateway/src/graph/d1Queries.ts:217` | `exportArchitectureGraph` | `function` | D1'den `ArchitectureGraphV2` (`2.0.0`) üretir |
| 16 | `gateway/src/index.ts:18` | `CodeGraphRPC` | `class` | `WorkerEntrypoint<Env>` (tüm 8 RPC yöntemi) |
| 17 | `gateway/src/index.ts:84` | `CodeGraphRPC.exportArchitectureGraph` | `rpc_method` | `ArchitectureGraphV2` JSON dışa aktarır |
| 18 | `gateway/src/index.ts:91` | `CodeGraphRPC.exportTaskHubArchitectureGraph` | `rpc_method` | `task-hub` 3B görüntüleyici dışa aktarım takma adı |
| 19 | `gateway/src/index.ts:96` | `CodeGraphRPC.invalidateRepoCache` | `rpc_method` | `cg:blast:<repo>:` önekli KV anahtarlarını siler |
| 20 | `gateway/src/index.ts:105` | `CodeGraphRPC.fetch` | `rpc_method` | `/health`, `/internal/alert-test` ve `403` HTTP işleyicisi |
| 21 | `gateway/src/middleware/rateLimiter.ts:3` | `checkRateLimit` | `function` | 1 dakikalık KV kova hız sınırlayıcı |
| 22 | `gateway/src/middleware/telemetry.ts:3` | `logStructured` | `function` | Yapılandırılmış JSON günlükçüsü (`metarang-code-graph`) |
| 23 | `gateway/src/middleware/telemetry.ts:19` | `notifyBaleCritical` | `function` | `BALE_ROUTER.notifyRepo(...)` çağrısı yapar |
| 24 | `gateway/src/types/env.ts:1` | `BaleRouterRPC` | `interface` | Bale uyarıları için Service Binding sözleşmesi |
| 25 | `gateway/src/types/env.ts:9` | `Env` | `interface` | Worker D1/KV/AI/Service bağlamaları ve değişkenler |
| 26 | `gateway/src/types/env.ts:24` | `CallerTier` | `type` | `"public" \| "internal"` çağırıcı katmanı |
| 27 | `gateway/src/types/env.ts:26` | `ArchitectureGraphV2` | `interface` | `schema_version: "2.0.0"` organizasyon graf sözleşmesi |
| 28 | `indexer/cmd/codegraph-indexer/main.go:17` | `dnaGuardDoc` | `struct` | DNA JSON içinden `atomic_lock_peers` ayrıştırır |
| 29 | `indexer/cmd/codegraph-indexer/main.go:23` | `defaultSeedGraph` | `function` | 6 düğüm / 4 kenarlık yedek başlangıç grafı |
| 30 | `indexer/cmd/codegraph-indexer/main.go:41` | `main` | `function` | CLI yönlendiricisi (`export`, `incremental`, `full`, `pr-overlay`) |
| 31 | `indexer/internal/exporter/taskhub_graph.go:14` | `topologyRepoEntry` | `struct` | `repos.json` depo giriş modeli |
| 32 | `indexer/internal/exporter/taskhub_graph.go:22` | `topologyReposWrapper` | `struct` | `{ repositories: [...] }` yedek sarmalayıcı |
| 33 | `indexer/internal/exporter/taskhub_graph.go:26` | `topologyEdgeEntry` | `struct` | `edges.json` kenar giriş modeli |
| 34 | `indexer/internal/exporter/taskhub_graph.go:33` | `topologyEdgesDoc` | `struct` | Kök `{ edges: [...] }` belgesi |
| 35 | `indexer/internal/exporter/taskhub_graph.go:38` | `MapDomainLayerToGraphLayer` | `function` | Katmanları `core/edge/external/repos` değerlerine eşler |
| 36 | `indexer/internal/exporter/taskhub_graph.go:59` | `MapRelationToCycle` | `function` | İlişkileri `i18n/ci/ai-qa/task/runtime` döngülerine eşler |
| 37 | `indexer/internal/exporter/taskhub_graph.go:75` | `formatLabel` | `function` | Depo adını başlık biçimli etikete dönüştürür |
| 38 | `indexer/internal/exporter/taskhub_graph.go:89` | `BuildGraphFromTopologyDir` | `function` | Topoloji grafını yükler, tekilleştirir ve sıralar |
| 39 | `indexer/internal/exporter/taskhub_graph.go:172` | `WriteArchitectureGraphV2` | `function` | `ArchitectureGraphV2` JSON dosyasını `0600` izniyle yazar |
| 40 | `indexer/internal/linker/pipeline.go:14` | `RunCrossRepoPipeline` | `function` | 4 katmanlı depolar arası sembol bağlayıcı |
| 41 | `indexer/internal/model/graph.go:4` | `RepoNode` | `struct` | `task-hub` v2.0.0 düğüm yapısı |
| 42 | `indexer/internal/model/graph.go:13` | `RepoEdge` | `struct` | `task-hub` v2.0.0 kenar yapısı |
| 43 | `indexer/internal/model/graph.go:20` | `ArchitectureGraphV2` | `struct` | Üst düzey Go dışa aktarım belgesi |
| 44 | `indexer/internal/model/graph.go:27` | `Symbol` | `struct` | İndekslenmiş AST/sözleşme sembol modeli |
| 45 | `indexer/internal/model/graph.go:41` | `Edge` | `struct` | Yönlü sembol/depo kenarı (`Tier 1..4`) |
| 46 | `indexer/internal/overlay/pr_blast_radius.go:11` | `PRImpactReport` | `struct` | Geçici PR etki yarıçapı raporu DTO'su |
| 47 | `indexer/internal/overlay/pr_blast_radius.go:24` | `ComputeEphemeralOverlay` | `function` | `ComputeEphemeralOverlayWithPeers` (`L29`) sarmalayıcısı |
| 48 | `indexer/internal/scanner/scanner.go:28` | `makeSymbolID` | `function` | Deterministik SHA-256 `sym_<16-hex>` kimliği |
| 49 | `indexer/internal/scanner/scanner.go:34` | `ScanRepositoryConcurrent` | `function` | Eşzamanlı çok dilli AST/regex tarayıcı |
| 50 | `indexer/internal/scanner/scanner.go:105` | `extractFileSymbols` | `function` | `.go` dosyalarını AST'ye, `.proto/.sol/.ts` dosyalarını regex'e yönlendirir |
| 51 | `indexer/internal/scanner/scanner.go:189` | `parseGoAST` | `function` | Yerel `go/ast` `func`/`type` çıkarıcısı |

---

## 4. `CodeGraphRPC` ve D1 Şema Doğrulama Matrisi ile Kullanım Örnekleri

### 4.1 `CodeGraphRPC` ve HTTP Yüzey Matrisi

| Yöntem / Rota | İmza / Davranış | Hız Sınırı / Önbellek | Adli Doğrulama Notları |
| :--- | :--- | :---: | :--- |
| `getBlastRadius` | `(repo, symbolOrFile, maxHops?, caller?)` | Evet / 300sn KV | Ters CTE (`1..4` atlama, `40` düğüm); `ai-mcp-server` ile `caller` sapması |
| `traceCallChain` | `(symbol, depth?, caller?)` | Evet / Hayır | İleri `UNION ALL` CTE; döngü koruması yok (`SEC-CG-03`) |
| `findSymbolReferences` | `(symbol, caller?)` | Evet / Hayır | Gelen referans birleştirme (`LIMIT 40`) |
| `searchSymbols` | `(query, repo?, caller?)` | Evet / Hayır | FTS5 BM25 (`LIMIT 25`); tırnaksız `-`/`.`/operatörler (`SEC-CG-03`) |
| `getRepoTopologyImpact` | `(repo, maxHops?, caller?)` | Evet / Hayır | `d1Queries.ts:180` sabit `maxNodes=39` nedeniyle depo `audit-engine` (`REPO-040`) kesilir |
| `exportArchitectureGraph` | `(format: "json" = "json")` | **Hayır / Hayır** | `ArchitectureGraphV2` (`2.0.0`) döner; hız sınırsız (`SEC-CG-04`) |
| `exportTaskHubArchitectureGraph` | `()` | **Hayır / Hayır** | `exportArchitectureGraph("json")` yönlendirmesi |
| `invalidateRepoCache` | `(repoName: string)` | **Hayır / Değiştirici** | `cg:blast:<repoName>:*` siler; kimlik doğrulamasız (`SEC-CG-04`) |
| `ANY /health` · `POST /internal/alert-test` · `default` | Sağlık JSON · Bale ping · `403` | Hayır | `/internal/alert-test` herhangi bir `Fetcher` üzerinden kimlik doğrulamasız (`SEC-CG-04`) |

> **Doğrulanmış Depolar Arası Sapma:** `ai-mcp-server`, `metarang-code-graph-gateway` servis adını bekler (`wrangler.toml:1` içindeki `metarang-code-graph` yerine), 3 kaymış RPC imzası ve `{ subject, tier }` uyumsuzluğu vardır; `wrangler.toml:14,20` satırları yapılandırılmamış yer tutucu kimlikler içerir; `main.go` içinde D1 SQL yazıcısı yoktur (`incremental-index.yml` ve `nightly-self-heal.yml` kalıcı kayıt yapmaz).

### 4.2 Cloudflare D1 SQLite ve FTS5 Geçişleri

- **`0001_initial_graph.sql`:** `repos` (`is_public = 1` kısıtı), `files`, `symbols`, `edges`, `symbols_fts` (`porter unicode61`) sanal tablosu, 5 B-tree dizini ve `trg_symbols_ai`, `trg_symbols_ad`, `trg_symbols_au` tetikleyicilerini oluşturur.
- **`0002_repo_topology_federation.sql`:** `repos` tablosuna `domain_layer`, `science_branch`, `ci_profile`, `migration_status` sütunlarını ekler ve `repo_topology_edges` tablosunu (8 döngü, 3 dizin) oluşturur.

### 4.3 Go CLI ve TypeScript `CodeGraphRPC` Kullanım Parçacıkları

```bash
# repo-topology kaynağından ArchitectureGraphV2 (v2.0.0) dışa aktarımı
cd indexer && go run ./cmd/codegraph-indexer --mode=export --topology-dir=../../repo-topology/topology --out=../architecture-graph.json

# Artımlı AST taraması (JSON çıktısı)
go run ./cmd/codegraph-indexer --mode=incremental --repo=code-graph --root=.. --out=../code-graph.index.json

# Bellek içi geçici PR etki yarıçapı katmanı (sıfır D1 yazımı)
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

## 5. Kesin Kurulum, Eşitleme, Derleme ve Test Komutları

```bash
# Go 1.23 AST İndeksleyici — vet, yarış algılayıcılı testler ve derleme
cd indexer && go vet ./... && go test -v -race ./... && go build -o ../codegraph-indexer ./cmd/codegraph-indexer

# Cloudflare Worker Ağ Geçidi — deterministik kurulum, tip kontrolü ve Vitest
cd ../gateway && npm ci && npm run typecheck && npm test

# Yerel D1 geçişleri ve Wrangler geliştirme sunucusu
npx wrangler d1 migrations apply metarang-code-graph-db --local && npm run dev
```

**Test Paketi (`6` dosya · `7` test · `245` LOC):** `scanner_test.go`, `pipeline_test.go`, `pr_blast_radius_test.go`, `taskhub_graph_test.go` (Go `testing`) ile `gateway/tests/contextGovernor.test.ts` ve `gateway/tests/topologyFederation.test.ts` (`vitest 3.1.1`).

---

## 6. Ortam ve Çalışma Zamanı Yapılandırma Matrisi

| Anahtar / Bayrak | Konum ve Varsayılan | Amaç ve Denetim Durumu |
| :--- | :--- | :--- |
| `name` / `workers_dev` | `wrangler.toml:1,8` · `metarang-code-graph` / `false` | Özel Worker adı; herkese açık `*.workers.dev` erişimini engeller |
| `CODE_GRAPH_DB` | `wrangler.toml:11-15` · `metarang-code-graph-db` | D1 SQLite + FTS5 veritabanı (`:14` yer tutucu `REPLACE_WITH_D1_DATABASE_ID`) |
| `CODE_GRAPH_KV` | `wrangler.toml:18-20` · KV bağlaması | Etki önbelleği ve hız sınırları (`:20` yer tutucu `REPLACE_WITH_KV_NAMESPACE_ID`) |
| `AI` / `BALE_ROUTER` | `wrangler.toml:23-30` · Workers AI / `BaleRouterRPC` | İsteğe bağlı 10 bin nöron/gün; `metarang-github-bale-router` uyarıları |
| `ORGANIZATION` / `SCHEMA_VERSION` | `[vars]` · `"WORLD-OF-METARANG"` / `"2.0.0"` | Kuruluş ad alanı ve `ArchitectureGraphV2` şema sürümü |
| `DEFAULT_MAX_HOPS` / `HARD_MAX_HOPS` / `MAX_NODES_PER_QUERY` | `[vars]` · `"2"` / `"4"` / `"40"` | Bağlam yöneticisi gezinme ve düğüm sınırları |
| `PUBLIC_RATE_LIMIT_PER_MIN` / `INTERNAL_RATE_LIMIT_PER_MIN` / `CACHE_TTL_SECONDS` | `[vars]` · `"30"` / `"300"` / `"300"` | Katmanlı dakikalık hız limitleri ve `cg:blast:*` KV TTL |
| `--mode`, `--repo`, `--root`, `--changed-files`, `--dna`, `--topology-dir`, `--out` | `main.go:42-48` · varsayılan `export`, `code-graph`, `.` | Go CLI modu, tarama kökü, PR farkı, DNA ve topoloji yolları |
| `GOVERNANCE_APP_ID` / `GOVERNANCE_APP_PRIVATE_KEY` | CI değişkenleri/sırları · varsayılan `6097802` | `incremental-index.yml` içinde kısa ömürlü GitHub App belirteci üretir |
| `CLOUDFLARE_API_TOKEN` / `CLOUDFLARE_ACCOUNT_ID` / `GEMINI_API_KEY` | GitHub Secrets | Uzak D1/Worker dağıtımı (`deploy-worker.yml`) ve `ci-actions@v2` yapay zekâ kapıları |

---

## 7. `ci-actions@v2` Dörtlü Zorunlu Kalite Kapısı ve Aktif Adli Denetim Bulguları

`.github/workflows/metarang-core.yml`, `pr-blast-radius-gate.yml` ile birlikte **`ci-actions@v2` Dörtlü Zorunlu Kalite Kapısı** (`governance`, `auto-ci`, `security-gate`, `ai-spec-gate`) akışını çalıştırır. Değişmez kurallar tüm üçüncü taraf aksiyonlarda 40 karakterli Commit SHA sabitlemesi, katı `LF` satır sonu, `SHA-256` özetleri, sıralı yapay zekâ kuyruklaması (`ai-spec-gate.needs: [governance, security-gate]`) ve sıfır satır içi SAST/gizli tarayıcı atlama yönergesi gerektirir.

| Bulgu Kimliği | Önem | Tam Konum | Doğrulanmış Adli Kanıt (`819c3c1ae5a56a0af420f0f1dc61c61dd6a4d7c5`) |
| :--- | :---: | :--- | :--- |
| `SEC-CG-01` | **CRITICAL** | `gateway/src/middleware/rateLimiter.ts:9-24` | Atomik olmayan KV oku-değiştir-yaz eşzamanlı atlamaya izin verir, `NaN` sınırlarında açık kalır (`NaN >= limit` `false` döner) ve `try/catch` olmadan 300 istek/dk hızda 4 dakikadan kısa sürede Free Tier `1,000` günlük KV yazma kotasını tüketir. |
| `SEC-CG-02` | **CRITICAL** | `.github/workflows/metarang-core.yml:37,55` ve `deploy-worker.yml:27` | `${ secrets.GEMINI_API_KEY }` (`:55`) eksik çift süslü parantez nedeniyle ham metin geçirir; `:37` `ai-spec-gate.needs` içinden `security-gate` değerini çıkarır; `deploy-worker.yml:27` adım `if:` içinde geçersiz `secrets.*` kullanır ve `permissions:` tanımlamaz. |
| `SEC-CG-03` | **HIGH** | `gateway/src/graph/d1Queries.ts:24,27-34,82-89,141,183-192` | FTS5 `MATCH` `-`, `.`, `AND/OR/NOT/NEAR` ifadelerini korur (`code-graph` sorgusu `code NOT graph` olarak çalışır, noktalar `SQLITE_ERROR` üretir); kaçırılmamış `LIKE` jokerleri (`:24`); 3 `UNION ALL` CTE döngü korumasızdır ($O(d^4)$ patlama). |
| `SEC-CG-04` | **HIGH** | `gateway/src/index.ts:19-101,115-118` ve `contextGovernor.ts:12-41` | Kimlik doğrulamasız `POST /internal/alert-test` Bale spamına yol açar; sınırsız `invalidateRepoCache` ve `exportArchitectureGraph`; `Number.isNaN` dizge atlamalarda `hops: NaN` üretir; temizlenmemiş belge dizeleri dolaylı istem enjeksiyonuna açıktır. |
| `SEC-CG-05` | **HIGH** | `indexer/internal/scanner/scanner.go:39-58,107-121,189-209` | Depo kökü dışındaki sembolik bağlantıları izler, 2 MiB kontrolünden önce dosyanın tamamını okur (`.go` için sınırı tamamen atlar), `strings.Count` ile $O(M \cdot L)$ satır sayımı yapar ve bayt dilimlemesi (`doc[:200]`) UTF-8 Farsça/CJK metinleri bozar. |
| `SEC-CG-06` | **HIGH** | `indexer/` (12 dosya) ve `incremental-index.yml:38-41,52` | 12 satır içi `gosec` `G304` bastırma notasyonu `ci-actions` sıfır istisna ilkesini ihlal eder; doğrulanmamış `TARGET_REPO` `gh api` yoluna eklenir; var olmayan `indexer/go.sum` dosyasına referans verilir. |
| `PERF-CG-01` | **HIGH** | `gateway/migrations/0001_initial_graph.sql:64-87` | `symbols_fts` içinde `symbol_id UNINDEXED` işaretlendiğinden `trg_symbols_ad`/`au` tetikleyicileri her değişiklikte tam FTS5 tablo taraması yapar; `symbols(qualified_name)`, `symbols(file_id)` ve `files(path)` dizinleri eksiktir. |
| `PERF-CG-02` | **MEDIUM** | `pr_blast_radius.go:74-96` ve `main.go:111-113` | `pr-overlay` yalnızca yerel depoyu tarar (`0` depolar arası kenar), her adımda üst `maxHops` sınırı olmadan `baseEdges` üzerinde doğrusal tarama yapar; CI iş akışları çıktıları D1'e yazmaz. |
| `DEBT-CG-01` | **MEDIUM** | `gateway/package.json:13-14` ve `gateway/tests/` | Kullanılmayan `@modelcontextprotocol/sdk` ve `zod` bağımlılıkları; `index.ts`, `rateLimiter.ts`, `telemetry.ts`, `sliceSymbolRow`, `d1Queries.ts` içindeki 4/6 işlev ve `main.go` üzerinde `%0` test kapsamı; 39 depo sınırı `REPO-040` deposunu dışlar. |

---

## 8. `task-hub` Önce-Görev İş Akışı, Yol Haritası (`MR-CG-01`..`05`), XP Katkı Defteri ve 5 Yönetişim Kasası

`main` dalına doğrudan commit yasaktır. Her değişiklik **`WORLD-OF-METARANG/task-hub`** Önce-Görev iş akışını izler: (1) dalı göndermeden **önce** depo alt görevini oluşturun, atayın ve üst `task-hub` Epik kaydına bağlayın; (2) `git commit -s` (DCO) ile imzalayın ve `Task-UID`, **Zaman Tüneli Tekli Oturum Açma (SSO)** doğrulamalı `Citizen-ID` ve `Closes WORLD-OF-METARANG/code-graph#<issue>` alanlarını belirtin; (3) iki dilli `docs/tasks/<TASK-UID>/README.md` teslim belgesini ekleyin. Birleştirilen PR'lar uzman KPI'larını otomatik olarak **XP Katkı Defteri ve Uluslararası Özgeçmiş** sistemine işler.

### Önceliklendirilmiş İyileştirme Yol Haritası (`WORLD-OF-METARANG/task-hub`)

| Görev UID | Öncelik | Girişim | Kabul Kriterleri |
| :--- | :---: | :--- | :--- |
| `MR-CG-01` | **P0** | `CodeGraphRPC` Sözleşmesini Hizala ve `/internal/alert-test` Uç Noktasını Kilitle | Worker adını (`metarang-code-graph`), RPC imzalarını ve `{ subject, tier }` `zod` doğrulamasını birleştir; `/internal/alert-test` ve `invalidateRepoCache` erişimini sınırla/kaldır; `Number.isFinite` kullan. |
| `MR-CG-02` | **P0** | KV Hız Sınırlayıcıyı Değiştir ve FTS5/CTE Katmanını Sertleştir | `[[ratelimits]]` / Durable Object yapısına geç; FTS5 belirteçlerini tırnakla; `LIKE` karakterlerini kaçır; 3 CTE'nin tümüne döngü koruması ekle; `SlicedSymbol` alanlarını sınırla ve temizle. |
| `MR-CG-03` | **P1** | 5 CI İş Akışını Onar ve 12 `G304` Notasyonunu Kaldır | `${{ secrets.GEMINI_API_KEY }}`, `ai-spec-gate.needs`, `deploy-worker.yml:27`, `TARGET_REPO` doğrulaması, `$GH_BASE_REF` tırnaklaması ve kök dizin sınırlama kontrollerini uygula. |
| `MR-CG-04` | **P1** | Go Tarayıcısını Sertleştir, Harici İçerikli FTS5 ve Gerçek D1 Eşitlemesi Ekle | Sembolik bağlantıları reddet, okuma öncesi `os.Stat` sınırları, $O(N)$ satır dizinleme, rune güvenli UTF-8 dilimleme, `0003` geçişi, 40+ depo sınırı ve D1 toplu SQL yazımı. |
| `MR-CG-05` | **P2** | Gerçek SQLite/Miniflare Ağ Geçidi ve İndeksleyici Test Paketi | Tüm `CodeGraphRPC` yöntemleri, FTS5 uç sorguları, döngüsel CTE'ler, `sliceSymbolRow`, hız sınırlayıcı hataları ve CLI/tarayıcı negatif senaryolarını kapsa. |

### Eşzamanlı 5 Yönetişim Kasası (`AUDIT-v2026.12.19-R3`)

| Kasa | Yönetişim Deposu | Resmi Yapıt Yolu |
| :---: | :--- | :--- |
| **1** | [`WORLD-OF-METARANG/audit-engine`](https://github.com/WORLD-OF-METARANG/audit-engine) | `catalog/ai-mcp-graph/code-graph/FORENSIC_DOSSIER.md` ve `technical-analysis.json` |
| **2** | [`WORLD-OF-METARANG/code-graph`](https://github.com/WORLD-OF-METARANG/code-graph) | `snapshots/repos/code-graph.symbols.json` (zeka ağı dalında) |
| **3** | [`WORLD-OF-METARANG/repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) | `topology/agents-guides/code-graph.GEMINI.md` (`./GEMINI.md` yansıması) |
| **4** | [`WORLD-OF-METARANG/executive-specs`](https://github.com/WORLD-OF-METARANG/executive-specs) | `architecture/dossiers/ai-mcp-graph/code-graph-charter.md` |
| **5** | [`WORLD-OF-METARANG/metarang-media`](https://github.com/WORLD-OF-METARANG/metarang-media) | `geo-dossiers/code-graph.md` ve `llms.txt` |

</div>

---

<!-- METARANG-GOV-GRAPH:START -->
## Canlı Yönetişim, Çapraz Depo Topolojisi ve Master Sheet Grafiği

![GOV-STAGE-11](https://img.shields.io/badge/Governance-PR_%E2%86%92_main_(ci--actions%40v2)-10b981)

- **Resmî Rol ve Mimari Katman:** `code-graph` · `edge` / `ai-codebase-intelligence` (`ci_profile: go-cloudflare-d1`) — Go AST symbol indexer & Cloudflare D1 FTS5 polyrepo code intelligence gateway | نمایه‌ساز AST با Go و درگاه هوش کدنویسی D1/FTS5 در کل مخازن متارنگ
- **GOV-STAGE-11 Teslimat Hattı:** Standart yönetişim kapılı `PR -> main` (`dokploy_stage_enabled: false`)
- **Yönetişim Kontrol Düzlemi Depoları:** [`.github`](https://github.com/WORLD-OF-METARANG/.github) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`executive-specs`](https://github.com/WORLD-OF-METARANG/executive-specs) · [`repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) · [`code-graph`](https://github.com/WORLD-OF-METARANG/code-graph) · [`audit-engine`](https://github.com/WORLD-OF-METARANG/audit-engine) · [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`github-bale-router`](https://github.com/WORLD-OF-METARANG/github-bale-router) · [`core-algorithms`](https://github.com/WORLD-OF-METARANG/core-algorithms) · [Yaşayan Anayasa `v2.3.0`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/constitution/governance-constitution.json)
- **Üst Akış Sağlayıcılar:** [`github-bale-router`](https://github.com/WORLD-OF-METARANG/github-bale-router) · [`repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub)
- **Alt Akış Tüketiciler (`LOCKSTEP` Eşleri):** [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`multiverse-foundation`](https://github.com/WORLD-OF-METARANG/multiverse-foundation) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub)
- **Kataloglanmış Çekirdek Algoritmalar (`GOV-ALGO-10`):** [`ALG-AI-01`](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/indexer/internal/linker/pipeline.go#L14-L93) (RunCrossRepoPipeline) · [`ALG-AI-02`](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/gateway/src/graph/d1Queries.ts#L4-L62) (getBlastRadius) · [Merkezî Kayıt Defteri](https://github.com/WORLD-OF-METARANG/core-algorithms/blob/main/catalog/algorithms-registry.json)
- **Canlı 10 Sekmeli Master Google Sheet (Herkese Açık Yorumcu Bağlantıları):** [1. `Discussions_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1003#gid=1003) · [2. `Repo_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=0#gid=0) · [3. `Issues_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1002#gid=1002) · [4. `Dashboard_Summary`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1001#gid=1001) · [5. `Repo_Readmes_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=656180027#gid=656180027) · [6. `Org_Audit_Snapshots`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1005#gid=1005) · [7. `Contributors_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=483767247#gid=483767247) · [8. `Forensic_Bugs_Tracker`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=491700838#gid=491700838) · [9. `Historical_Tasks_Catalog`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=25717900#gid=25717900) · [10. `Core_Algorithms_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1804485187#gid=1804485187)
<!-- METARANG-GOV-GRAPH:END -->
