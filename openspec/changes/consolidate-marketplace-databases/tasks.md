## 1. Chart and services

- [x] 1.1 Render one `marketplace-db` Cluster with five databases and owner, runtime and CDC roles.
- [x] 1.2 Remove REPLICATION from owner roles and generate `<service>-cdc` credentials.
- [x] 1.3 Publish each outbox from its service migration and point each Debezium connector at its CDC secret.
- [x] 1.4 Size `marketplace-db` at 896Mi with `shared_buffers` 224MB and `max_connections` 200.

## 2. Documentation

- [ ] 2.1 DEFERRED: update `docs/diagrams/architecture.json` to show one marketplace-db box with five service databases and the checkout account projection in `checkout_db`, then regenerate `architecture.svg`. The repo has no SVG generator, so the diagram is not regenerated in this change.

## 3. Verification in dev

- [ ] 3.1 Confirm each connector authenticates as `<service>_cdc`, streams its outbox, and that `dbz_publication` exists in each database.
- [ ] 3.2 Watch marketplace-db logs for "too many clients" during a rollout with `max_connections` 200.
- [ ] 3.3 Confirm the Kafka entity operators, Connect and the four services still reach ports 9092 and 9093 under the listener policy.
- [ ] 3.4 Compare the marketplace-db working set with the 896Mi limit after a day of traffic.

## 4. Archive

- [ ] 4.1 Sync the delta into `openspec/specs/argocd-gitops/spec.md` and archive this change after section 3 is done.
