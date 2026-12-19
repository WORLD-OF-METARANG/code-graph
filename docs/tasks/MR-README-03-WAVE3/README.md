# Task Handoff: `MR-README-03-WAVE3` — Full-Depth 7-Language `README.md`, `GEMINI.md` & `AUDIT-v2026.12.19-R3` Sync (`WORLD-OF-METARANG/code-graph`)

> **Task-UID:** `MR-README-03-WAVE3`  
> **Citizen-ID:** `HM-2000001` (`@hosseinqadiri`)  
> **Parent Hub Epic:** https://github.com/WORLD-OF-METARANG/task-hub/issues/97 (`EP-README-SYNC-00`)  
> **Linked Repository Sub-Issue:** `WORLD-OF-METARANG/code-graph#9`  
> **Audit Baseline:** `AUDIT-v2026.12.19-R3` · **Baseline Commit SHA:** `819c3c1ae5a56a0af420f0f1dc61c61dd6a4d7c5`  
> **Stage / Science Branch:** `stage3-ai-mcp` · `ai-mcp-graph` · `REPO-009`

---

## PART I — ENGLISH TECHNICAL HANDOFF

### 1. Objective & Ground-Truth Forensic Inputs
This deliverable synchronizes the public and AI-agent documentation surface of **`WORLD-OF-METARANG/code-graph`** (`REPO-009`) against the verified Stage-3 forensic audit baseline (`AUDIT-v2026.12.19-R3`, commit `819c3c1ae5a56a0af420f0f1dc61c61dd6a4d7c5`, readiness `81%`), synthesized strictly from:
- `audit-engine/catalog/ai-mcp-graph/code-graph/FORENSIC_DOSSIER.md`
- `audit-engine/catalog/ai-mcp-graph/code-graph/technical-analysis.json` (`schema_version: 2.3.0`)
- `code-graph/snapshots/repos/code-graph.symbols.json` (`51` indexed AST/workflow symbols across `45` files, `1,702` source/workflow LOC, `1,947` total LOC, `7` tests across `6` test files)
- `repo-topology/topology/agents-guides/code-graph.GEMINI.md`

### 2. Deliverables Delivered in This Branch (`feat/mr-readme-03-wave3-7lang`)
1. **`README.md` (`en-US`, LTR):** Complete 8-section enterprise README featuring `<!-- METARANG-7LANG-HEADER-START -->` ... `<!-- METARANG-7LANG-HEADER-END -->`, `https://schema.org/SoftwareSourceCode` microdata (`version="AUDIT-v2026.12.19-R3"`), 3 live `audit-engine` SVG badges, 7-language switcher, 4D governance taxonomy, 2 `mermaid` diagrams (architecture flowchart + RPC/PR-overlay sequence), all **51** exported/top-level symbols, `CodeGraphRPC` & D1 schema verification matrix, Go CLI & TypeScript usage snippets, build/test commands, `wrangler.toml`/CLI configuration matrix, Zero-Override `ci-actions@v2` governance + active forensic findings (`SEC-CG-01`..`SEC-CG-06`, `PERF-CG-01`..`02`, `DEBT-CG-01`), `MR-CG-01`..`05` roadmap, and 5 Governance Vault links.
2. **Six Full-Depth Zero-Summarization Localized READMEs (`docs/i18n/`):**
   - `docs/i18n/README.fa.md` (`dir="rtl" lang="fa-IR"`)
   - `docs/i18n/README.ar.md` (`dir="rtl" lang="ar-SA"`)
   - `docs/i18n/README.ru.md` (`dir="ltr" lang="ru-RU"`)
   - `docs/i18n/README.zh.md` (`dir="ltr" lang="zh-CN"`)
   - `docs/i18n/README.tr.md` (`dir="ltr" lang="tr-TR"`)
   - `docs/i18n/README.ja.md` (`dir="ltr" lang="ja-JP"`)
3. **`GEMINI.md`:** Copied verbatim from `repo-topology/topology/agents-guides/code-graph.GEMINI.md`.
4. **`docs/tasks/MR-README-03-WAVE3/README.md`:** This bilingual technical handoff document.

### 3. Local Verification Commands Executed
```bash
cd indexer && go test -v ./...
cd gateway && npm ci && npm run typecheck && npm test
```
- Verified strict `LF` (`\n`) line endings and trailing newlines across all 9 files.
- Verified zero secrets, zero vault `snapshots/` leakage (strict branch isolation from `feat/mr-readme-00-intel-mesh`), and zero literal inline SAST or secret-scanner suppression keywords.

---

<div dir="rtl" lang="fa-IR">

## بخش دوم — مستند تحویل فنی تسک به زبان فارسی

### ۱. هدف و مبنای ممیزی فنی
این بسته تحویلی، مستندات رسمی و راهنمای عامل‌های هوش مصنوعی مخزن **`WORLD-OF-METARANG/code-graph`** (`REPO-009`) را با خط پایه ممیزی مرحله سوم (`AUDIT-v2026.12.19-R3`، کامیت پایه `819c3c1ae5a56a0af420f0f1dc61c61dd6a4d7c5`، امتیاز آمادگی `۸۱٪`) و با استناد مستقیم به پرونده کالبدشکافی `audit-engine`، اسنپ‌شات `۵۱` نماد AST/ورک‌فلو (`۴۵` فایل، `۱٬۷۰۲` خط کد منبع و ورک‌فلو، `۱٬۹۴۷` خط کل کد و `۷` تست در `۶` فایل تست) و راهنمای `code-graph.GEMINI.md` همگام‌سازی می‌کند.

### ۲. اقلام تحویلی در شاخه `feat/mr-readme-03-wave3-7lang`
1. **`README.md` (`en-US`، چپ‌به‌راست):** مستند جامع ۸ بخشی شامل بلوک استاندارد `METARANG-7LANG-HEADER`، میکرودیتای `Schema.org SoftwareSourceCode` با نسخه `AUDIT-v2026.12.19-R3`، سه نشان زنده `audit-engine`، نوار تغییر زبان ۷ گانه، جدول طبقه‌بندی حاکمیتی چهاربعدی، ۲ نمودار `mermaid` (فلوچارت معماری و دیاگرام توالی RPC و همپوشانی PR)، جدول کامل تمامی `۵۱` نماد Go/TypeScript/RPC/ورک‌فلو، ماتریس قراردادهای `CodeGraphRPC` و اسکیماهای D1/FTS5، نمونه‌های کاربردی Go CLI و TypeScript، دستورات نصب و آزمون، ماتریس پیکربندی `wrangler.toml` و پرچم‌های CLI، حاکمیت چهاردروازه‌ای `ci-actions@v2` همراه با یافته‌های فعال ممیزی (`SEC-CG-01` تا `SEC-CG-06`، `PERF-CG-01` تا `02` و `DEBT-CG-01`)، نقشه راه `MR-CG-01` تا `05` و پیوند ۵ خزانه حاکمیتی.
2. **شش ترجمه کامل و هم‌عمق بدون خلاصه‌سازی در `docs/i18n/`:**
   - فارسی (`README.fa.md` با `dir="rtl" lang="fa-IR"`) و عربی (`README.ar.md` با `dir="rtl" lang="ar-SA"`).
   - روسی (`README.ru.md`)، چینی ساده‌شده (`README.zh.md`)، ترکی (`README.tr.md`) و ژاپنی (`README.ja.md`) با `dir="ltr"`.
3. **`GEMINI.md`:** کپی دقیق و بدون تغییر از `repo-topology/topology/agents-guides/code-graph.GEMINI.md`.
4. **`docs/tasks/MR-README-03-WAVE3/README.md`:** مستند تحویل دوزبانه متصل به اپیک والد `task-hub#97` و ایشو زیرمجموعه `WORLD-OF-METARANG/code-graph#9`.

### ۳. اعتبارسنجی محلی و انطباق حاکمیتی
- اجرای کامل و موفق `cd indexer && go test -v ./...` و `cd gateway && npm ci && npm run typecheck && npm test` با عبور ۱۰۰٪ آزمون‌ها.
- تأیید پایان خط استاندارد `LF` در تمام ۹ فایل، جداسازی کامل شاخه از فایل‌های خزانه `snapshots/`، عدم وجود هیچ‌گونه کلید محرمانه یا دستور دور زدن اسکنر امنیتی، و ثبت کامیت با امضای `DCO` (`git commit -s`).

</div>
