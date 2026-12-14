# [CG-3] task-hub architecture-graph.json (v2.0.0) Export & BaleRouterRPC Alerting

**Parent Epic:** #1 | **Labels:** `sub-issue`, `task-hub`, `bale-router`, `observability`

## 🇬🇧 Scope & Tasks
- [ ] Validate `export_architecture_graph(format='json')` output strictly against `WORLD-OF-METARANG/task-hub/schema/architecture-graph.json` (`schema_version: "2.0.0"`, exact `layer`, `group`, `cycle`, `protocol` enums) so the live Three.js viewer consumes it without errors.
- [ ] Wire `BALE_ROUTER.notifyRepo(repoName, text, meta)` (`metarang-github-bale-router` / `BaleRouterRPC`) for critical indexer failures and nightly self-healing summaries.
- [ ] Emit structured JSON logs for Grafana/Sentry ingestion.

## 🇮🇷 شرح وظیفه و معیار تست
- خروجی JSON دقیقاً مطابق اسکیمای نسخه `2.0.0` در Three.js رندر شود و تست ارسال هشدار از طریق `BaleRouterRPC` به گروه تیم مربوطه با موفقیت تایید گردد.
