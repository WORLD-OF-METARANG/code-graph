# [CG-4] Ephemeral PR Diff-Overlay & ci-actions@v2 Blast-Radius Gate

**Parent Epic:** #1 | **Labels:** `sub-issue`, `ci-cd`, `security`, `pr-gate`

## 🇬🇧 Scope & Tasks
- [ ] Implement `indexer/internal/overlay/pr_blast_radius.go` to compute in-memory PR diff blast radius against the read-only D1 `main` graph (strictly zero D1 write credentials in PR workflows to prevent fork Pwn Request risks).
- [ ] Integrate into `WORLD-OF-METARANG/ci-actions@v2` (`reusable-ai-spec-gate.yml`) to inject Cross-Repo Blast Radius and Breaking Changes into Gemini PR reviews and post a structured PR summary comment.
- [ ] Verify live on test PRs across `core-microservices`, `blockchain-abi`, and `app-reactjs` for DRI (Hossein Qadiri) sign-off.

## 🇮🇷 شرح وظیفه و معیار تست
- اجرای ایمن و بدون توکن نوشتن روی PRهای آزمایشی در ۳ مخزن پایلوت و درج خودکار گزارش شعاع اثر (Blast Radius) در بررسی Gemini و کامنت PR.
