## MODIFIED Requirements

### Requirement: Marketplace release owns databases

The marketplace Helm release SHALL deploy one CNPG Cluster, `marketplace-db`, as an Argo-managed resource. It SHALL host one database and one owner role per service that uses Postgres, and each Debezium connector SHALL authenticate as that service's replication-only CDC role. The release SHALL NOT render a per-service Cluster or a `products-db` Cluster. The repository SHALL NOT apply remaining databases out-of-band to protect them from `tilt down`.

#### Scenario: Cluster syncs with the chart

- **WHEN** the marketplace Application syncs
- **THEN** the `marketplace-db` Cluster and its Database resources are applied from the chart templates, and no per-service Cluster is rendered

#### Scenario: Owner roles cannot replicate

- **WHEN** the marketplace Cluster is rendered
- **THEN** only the `<service>_cdc` roles have `replication: true`
