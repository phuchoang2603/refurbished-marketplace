## Why

Marketplace runs five single-instance CNPG clusters in dev, one per service database. Each carries its own pods, storage and memory limit, and the per-service owner roles each hold REPLICATION so that Debezium can stream their outboxes. The consolidated layout puts all five databases in `marketplace-db`, which changes the Argo-managed Cluster contract the platform spec describes.

## What Changes

- Deploy one `marketplace-db` Cluster with one database and owner role per service, sized from the summed per-service peak working set (limit 896Mi, `shared_buffers` 224MB) and `max_connections` 200.
- Give each Debezium connector its own replication-only `<service>_cdc` role. The owner roles lose REPLICATION.
- Create `dbz_publication` and grant SELECT to the CDC role from each service migration; Debezium stops autocreating publications.
- **BREAKING**: the marketplace Cluster is no longer per service. Dev data is not migrated.

## Non-goals

- Merging the platform or gateway databases, or the Kafka clusters.
- Updating the durable `argocd-gitops` spec before this change is archived.

## Impact

- `infra/charts/refurbished-marketplace` (databases, secrets, values), `infra/charts/kafka` (connector secrets and publication mode), and the five service migrations.
- `docs/diagrams/architecture.json` and `architecture.svg` still show per-service databases; see the deferred task in `tasks.md`.
