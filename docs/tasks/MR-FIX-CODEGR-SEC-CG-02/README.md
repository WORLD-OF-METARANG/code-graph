# Task Handoff — `MR-FIX-CODEGR-SEC-CG-02`

## English Summary
- Fixed the invalid step-level `if: ... && secrets.CLOUDFLARE_API_TOKEN != ''` expression in `.github/workflows/deploy-worker.yml` by passing the secret safely via `env:` (`CF_API_TOKEN`) and guarding inside the shell step, plus added explicit least-privilege `permissions: { contents: read }`.
- Fixed `.github/workflows/metarang-core.yml`: corrected single-brace `${ secrets.GEMINI_API_KEY }` to `${{ secrets.GEMINI_API_KEY }}`, enforced sequential AI queueing `ai-spec-gate.needs: [governance, security-gate]`, and wired `reusable-arbitration-gate.yml@v2`.
- Added regression test `gateway/tests/workflows.test.ts`.

## خلاصه فارسی
- اصلاح خطای نحوی `secrets.CLOUDFLARE_API_TOKEN != ''` در شرط `if:` مرحله استقرار `.github/workflows/deploy-worker.yml` با انتقال امن به `env:` و افزودن `permissions` کمینه (`contents: read`).
- اصلاح `${ secrets.GEMINI_API_KEY }` به `${{ secrets.GEMINI_API_KEY }}`، افزودن `needs: [governance, security-gate]` و `reusable-arbitration-gate.yml@v2` در `metarang-core.yml` به همراه تست رگرسیون `gateway/tests/workflows.test.ts`.
