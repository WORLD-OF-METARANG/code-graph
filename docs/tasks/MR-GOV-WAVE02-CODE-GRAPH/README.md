# Task Handoff — `GOV-WAVE-02` Slice `3/3` (`WORLD-OF-METARANG/code-graph`)

<div dir="rtl">
<strong>مستند تحویل تسک موج دوم حاکمیتی (اسلایس ۳ از ۳ — مخزن code-graph)</strong><br/>
استانداردسازی DNA نسخه ۲.۱.۰، ارتقای قفل وابستگی Vitest با صفر آسیب‌پذیری، ایمن‌سازی محدودساز نرخ، کوئری‌های FTS5، احراز هویت زمان-ثابت و محصورسازی مسیر فایل‌های Go بدون سرکوبگر اسکنر.
</div>

## 1. Remediated Findings & Paired Issues
- **`GOV-PLANE-STD-CODEGRAPH` (`task-hub#277`, `code-graph#25`):** `metarang.dna.json` `2.1.0`, `AGENTS.md` Section-0 preflight without hardcoded repository counts (`AE-HC-02`), workflow-root `permissions: {}` across all 5 workflows, and active `~DEFAULT_BRANCH` Ruleset (`id=30821096`).
- **`LIVE-LOCK-CODE-GRA` (`task-hub#278`):** Upgraded `vitest` & direct gateway lockfile dependencies (`0` vulnerabilities in `npm audit`).
- **`SEC-CG-01` (`task-hub#279`, `code-graph#13`):** Fail-closed finite integer rate-limit & KV counter validation in `gateway/src/middleware/rateLimiter.ts`.
- **`SEC-CG-03` (`task-hub#280`, `code-graph#15`):** Double-quoted literal FTS5 `MATCH` token sanitization & repo filter hardening strictly below line 63 of `gateway/src/graph/d1Queries.ts` (`ALG-AI-02` `getBlastRadius` lines 4–62 preserved byte-for-byte).
- **`SEC-CG-04` (`task-hub#281`, `code-graph#16`):** Fail-closed constant-time bearer auth (`gateway/src/middleware/authGuard.ts`), `16KB` payload budget, and bounded context limits (`gateway/src/index.ts`, `contextGovernor.ts`).
- **`SEC-CG-05` & `SEC-CG-06` (`task-hub#282, #283`, `code-graph#17, #18`):** Root-confined `os.Lstat` + `filepath.EvalSymlinks` + `os.DirFS` reader (`indexer/internal/safefs/safefs.go`, `scanner.go`) with zero inline scanner bypass tags (`ALG-AI-01` `RunCrossRepoPipeline` untouched).

## 2. Verification Commands
```bash
cd indexer && go test -race ./...
cd gateway && npm ci && npm test
```
