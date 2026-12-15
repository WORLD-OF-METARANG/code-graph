# [MR-INFRA-02-TOPO] Cloudflare D1 39-Repo Topology Federation & Go Indexer Graph Export
# [MR-INFRA-02-TOPO] فدراسیون توپولوژی ۳۹ مخزن در پایگاه داده D1 و ارتقای خروجی گراف در Go Indexer

## 1. Summary | خلاصه تغییرات
- **EN:** Added incremental D1 migration `0002_repo_topology_federation.sql` (`domain_layer`, `science_branch`, `ci_profile`, `migration_status`, and `repo_topology_edges`), upgraded the Go indexer (`--topology-dir`) to ingest 39-repository `repos.json` and `edges.json` into `ArchitectureGraphV2`, and extended `CodeGraphRPC` / `d1Queries.ts` with `UNION` topology graph export and `getRepoTopologyImpact`.
- **FA:** افزودن مایگریشن افزایشی D1 برای نگهداری متادیتای دامنه ۳۹ مخزن و جدول `repo_topology_edges`، ارتقای Go Indexer برای بارگذاری مستقیم توپولوژی ۳۹ مخزن و تولید گراف `ArchitectureGraphV2`، و توسعه `CodeGraphRPC` برای ادغام یال‌های توپولوژی و محاسبه شعاع اثر (Blast Radius) سطح مخزن.

## 2. Verification | اعتبارسنجی
- `cd indexer && go test ./...` (100% PASS)
- `cd gateway && npm test` (100% PASS)
- End-to-end 39-node / cross-repo edge export verified against `../repo-topology/topology`.
