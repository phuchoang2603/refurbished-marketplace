# Secrets

The marketplace has no secret store. The `refurbished-marketplace` and `meilisearch` charts render External Secrets `Password` generators in namespace `marketplace`, and each generator feeds an `ExternalSecret` with `refreshInterval: "0"`. A generated value is created once and is never rewritten by a refresh.

| Secret                   | Keys                   | Generated value                                                            |
| ------------------------ | ---------------------- | -------------------------------------------------------------------------- |
| `<service>-app`          | `username`, `password` | 32-character owner password for the service's database in `marketplace-db` |
| `<service>-runtime`      | `username`, `password` | 32-character password for the restricted runtime role                      |
| `<service>-cdc`          | `username`, `password` | 32-character password for the replication-only Debezium role               |
| `users-auth`             | `JWT_SECRET`           | 64-character signing key read by web, users and checkout                   |
| `meilisearch-master-key` | `MEILI_MASTER_KEY`     | 64-character master key read by Meilisearch and search                     |

Kafka listeners are unauthenticated inside the namespace and add no KafkaUser. Ambient mTLS protects transport.

Useful checks:

```bash
kubectl get password,externalsecret -n marketplace
kubectl get secret users-auth meilisearch-master-key -n marketplace
```

Platform credentials such as the Cloudflare tunnel token live in the `talos-proxmox` Doppler project and are not part of this repository.
