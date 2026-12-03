# Catalog, inventory, and search

Products persists listings and a ProductCreated outbox row in CNPG PostgreSQL. Debezium PostgreSQL CDC publishes `products.created`. Inventory consumes that topic in `inventory-product-created`. Search consumes the same topic in `search-product-created` and upserts catalog fields into Meilisearch. The two consumer groups are independent.

## Ownership

- Products owns listing identity, name, description, price, merchant, category and condition in PostgreSQL `products_db.public.products`. Requested initial quantity is creation intent carried in the event, not live catalog stock. Products does not query Meilisearch or consume Kafka.
- Inventory Postgres owns available/reserved quantity, reservations, seed intent, inbox, and outbox. Web calls stock reads, and Checkout drives reservations through Kafka commands; products never calls inventory.
- Search owns the storefront catalog projection: Kafka consume, Meilisearch upsert, and gRPC `SearchProducts`. It does not persist listings or stock and does not rebuild from PostgreSQL.
- Cart Redis owns displayed product snapshots and requested cart quantities.
- Meilisearch is the browse/seller-list read model, never the checkout source of truth.

## Creation and durable publication

Web sends catalog fields and explicit non-negative initial quantity to CreateProduct. Category must be `phone`, `laptop`, `tablet`, `accessory`, `headphones`, `smartwatch`, `game_console` or `camera`; condition must be `excellent`, `good` or `fair`. Both persist in listings, reads and ProductCreated. Missing quantity is invalid; explicit zero is valid. Products commits the listing and a `products_outbox` row atomically in a PostgreSQL transaction. Debezium watches that table and publishes ProductCreated to `products.created`, keyed by product id. Never save the listing and then rely on a separate best-effort Kafka publish from the products process.

The event contains a stable event id, schema version, occurrence time, product id, initial product version, catalog fields, and explicit initial quantity. Outbox retries retain the same event identity.

Inventory consumes the event in `inventory-product-created`, separate from reservation/payment consumption, validates it, and commits inbox identity and initial stock in one transaction before acknowledging it. Search consumes the same event in `search-product-created` and upserts catalog fields (`id`, name, description, price, merchant, created_at). It does not index `initial_qty`. CreateProduct does not wait for the index upsert. There is no search-projection rebuild/backfill path; a wiped cluster fills the index from new ProductCreated events.

```mermaid
flowchart LR
  W["Web"]
  P["Products"]
  C[("PostgreSQL products and products-outbox")]
  K["Kafka products.created"]
  I["Inventory"]
  L[("Stock and inventory inbox")]
  S["Search"]
  M[("Meilisearch listings")]
  W -->|"CreateProduct with initial quantity"| P
  P -->|"One PostgreSQL transaction"| C
  C -->|"Debezium PostgreSQL CDC ProductCreated"| K
  K -->|"inventory-product-created"| I
  I -->|"One transaction"| L
  K -->|"search-product-created"| S
  S --> M
  W -->|"SearchProducts browse, text query, seller list"| S
  W -->|"GetProductByID"| P
  W -->|"GetStock"| I
```

```mermaid
sequenceDiagram
  participant B as Browser
  participant W as Web
  participant P as Products
  participant D as PostgreSQL catalog
  participant K as Kafka
  participant I as Inventory
  participant S as Search
  B->>W: Create listing plus explicit initial quantity
  W->>P: CreateProduct
  P->>D: Commit listing and ProductCreated atomically
  D-->>P: Committed
  P-->>W: Listing identity
  W-->>B: Listing created; availability processing
  D-->>K: CDC publishes ProductCreated
  par Inventory group
    K->>I: ProductCreated
    I->>I: Commit inbox and stock seed
  and Search group
    K->>S: ProductCreated
    S->>S: Upsert catalog fields in Meilisearch
  end
```

Broker or consumer downtime may delay stock readiness or browse visibility, but committed listing creation succeeds. Failed catalog/outbox persistence fails creation and rolls back both. Search lag does not stall inventory or products.

## Browse vs PDP

Public `/` and `/products` call search `SearchProducts`. An empty `q` browses; a non-empty `q` is a text query against indexed name and description. Public catalog pages show 20 listings; `page` selects a positive page number, and next/previous links preserve `q`. A one-hit lookahead determines whether another page exists. Typing in the catalog box GETs `/products/suggest` (two or more characters, at most eight hits) for name suggestions; the results grid updates when the search form is submitted (Enter). Seller `/seller/products` calls `SearchProducts` with the authenticated merchant filter. Browse and seller cards show catalog fields only (no live stock). If search or Meilisearch is down, web shows a localized catalog unavailable page and does not fall back to a PostgreSQL listing scan.

Product detail stays on products `GetProductByID` plus inventory `GetStock`. A missing stock row means initialization is pending, a transport failure means availability is unavailable, and an existing row with zero available quantity means out of stock. Do not collapse these into zero. Disable purchase controls while availability is pending or unavailable.

Add-to-cart copies the displayed name/price snapshot. Cart quantity changes reuse that snapshot and cart reads do not hydrate products or stock. Web re-batches products for authoritative prices and grading, then submits Checkout’s durable intent. Checkout reserves inventory before creating the gateway payment. A checkout that reaches inventory before initialization fails safely and does not open payment.

```mermaid
sequenceDiagram
  participant B as Browser
  participant W as Web
  participant S as Search
  participant P as Products
  participant I as Inventory
  participant C as Cart Redis
  B->>W: GET catalog optional q
  W->>S: SearchProducts empty or text query
  W-->>B: Catalog cards without stock
  B->>W: GET product detail
  W->>P: GetProductByID
  W->>I: GetStock
  W-->>B: Catalog and ready, pending, or unavailable stock
  B->>W: Add to cart with displayed snapshot
  W->>C: AddCartItem name, price, quantity
  B->>W: Checkout selected merchant
  W->>P: GetProductsByIDs for current prices
  Note over W,I: Checkout sends the prepare command; hosted payment opens only after a durable reserve result
```

## Later follow-up

`InventoryUpdated` / live quantity in Meilisearch, catalog update/delete events, and a PostgreSQL rebuild path are out of this change. Create-only indexing means edits and deletes will not update the projection until those events exist. Seller-list text search and shopper sort/facets are also out.

## Deployment and verification

Products uses database `products_db` in CNPG `marketplace-db` with owner Secret `products-app` for its Goose migration init container and restricted runtime Secret `products-runtime`. The cutover starts an empty catalog; existing MongoDB listings are not imported. Search dials `catalog-meilisearch:7700` with the generated `MEILI_MASTER_KEY` and waits on unauthenticated `/health`. Kafka Connect runs the PostgreSQL `products-postgres-outbox` connector on `public.products_outbox` in `products_db`. Inventory uses `inventory_db` in `marketplace-db` and keeps its Postgres outbox connector. Preserve event identity and tracing metadata.

For the fresh cutover, pause products, search and the catalog CDC connector; clear the retained `products.created` topic and the Meilisearch catalog projection before resuming consumers so old catalog events cannot recreate deleted listings in search. Build and pin the PostgreSQL-capable products and Connect images before syncing the changed workloads. Apply the updated production root manifest to remove its inline MongoDB application entry. Remove the platform MongoDB operator only after the catalog MongoDB resources have been deleted.
