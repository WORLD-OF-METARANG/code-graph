# [CG-1] Cloudflare D1 + FTS5 Schema, CodeGraphRPC Worker & ai-mcp-server Service Binding

**Parent Epic:** #1 | **Labels:** `sub-issue`, `cloudflare-d1`, `typescript`, `mcp`

## 🇬🇧 Scope & Tasks
- [ ] Provision D1 database (`metarang-code-graph-db`) and KV namespace (`CODE_GRAPH_KV`) on Cloudflare Free Tier and apply `gateway/migrations/0001_initial_graph.sql`.
- [ ] Deploy `metarang-code-graph` Worker with `workers_dev = false` and `CodeGraphRPC` (`WorkerEntrypoint`).
- [ ] Attach `CODE_GRAPH` Service Binding inside `WORLD-OF-METARANG/ai-mcp-server` (`mcp.metarang.com/mcp`) to expose: `get_blast_radius`, `trace_call_chain`, `find_symbol_references`, `search_symbols` (FTS5 BM25), and `export_architecture_graph`.
- [ ] Enforce Rate Limits (`30 req/min` public, `300 req/min` internal/Antigravity/`ci-actions`) and 5-min KV cache with `invalidateRepoCache`.

## 🇮🇷 شرح وظیفه و معیار تست
- استقرار دیتابیس D1 همراه با ایندکس متنی FTS5 و Worker خصوصی بدون آدرس عمومی `workers.dev`.
- تست فراخوانی موفق تمام ابزارها از طریق `ai-mcp-server` با رعایت سقف ۴۰ گره و ۲ تا ۴ هاپ.
