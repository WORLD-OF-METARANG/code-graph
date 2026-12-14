# [CG-2] Go Tree-sitter Parsers & 4-Tier Cross-Repo Linker (3 Benchmark Repos)

**Parent Epic:** #1 | **Labels:** `sub-issue`, `go`, `tree-sitter`, `benchmark`

## 🇬🇧 Scope & Tasks
Implement concurrent Go + Tree-sitter parsing and the ordered 4-tier Cross-Repo Linker specifically verified on the 3 benchmark repos:
1. **`core-microservices`** (Go + Protobuf/gRPC handlers & REST routes)
2. **`blockchain-abi`** (Solidity contracts, events & exported JSON ABIs)
3. **`app-reactjs`** (TypeScript/React components, hooks, REST/gRPC & ABI consumers)

- [ ] **Priority 1:** Link `.proto` RPCs in `core-microservices` to Go handlers and TS clients.
- [ ] **Priority 2:** Link contract functions/events in `blockchain-abi` to `app-reactjs` hooks.
- [ ] **Priority 3 & 4:** Link REST routes and `go.mod`/`package.json` dependencies.
- [ ] Push batched incremental SQL upserts to Cloudflare D1 via GitHub Actions (`incremental-index.yml`) using App `6097802` read-only tokens and `concurrency` serialization.

## 🇮🇷 شرح وظیفه و معیار تست
- تغییر یک متد gRPC در `core-microservices` یا یک تابع در `blockchain-abi` باید به صورت خودکار گره‌های وابسته در `app-reactjs` را در خروجی `get_blast_radius` نمایش دهد.
- زمان بازسازی افزایشی برای یک کامیت استاندارد زیر ۱۵ تا ۳۰ ثانیه باشد.
