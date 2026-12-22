<!-- METARANG-7LANG-HEADER-START -->
<!-- METARANG-DOC-REV: 2026-12-20T20:34:06Z | 695573dbb0a5 -->
<div dir="ltr" lang="ru-RU" itemscope itemtype="https://schema.org/SoftwareSourceCode">
  <meta itemprop="name" content="WORLD-OF-METARANG / code-graph" />
  <meta itemprop="codeRepository" content="https://github.com/WORLD-OF-METARANG/code-graph" />
  <meta itemprop="programmingLanguage" content="Go, TypeScript, SQLite D1, FTS5" />
  <meta itemprop="license" content="https://www.gnu.org/licenses/agpl-3.0" />
  <meta itemprop="version" content="AUDIT-v2026.12.19-R3" />
  <meta itemprop="inLanguage" content="ru-RU" />

![Audit Version](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-audit-version.svg) ![Org Repo Readiness](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-stability.svg) ![8 Operational Flows](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-operational-flows.svg)

**Официальные языки (7/7):** [English](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/README.md) · [فارسی](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.fa.md) · [العربية](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.ar.md) · [Русский](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.ru.md) · [简体中文](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.zh.md) · [Türkçe](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.tr.md) · [日本語](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/docs/i18n/README.ja.md)

> **Архитектурная роль (`ai-mcp-graph` · `REPO-009`):** Многорепозиторный индексатор AST-символов, движок расчёта радиуса поражения (Blast Radius) между репозиториями, экспортёр 3D-графа архитектуры `task-hub` (`ArchitectureGraphV2`) и приватный пограничный RPC-шлюз на базе Cloudflare D1/FTS5 (`CodeGraphRPC`) для экосистемы из активных репозиториев (41 через `repo-registry.json`) **Метавселенная Метаранг** (`WORLD-OF-METARANG`).
<!-- METARANG-7LANG-HEADER-END -->

# WORLD-OF-METARANG / `code-graph` (`REPO-009`)

Официальный бессерверный **многорепозиторный граф знаний кодовой базы, движок эфемерного анализа радиуса поражения PR и пограничный RPC-сервис** (`metarang-code-graph`) для открытой экосистемы из активных репозиториев (41 через `repo-registry.json`) **Метавселенная Метаранг** (`GNU AGPL-3.0-only`), спроектированный для автономных ИИ-агентов, безопасного рефакторинга до слияния и масштаба **`100M+`** одновременных пользователей на базе Cloudflare Workers Free Tier и GitHub Actions.

---

## 1. Архитектурная роль и 4D-таксономия управления

`WORLD-OF-METARANG/code-graph` (`REPO-009`) объединяет параллельный сканер AST и контрактов на **Go 1.23** без внешних зависимостей (`indexer/`) с **TypeScript-воркером Cloudflare** (`gateway/`, имя сервиса `metarang-code-graph`), обслуживающим рекурсивные CTE в **D1 SQLite**, полнотекстовый поиск **FTS5 BM25**, кэширование и ограничение частоты в **KV**, опциональный **Workers AI** и приватные **Service Bindings** (`CodeGraphRPC` и `BaleRouterRPC`). Все показатели ниже верифицированы напрямую по базовому коммиту `819c3c1ae5a56a0af420f0f1dc61c61dd6a4d7c5` (`AUDIT-v2026.12.19-R3`).

| Измерение управления | Верифицированное значение | Источник подтверждения |
| :--- | :--- | :--- |
| **ID и слаг репозитория** | `REPO-009` · `WORLD-OF-METARANG/code-graph` | `audit-engine/catalog/index-40-repos.json` |
| **Научная ветвь** | `ai-mcp-graph` (`stage3-ai-mcp`, группа DNA: `Edge Nervous System`) | `technical-analysis.json` (`2.3.0`) |
| **Плоскость выполнения** | `Edge-Worker` (`cloudflare-edge-worker`) + Go CLI в GitHub Actions | `gateway/wrangler.toml`, `metarang.dna.json` |
| **Критичность и готовность** | `Tier-1-Mission-Critical` · **`81%`** (`AUDIT-v2026.12.19-R3`) | `FORENSIC_DOSSIER.md` |
| **Базовый SHA коммита** | `819c3c1ae5a56a0af420f0f1dc61c61dd6a4d7c5` (`origin/main`) | `git rev-parse origin/main` |
| **Объём кодовой базы** | `45` файлов (`0` `.pyc`) · `1,702` строк исходного кода и CI (`1,947` всего LOC) | Детерминированный Git + AST-скан |
| **Символы и тесты** | **`51`** символ AST/CI · **`7`** тестов в **`6`** тестовых файлах (`245` LOC) | `code-graph.symbols.json` |
| **Основной стек** | Стандартная библиотека Go 1.23, TypeScript 5.8, D1/FTS5 (`.md(16), .go(10), .ts(8), .json(5), .yml(5)`) | `go.mod`, `gateway/package.json` |
| **Лицензия и владелец** | `AGPL-3.0-only` · `@hosseinqadiri` (`HM-2000001`) | `LICENSE`, `.github/CODEOWNERS` |
| **Партнёры атомарной блокировки** | `ai-mcp-server`, `task-hub`, `repo-topology`, `ci-actions`, `github-bale-router`, `audit-engine` | Кросс-репозиторный аудит RPC и CI |
| **Используемые домены** | `api.github.com` (App `6097802`), `tapi.bale.ai` (`BaleRouterRPC`) | `incremental-index.yml`, `telemetry.ts` |

---

## 2. Кросс-репозиторная архитектура и топология выполнения

`code-graph` разделяет тяжёлый разбор активных репозиториев (41 через `repo-registry.json`) и пограничное обслуживание запросов на две независимые плоскости без сохранения состояния:

1. **Эфемерная плоскость индексации Go 1.23 (`indexer/`):** Ноль внешних зависимостей Go. Параллельно сканирует `.go` (`go/parser` + `go/ast`), `.ts`/`.tsx`, `.proto` и `.sol`, вычисляет детерминированные SHA-256 идентификаторы символов (`sym_<16-hex>`), связывает межрепозиторные контракты по 4 уровням приоритета (gRPC/Proto, Solidity/ABI, REST/OpenAPI, экспорты SDK), строит эфемерные PR-наложения в памяти (`ComputeEphemeralOverlayWithPeers`) и экспортирует `ArchitectureGraphV2` (`2.0.0`) из `repo-topology`.
2. **Приватная пограничная RPC-плоскость (`gateway/`):** Воркер `metarang-code-graph` задаёт `workers_dev = false` (прямой HTTP-доступ возвращает `403`), предоставляя `CodeGraphRPC` (`WorkerEntrypoint`) через Cloudflare Service Bindings для `ai-mcp-server`. Ограниченные рекурсивные CTE в D1 (по умолчанию `2` шага, жёсткий максимум `4`, максимум `40` узлов) и поиск FTS5 BM25 выполняются поверх `CODE_GRAPH_DB` под управлением `contextGovernor.ts`, `CODE_GRAPH_KV` и `BaleRouterRPC`.

### Блок-схема архитектуры системы

```mermaid
flowchart LR
  subgraph SRC["Источники репозиториев"]
    REPOS["41 активный публичный репозиторий\n(Go · TS · Proto · Sol)"]
    TOPO["repo-topology\n(repos.json · edges.json)"]
    DNA["metarang.dna.json\n(atomic_lock_peers)"]
  end

  subgraph IDX["Индексатор Go 1.23 (GitHub Actions)"]
    SCAN["scanner.go\nScanRepositoryConcurrent"]
    LINK["pipeline.go\nRunCrossRepoPipeline"]
    OVER["pr_blast_radius.go\nComputeEphemeralOverlay"]
    EXP["taskhub_graph.go\nBuildGraphFromTopologyDir"]
  end

  subgraph EDGE["Cloudflare Worker (metarang-code-graph)"]
    D1[("D1 SQLite + FTS5\nrepos · files · symbols · edges\nsymbols_fts · repo_topology_edges")]
    KV[("KV Namespace\nКэш радиуса и лимиты")]
    RPC["CodeGraphRPC\n(WorkerEntrypoint)"]
    GOV["contextGovernor.ts\nЛимиты и SlicedSymbol"]
  end

  subgraph CONS["Потребители экосистемы"]
    MCP["ai-mcp-server\n(/mcp и /mcp/dev)"]
    HUB["task-hub\n(3D ArchitectureGraphV2)"]
    BALE["github-bale-router\n(BaleRouterRPC)"]
    CI["ci-actions@v2\n(PR-шлюз)"]
  end

  REPOS --> SCAN --> LINK --> OVER --> CI
  DNA --> OVER
  TOPO --> EXP --> HUB
  LINK -. "Пакетный SQL в D1 (MR-CG-04)" .-> D1
  D1 <--> RPC
  KV <--> RPC
  RPC <--> GOV
  MCP <-->|"Service Binding"| RPC
  RPC -->|"notifyRepo"| BALE
  RPC -->|"exportTaskHubArchitectureGraph"| HUB
```

### Диаграмма последовательности RPC-запросов и оповещений PR

```mermaid
sequenceDiagram
  autonumber
  participant Agent as ai-mcp-server / ИИ-агент
  participant RPC as CodeGraphRPC (index.ts)
  participant KV as checkRateLimit / Кэш (KV)
  participant D1 as d1Queries.ts (D1 SQLite)
  participant Gov as contextGovernor.ts
  participant Bale as BaleRouterRPC

  Agent->>RPC: getBlastRadius(repo, symbolOrFile, maxHops, caller)
  RPC->>KV: checkRateLimit(env, caller.subject, caller.tier)
  alt Лимит превышен
    KV-->>RPC: { allowed: false, limit }
    RPC-->>Agent: { ok: false, error: "RATE_LIMIT_EXCEEDED" }
  else Разрешено
    RPC->>KV: get("cg:blast:...")
    alt Попадание в кэш
      KV-->>RPC: кэшированный JSON
      RPC-->>Agent: { ok: true, cached: true, data }
    else Промах кэша
      RPC->>D1: getBlastRadius(CODE_GRAPH_DB, repo, symbolOrFile, maxHops)
      D1->>Gov: enforceContextLimits(requestedHops, 2, 4, 40)
      D1->>D1: Рекурсивный CTE по symbols + files + edges
      D1->>Gov: sliceSymbolRow(row) (лимит 240 символов)
      D1-->>RPC: { seed, hops, truncated, impacted_repos, nodes }
      RPC->>KV: put(cacheKey, JSON, ttl=300s)
      RPC-->>Agent: { ok: true, cached: false, data }
    end
  end
  Agent->>RPC: POST /internal/alert-test (или хук критической ошибки)
  RPC->>Bale: notifyBaleCritical -> notifyRepo("code-graph", msg)
  Bale-->>RPC: { ok: true, repo, chat_id }
```

---

## 3. Анатомия кодовой базы и полная таблица экспортируемых символов (все 51 символ)

Структура каталогов: `indexer/` (AST-сканер Go 1.23, 4-уровневый линкер, PR-наложение, экспортёр топологии), `gateway/` (RPC-шлюз Cloudflare Worker, миграции D1, тесты Vitest), `.github/workflows/` (5 CI/CD-процессов) и `docs/` (пакеты задач и отчёты передачи). Все **51** символ из `code-graph/snapshots/repos/code-graph.symbols.json` (`819c3c1ae5a56a0af420f0f1dc61c61dd6a4d7c5`):

| # | Расположение | Символ | Тип | Назначение |
| :-: | :--- | :--- | :--- | :--- |
| 1 | `.github/workflows/deploy-worker.yml:1` | `Deploy Cloudflare Worker & D1 Migrations` | `workflow` | Тестирует, применяет миграции D1 и деплоит `gateway/` |
| 2 | `.github/workflows/incremental-index.yml:1` | `Incremental Code-Graph Indexer` | `workflow` | Проверка публичности (App `6097802`) + Go-индексатор |
| 3 | `.github/workflows/metarang-core.yml:1` | `MetaRang Unified Governance & CI` | `workflow` | Вызывает переиспользуемые шлюзы `ci-actions@v2` |
| 4 | `.github/workflows/nightly-self-heal.yml:1` | `Nightly Self-Healing Graph Sync` | `workflow` | Ежедневная (`02:00 UTC`) проверка экспорта графа |
| 5 | `.github/workflows/pr-blast-radius-gate.yml:1` | `Code-Graph CI & Ephemeral PR Blast-Radius Gate` | `workflow` | Go race-тесты, `pr-overlay` и CI шлюза |
| 6 | `gateway/src/graph/contextGovernor.ts:1` | `ContextLimits` | `interface` | Контракт границ обхода `{ hops, maxNodes }` |
| 7 | `gateway/src/graph/contextGovernor.ts:6` | `enforceContextLimits` | `function` | Ограничивает глубину `1..4` (по умолчанию `2`) |
| 8 | `gateway/src/graph/contextGovernor.ts:20` | `SlicedSymbol` | `interface` | Компактный LLM-безопасный DTO символа |
| 9 | `gateway/src/graph/contextGovernor.ts:30` | `sliceSymbolRow` | `function` | Преобразует строку D1 с обрезкой docstring до 240 символов |
| 10 | `gateway/src/graph/d1Queries.ts:4` | `getBlastRadius` | `function` | Обратный CTE, вычисляющий затронутые репозитории |
| 11 | `gateway/src/graph/d1Queries.ts:64` | `traceCallChain` | `function` | Прямой CTE для трассировки исходящих вызовов |
| 12 | `gateway/src/graph/d1Queries.ts:116` | `findSymbolReferences` | `function` | Прямой поиск входящих ссылок (`LIMIT 40`) |
| 13 | `gateway/src/graph/d1Queries.ts:136` | `searchSymbolsFTS5` | `function` | Полнотекстовый поиск FTS5 BM25 (`LIMIT 25`) |
| 14 | `gateway/src/graph/d1Queries.ts:171` | `getRepoTopologyImpact` | `function` | Рекурсивный CTE по `repo_topology_edges` |
| 15 | `gateway/src/graph/d1Queries.ts:217` | `exportArchitectureGraph` | `function` | Формирует `ArchitectureGraphV2` (`2.0.0`) из D1 |
| 16 | `gateway/src/index.ts:18` | `CodeGraphRPC` | `class` | `WorkerEntrypoint<Env>` (все 8 методов RPC) |
| 17 | `gateway/src/index.ts:84` | `CodeGraphRPC.exportArchitectureGraph` | `rpc_method` | Экспортирует JSON `ArchitectureGraphV2` |
| 18 | `gateway/src/index.ts:91` | `CodeGraphRPC.exportTaskHubArchitectureGraph` | `rpc_method` | Псевдоним экспорта для 3D-просмотрщика `task-hub` |
| 19 | `gateway/src/index.ts:96` | `CodeGraphRPC.invalidateRepoCache` | `rpc_method` | Удаляет KV-ключи по префиксу `cg:blast:<repo>:` |
| 20 | `gateway/src/index.ts:105` | `CodeGraphRPC.fetch` | `rpc_method` | HTTP-обработчик `/health`, `/internal/alert-test`, `403` |
| 21 | `gateway/src/middleware/rateLimiter.ts:3` | `checkRateLimit` | `function` | Одноминутный лимитер частоты на основе KV |
| 22 | `gateway/src/middleware/telemetry.ts:3` | `logStructured` | `function` | Структурированный JSON-логгер (`metarang-code-graph`) |
| 23 | `gateway/src/middleware/telemetry.ts:19` | `notifyBaleCritical` | `function` | Вызывает `BALE_ROUTER.notifyRepo(...)` |
| 24 | `gateway/src/types/env.ts:1` | `BaleRouterRPC` | `interface` | Контракт Service Binding для оповещений Bale |
| 25 | `gateway/src/types/env.ts:9` | `Env` | `interface` | Привязки D1/KV/AI/Service и переменные воркера |
| 26 | `gateway/src/types/env.ts:24` | `CallerTier` | `type` | Уровень вызывающего (`"public" \| "internal"`) |
| 27 | `gateway/src/types/env.ts:26` | `ArchitectureGraphV2` | `interface` | Контракт графа организации `schema_version: "2.0.0"` |
| 28 | `indexer/cmd/codegraph-indexer/main.go:17` | `dnaGuardDoc` | `struct` | Разбирает `atomic_lock_peers` из DNA JSON |
| 29 | `indexer/cmd/codegraph-indexer/main.go:23` | `defaultSeedGraph` | `function` | Резервный граф (6 узлов, 4 ребра) без топологии |
| 30 | `indexer/cmd/codegraph-indexer/main.go:41` | `main` | `function` | CLI-диспетчер (`export`, `incremental`, `full`, `pr-overlay`) |
| 31 | `indexer/internal/exporter/taskhub_graph.go:14` | `topologyRepoEntry` | `struct` | Модель записи репозитория из `repos.json` |
| 32 | `indexer/internal/exporter/taskhub_graph.go:22` | `topologyReposWrapper` | `struct` | Обёртка `{ repositories: [...] }` для парсинга |
| 33 | `indexer/internal/exporter/taskhub_graph.go:26` | `topologyEdgeEntry` | `struct` | Модель ребра из `edges.json` |
| 34 | `indexer/internal/exporter/taskhub_graph.go:33` | `topologyEdgesDoc` | `struct` | Корневой документ `{ edges: [...] }` |
| 35 | `indexer/internal/exporter/taskhub_graph.go:38` | `MapDomainLayerToGraphLayer` | `function` | Нормализует слои к `core/edge/external/repos` |
| 36 | `indexer/internal/exporter/taskhub_graph.go:59` | `MapRelationToCycle` | `function` | Преобразует связи в циклы `i18n/ci/ai-qa/task/runtime` |
| 37 | `indexer/internal/exporter/taskhub_graph.go:75` | `formatLabel` | `function` | Форматирует слаг репозитория в заголовок |
| 38 | `indexer/internal/exporter/taskhub_graph.go:89` | `BuildGraphFromTopologyDir` | `function` | Загружает, дедуплицирует и сортирует граф топологии |
| 39 | `indexer/internal/exporter/taskhub_graph.go:172` | `WriteArchitectureGraphV2` | `function` | Записывает JSON `ArchitectureGraphV2` с правами `0600` |
| 40 | `indexer/internal/linker/pipeline.go:14` | `RunCrossRepoPipeline` | `function` | 4-уровневый межрепозиторный линкер символов |
| 41 | `indexer/internal/model/graph.go:4` | `RepoNode` | `struct` | Структура узла `task-hub` v2.0.0 |
| 42 | `indexer/internal/model/graph.go:13` | `RepoEdge` | `struct` | Структура ребра `task-hub` v2.0.0 |
| 43 | `indexer/internal/model/graph.go:20` | `ArchitectureGraphV2` | `struct` | Верхнеуровневый Go-документ экспорта |
| 44 | `indexer/internal/model/graph.go:27` | `Symbol` | `struct` | Индексированная модель AST/контрактного символа |
| 45 | `indexer/internal/model/graph.go:41` | `Edge` | `struct` | Направленное ребро символов/репозиториев (`Tier 1..4`) |
| 46 | `indexer/internal/overlay/pr_blast_radius.go:11` | `PRImpactReport` | `struct` | Отчёт эфемерного радиуса поражения PR |
| 47 | `indexer/internal/overlay/pr_blast_radius.go:24` | `ComputeEphemeralOverlay` | `function` | Обёртка над `ComputeEphemeralOverlayWithPeers` (`L29`) |
| 48 | `indexer/internal/scanner/scanner.go:28` | `makeSymbolID` | `function` | Детерминированный SHA-256 ID `sym_<16-hex>` |
| 49 | `indexer/internal/scanner/scanner.go:34` | `ScanRepositoryConcurrent` | `function` | Параллельный многоязычный AST/regex-сканер |
| 50 | `indexer/internal/scanner/scanner.go:105` | `extractFileSymbols` | `function` | Направляет `.go` в AST и `.proto/.sol/.ts` в regex |
| 51 | `indexer/internal/scanner/scanner.go:189` | `parseGoAST` | `function` | Нативный извлекатель `func`/`type` через `go/ast` |

---

## 4. Матрица верификации контрактов `CodeGraphRPC`, схем D1 и примеры использования

### 4.1 Матрица `CodeGraphRPC` и HTTP-маршрутов

| Метод / Маршрут | Сигнатура / Поведение | Лимит / Кэш | Замечания криминалистического аудита |
| :--- | :--- | :---: | :--- |
| `getBlastRadius` | `(repo, symbolOrFile, maxHops?, caller?)` | Да / 300с KV | Обратный CTE (`1..4` шага, `40` узлов); дрейф `caller` с `ai-mcp-server` |
| `traceCallChain` | `(symbol, depth?, caller?)` | Да / Нет | Прямой `UNION ALL` CTE без защиты от циклов (`SEC-CG-03`) |
| `findSymbolReferences` | `(symbol, caller?)` | Да / Нет | Поиск входящих ссылок (`LIMIT 40`) |
| `searchSymbols` | `(query, repo?, caller?)` | Да / Нет | FTS5 BM25 (`LIMIT 25`); неэкранированные `-`/`.`/операторы (`SEC-CG-03`) |
| `getRepoTopologyImpact` | `(repo, maxHops?, caller?)` | Да / Нет | Жёсткий лимит `maxNodes=39` (`d1Queries.ts:180`), усекает репозиторий `audit-engine` (`REPO-040`) |
| `exportArchitectureGraph` | `(format: "json" = "json")` | **Нет / Нет** | Возвращает `ArchitectureGraphV2` (`2.0.0`); без ограничения частоты (`SEC-CG-04`) |
| `exportTaskHubArchitectureGraph` | `()` | **Нет / Нет** | Псевдоним `exportArchitectureGraph("json")` |
| `invalidateRepoCache` | `(repoName: string)` | **Нет / Изменение** | Удаляет `cg:blast:<repoName>:*`; без аутентификации (`SEC-CG-04`) |
| `ANY /health` · `POST /internal/alert-test` · `default` | JSON статуса · пинг Bale · `403` | Нет | `/internal/alert-test` доступен без аутентификации через `Fetcher` (`SEC-CG-04`) |

> **Подтверждённый кросс-репозиторный дрейф:** `ai-mcp-server` ожидает имя сервиса `metarang-code-graph-gateway` (против `metarang-code-graph` в `wrangler.toml:1`), имеет 3 смещённые сигнатуры RPC и несоответствие `{ subject, tier }`, строки `14,20` в `wrangler.toml` содержат незаполненные плейсхолдеры ID, а в `main.go` отсутствует запись SQL в D1 (`incremental-index.yml` и `nightly-self-heal.yml` пока являются заглушками без сохранения).

### 4.2 Миграции Cloudflare D1 SQLite и FTS5

- **`0001_initial_graph.sql`:** Создаёт таблицы `repos` (проверка `is_public = 1`), `files`, `symbols`, `edges`, виртуальную таблицу `symbols_fts` (`porter unicode61`), 5 индексов B-tree и триггеры `trg_symbols_ai`, `trg_symbols_ad`, `trg_symbols_au`.
- **`0002_repo_topology_federation.sql`:** Добавляет колонки `domain_layer`, `science_branch`, `ci_profile`, `migration_status` в `repos` и создаёт `repo_topology_edges` (8 циклов, 3 индекса).

### 4.3 Примеры использования Go CLI и TypeScript `CodeGraphRPC`

```bash
# Экспорт ArchitectureGraphV2 (v2.0.0) из repo-topology
cd indexer && go run ./cmd/codegraph-indexer --mode=export --topology-dir=../../repo-topology/topology --out=../architecture-graph.json

# Инкрементальное сканирование AST (вывод в JSON)
go run ./cmd/codegraph-indexer --mode=incremental --repo=code-graph --root=.. --out=../code-graph.index.json

# Эфемерный расчёт радиуса поражения PR в памяти (ноль записей в D1)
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

## 5. Точные команды установки, синхронизации, сборки и тестирования

```bash
# Индексатор AST Go 1.23 — проверка vet, тесты с детектором гонок и сборка
cd indexer && go vet ./... && go test -v -race ./... && go build -o ../codegraph-indexer ./cmd/codegraph-indexer

# Шлюз Cloudflare Worker — детерминированная установка, проверка типов и Vitest
cd ../gateway && npm ci && npm run typecheck && npm test

# Локальные миграции D1 и сервер разработки Wrangler
npx wrangler d1 migrations apply metarang-code-graph-db --local && npm run dev
```

**Набор тестов (`6` файлов · `7` тестов · `245` LOC):** `scanner_test.go`, `pipeline_test.go`, `pr_blast_radius_test.go`, `taskhub_graph_test.go` (Go `testing`), а также `gateway/tests/contextGovernor.test.ts` и `gateway/tests/topologyFederation.test.ts` (`vitest 3.1.1`).

---

## 6. Матрица конфигурации окружения и среды выполнения

| Ключ / Флаг | Расположение и значение по умолчанию | Назначение и статус аудита |
| :--- | :--- | :--- |
| `name` / `workers_dev` | `wrangler.toml:1,8` · `metarang-code-graph` / `false` | Имя приватного воркера; отключает публичный `*.workers.dev` |
| `CODE_GRAPH_DB` | `wrangler.toml:11-15` · `metarang-code-graph-db` | БД D1 SQLite + FTS5 (`:14` плейсхолдер `REPLACE_WITH_D1_DATABASE_ID`) |
| `CODE_GRAPH_KV` | `wrangler.toml:18-20` · привязка KV | Кэш радиуса и лимиты (`:20` плейсхолдер `REPLACE_WITH_KV_NAMESPACE_ID`) |
| `AI` / `BALE_ROUTER` | `wrangler.toml:23-30` · Workers AI / `BaleRouterRPC` | Опционально 10 тыс. нейронов/день; оповещения `metarang-github-bale-router` |
| `ORGANIZATION` / `SCHEMA_VERSION` | `[vars]` · `"WORLD-OF-METARANG"` / `"2.0.0"` | Пространство организации и версия схемы `ArchitectureGraphV2` |
| `DEFAULT_MAX_HOPS` / `HARD_MAX_HOPS` / `MAX_NODES_PER_QUERY` | `[vars]` · `"2"` / `"4"` / `"40"` | Лимиты обхода графа и числа узлов в контроллере контекста |
| `PUBLIC_RATE_LIMIT_PER_MIN` / `INTERNAL_RATE_LIMIT_PER_MIN` / `CACHE_TTL_SECONDS` | `[vars]` · `"30"` / `"300"` / `"300"` | Квоты запросов по уровням и TTL кэша `cg:blast:*` |
| `--mode`, `--repo`, `--root`, `--changed-files`, `--dna`, `--topology-dir`, `--out` | `main.go:42-48` · по умолчанию `export`, `code-graph`, `.` | Режим запуска Go CLI, корень сканирования, PR-дифф, DNA и топология |
| `GOVERNANCE_APP_ID` / `GOVERNANCE_APP_PRIVATE_KEY` | Переменные/секреты CI · по умолчанию `6097802` | Выпуск короткоживущего токена GitHub App в `incremental-index.yml` |
| `CLOUDFLARE_API_TOKEN` / `CLOUDFLARE_ACCOUNT_ID` / `GEMINI_API_KEY` | Секреты GitHub | Удалённый деплой D1/Worker (`deploy-worker.yml`) и ИИ-шлюзы `ci-actions@v2` |

---

## 7. Четыре обязательных шлюза `ci-actions@v2` и активные находки аудита

`.github/workflows/metarang-core.yml` вызывает **Четыре обязательных шлюза `ci-actions@v2`** (`governance`, `auto-ci`, `security-gate`, `ai-spec-gate`) совместно с `pr-blast-radius-gate.yml`. Инварианты требуют фиксации 40-символьного Commit SHA для сторонних Actions, окончаний строк `LF`, хэшей `SHA-256`, последовательной очереди ИИ (`ai-spec-gate.needs: [governance, security-gate]`) и полного запрета встроенных директив подавления SAST/секрет-сканеров.

| ID находки | Критичность | Точное расположение | Верифицированные данные аудита (`819c3c1ae5a56a0af420f0f1dc61c61dd6a4d7c5`) |
| :--- | :---: | :--- | :--- |
| `SEC-CG-01` | **CRITICAL** | `gateway/src/middleware/rateLimiter.ts:9-24` | Неатомарный цикл чтения-изменения-записи KV допускает конкурентный обход, открыт при `NaN` (`NaN >= limit` равно `false`) и исчерпывает бесплатный лимит `1,000` записей KV/день менее чем за 4 минуты при 300 req/min без `try/catch`. |
| `SEC-CG-02` | **CRITICAL** | `.github/workflows/metarang-core.yml:37,55` и `deploy-worker.yml:27` | Синтаксическая ошибка `${ secrets.GEMINI_API_KEY }` (`:55`, нет двойных скобок) передаёт буквальную строку; `:37` опускает `security-gate` из `ai-spec-gate.needs`; `deploy-worker.yml:27` использует недопустимый `secrets.*` в `if:` и не задаёт `permissions:`. |
| `SEC-CG-03` | **HIGH** | `gateway/src/graph/d1Queries.ts:24,27-34,82-89,141,183-192` | Инъекция синтаксиса FTS5 `MATCH` и семантический баг (`:141` сохраняет `-`, `.`, `AND/OR/NOT/NEAR`, поэтому `code-graph` выполняется как `code NOT graph`, а точки вызывают `SQLITE_ERROR`); неэкранированные маски `LIKE` (`:24`); 3 CTE с `UNION ALL` без защиты от циклов ($O(d^4)$). |
| `SEC-CG-04` | **HIGH** | `gateway/src/index.ts:19-101,115-118` и `contextGovernor.ts:12-41` | Неаутентифицированный `POST /internal/alert-test` допускает спам в Bale; неограниченные `invalidateRepoCache` и `exportArchitectureGraph`; `Number.isNaN` ошибается на строках (`hops: NaN`); неочищенные docstrings создают риск непрямой промпт-инъекции. |
| `SEC-CG-05` | **HIGH** | `indexer/internal/scanner/scanner.go:39-58,107-121,189-209` | Следует симлинкам за пределы корня репозитория, читает весь файл до проверки лимита 2 МиБ (и полностью обходит лимит для `.go`), использует квадратичный подсчёт строк $O(M \cdot L)$ через `strings.Count` и режет UTF-8 по байтам (`doc[:200]`), повреждая нелатинский текст. |
| `SEC-CG-06` | **HIGH** | `indexer/` (12 файлов) и `incremental-index.yml:38-41,52` | 12 встроенных аннотаций подавления `gosec` (`G304`) нарушают политику Zero-Override `ci-actions`; `TARGET_REPO` подставляется без валидации в `gh api`; ссылка на несуществующий `indexer/go.sum`. |
| `PERF-CG-01` | **HIGH** | `gateway/migrations/0001_initial_graph.sql:64-87` | В `symbols_fts` поле `symbol_id` помечено `UNINDEXED`, из-за чего триггеры `trg_symbols_ad`/`au` выполняют полное сканирование FTS5 при каждом обновлении; отсутствуют индексы на `symbols(qualified_name)`, `symbols(file_id)`, `files(path)`. |
| `PERF-CG-02` | **MEDIUM** | `pr_blast_radius.go:74-96` и `main.go:111-113` | `pr-overlay` сканирует только локальный репозиторий (`0` кросс-репозиторных рёбер), линейно обходит `baseEdges` на каждом шаге без верхнего предела `maxHops`; CI-синхронизация не пишет в D1. |
| `DEBT-CG-01` | **MEDIUM** | `gateway/package.json:13-14` и `gateway/tests/` | Неиспользуемые зависимости `@modelcontextprotocol/sdk` и `zod`; `0%` покрытия тестами у `index.ts`, `rateLimiter.ts`, `telemetry.ts`, `sliceSymbolRow`, 4 из 6 функций `d1Queries.ts` и `main.go`; лимит 39 репозиториев отбрасывает `REPO-040`. |

---

## 8. Процесс Issue-First в `task-hub`, дорожная карта (`MR-CG-01`..`05`), учёт XP и 5 хранилищ управления

Прямые коммиты в `main` запрещены. Каждое изменение следует единому процессу Issue-First в **`WORLD-OF-METARANG/task-hub`**: (1) создать, назначить и привязать подзадачу репозитория к родительскому эпику `task-hub` **до** отправки ветки; (2) подписать коммиты через `git commit -s` (DCO) и указать `Task-UID`, `Citizen-ID` (через **Единый вход «Туннель времени» (SSO)**) и `Closes WORLD-OF-METARANG/code-graph#<issue>`; (3) оформить двуязычный отчёт `docs/tasks/<TASK-UID>/README.md`. Слитые PR автоматически зачисляют KPI в **Реестр опыта XP и международного резюме**.

### Приоритизированная дорожная карта исправлений (`WORLD-OF-METARANG/task-hub`)

| Task UID | Приоритет | Инициатива | Критерии приёмки |
| :--- | :---: | :--- | :--- |
| `MR-CG-01` | **P0** | Выровнять контракт `CodeGraphRPC` и закрыть `/internal/alert-test` | Унифицировать имя воркера (`metarang-code-graph`), сигнатуры RPC и валидацию `{ subject, tier }` через `zod`; защитить или удалить `/internal/alert-test` и `invalidateRepoCache`; перейти на `Number.isFinite`. |
| `MR-CG-02` | **P0** | Заменить KV-лимитер и защитить FTS5/CTE | Перейти на `[[ratelimits]]` / Durable Object; экранировать токены FTS5 и `LIKE`; добавить защиту от циклов во все 3 CTE; ограничить и очистить `SlicedSymbol`. |
| `MR-CG-03` | **P1** | Исправить 5 CI-процессов и убрать 12 аннотаций `G304` | Исправить `${{ secrets.GEMINI_API_KEY }}`, `ai-spec-gate.needs`, `deploy-worker.yml:27`, валидацию `TARGET_REPO`, кавычки `$GH_BASE_REF` и проверки границ корневого каталога. |
| `MR-CG-04` | **P1** | Усилить Go-сканер, внедрить External-Content FTS5 и запись в D1 | Отклонять симлинки, проверять размер через `os.Stat` до чтения, индексация строк $O(N)$, обрезка UTF-8 по рунам, миграция `0003`, лимит 40+ репозиториев и пакетный SQL-импорт в D1. |
| `MR-CG-05` | **P2** | Реальные тесты SQLite/Miniflare для шлюза и индексатора | Покрыть все методы `CodeGraphRPC`, граничные FTS5-запросы, циклические CTE, `sliceSymbolRow`, отказы лимитера и негативные тесты CLI/сканера. |

### Синхронизированные 5 хранилищ управления (`AUDIT-v2026.12.19-R3`)

| Хранилище | Репозиторий управления | Канонический путь артефакта |
| :---: | :--- | :--- |
| **1** | [`WORLD-OF-METARANG/audit-engine`](https://github.com/WORLD-OF-METARANG/audit-engine) | `catalog/ai-mcp-graph/code-graph/FORENSIC_DOSSIER.md` и `technical-analysis.json` |
| **2** | [`WORLD-OF-METARANG/code-graph`](https://github.com/WORLD-OF-METARANG/code-graph) | `snapshots/repos/code-graph.symbols.json` (ветка интеллектуальной сети) |
| **3** | [`WORLD-OF-METARANG/repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) | `topology/agents-guides/code-graph.GEMINI.md` (зеркало в `./GEMINI.md`) |
| **4** | [`WORLD-OF-METARANG/executive-specs`](https://github.com/WORLD-OF-METARANG/executive-specs) | `architecture/dossiers/ai-mcp-graph/code-graph-charter.md` |
| **5** | [`WORLD-OF-METARANG/metarang-media`](https://github.com/WORLD-OF-METARANG/metarang-media) | `geo-dossiers/code-graph.md` и `llms.txt` |

</div>

---

<!-- METARANG-GOV-GRAPH:START -->
## Живой граф управления, межрепозиторной топологии и Master Sheet

![GOV-STAGE-11](https://img.shields.io/badge/Governance-PR_%E2%86%92_main_(ci--actions%40v2)-10b981)

- **Каноническая роль и слой:** `code-graph` · `edge` / `ai-codebase-intelligence` (`ci_profile: go-cloudflare-d1`) — Go AST symbol indexer & Cloudflare D1 FTS5 polyrepo code intelligence gateway | نمایه‌ساز AST با Go و درگاه هوش کدنویسی D1/FTS5 در کل مخازن متارنگ
- **Маршрут доставки GOV-STAGE-11:** Стандартный защищённый `PR -> main` (`dokploy_stage_enabled: false`)
- **Репозитории плоскости управления:** [`.github`](https://github.com/WORLD-OF-METARANG/.github) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`executive-specs`](https://github.com/WORLD-OF-METARANG/executive-specs) · [`repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) · [`code-graph`](https://github.com/WORLD-OF-METARANG/code-graph) · [`audit-engine`](https://github.com/WORLD-OF-METARANG/audit-engine) · [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`github-bale-router`](https://github.com/WORLD-OF-METARANG/github-bale-router) · [`core-algorithms`](https://github.com/WORLD-OF-METARANG/core-algorithms) · [Живая Конституция `v2.3.0`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/constitution/governance-constitution.json)
- **Поставщики вверх по потоку (Upstream):** [`github-bale-router`](https://github.com/WORLD-OF-METARANG/github-bale-router) · [`repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub)
- **Потребители вниз по потоку (`LOCKSTEP`):** [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`multiverse-foundation`](https://github.com/WORLD-OF-METARANG/multiverse-foundation) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub)
- **Каталогизированные алгоритмы ядра (`GOV-ALGO-10`):** [`ALG-AI-01`](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/indexer/internal/linker/pipeline.go#L14-L93) (RunCrossRepoPipeline) · [`ALG-AI-02`](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/gateway/src/graph/d1Queries.ts#L4-L62) (getBlastRadius) · [Центральный реестр](https://github.com/WORLD-OF-METARANG/core-algorithms/blob/main/catalog/algorithms-registry.json)
- **Единая таблица Master Google Sheet (10 вкладок, публичные ссылки):** [1. `Discussions_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1003#gid=1003) · [2. `Repo_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=0#gid=0) · [3. `Issues_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1002#gid=1002) · [4. `Dashboard_Summary`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1001#gid=1001) · [5. `Repo_Readmes_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=656180027#gid=656180027) · [6. `Org_Audit_Snapshots`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1005#gid=1005) · [7. `Contributors_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=483767247#gid=483767247) · [8. `Forensic_Bugs_Tracker`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=491700838#gid=491700838) · [9. `Historical_Tasks_Catalog`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=25717900#gid=25717900) · [10. `Core_Algorithms_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1804485187#gid=1804485187)
<!-- METARANG-GOV-GRAPH:END -->
