module github.com/phuchoang2603/refurbished-marketplace/shared/runtime

go 1.27.4

require (
	github.com/XSAM/otelsql v0.44.0
	github.com/lib/pq v1.12.3
	github.com/phuchoang2603/refurbished-marketplace/shared/messaging v0.0.0
	github.com/phuchoang2603/refurbished-marketplace/shared/observe/log v0.0.0
	github.com/phuchoang2603/refurbished-marketplace/shared/observe/metric v0.0.0
	github.com/phuchoang2603/refurbished-marketplace/shared/observe/trace v0.0.0
	github.com/pressly/goose/v3 v3.30.2
	github.com/redis/go-redis/extra/redisotel/v9 v9.24.1
	github.com/redis/go-redis/v9 v9.24.1
	go.opentelemetry.io/otel v1.47.0
	google.golang.org/grpc v1.85.0
)

require (
	github.com/cenkalti/backoff/v5 v5.0.3 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/grpc-ecosystem/grpc-gateway/v2 v2.34.0 // indirect
	github.com/klauspost/compress v1.20.5 // indirect
	github.com/mfridman/interpolate v0.2.0 // indirect
	github.com/pierrec/lz4/v4 v4.1.34 // indirect
	github.com/redis/go-redis/extra/rediscmd/v9 v9.24.1 // indirect
	github.com/twmb/franz-go v1.22.3 // indirect
	github.com/twmb/franz-go/pkg/kmsg v1.15.2 // indirect
	go.opentelemetry.io/auto/sdk v1.2.2 // indirect
	go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc v0.72.0 // indirect
	go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp v1.47.0 // indirect
	go.opentelemetry.io/otel/exporters/otlp/otlptrace v1.47.0 // indirect
	go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp v1.47.0 // indirect
	go.opentelemetry.io/otel/log v1.47.0 // indirect
	go.opentelemetry.io/otel/metric v1.47.0 // indirect
	go.opentelemetry.io/otel/sdk v1.47.0 // indirect
	go.opentelemetry.io/otel/sdk/metric v1.47.0 // indirect
	go.opentelemetry.io/otel/trace v1.47.0 // indirect
	go.opentelemetry.io/proto/otlp v1.11.1 // indirect
	go.uber.org/atomic v1.12.0 // indirect
	go.uber.org/multierr v1.11.0 // indirect
	golang.org/x/net v0.63.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	google.golang.org/genproto/googleapis/api v0.0.0-20261123191846-1e707ab9fbc2 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261123191846-1e707ab9fbc2 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)

replace (
	github.com/phuchoang2603/refurbished-marketplace/shared/auth => ../auth
	github.com/phuchoang2603/refurbished-marketplace/shared/err/dberr => ../err/dberr
	github.com/phuchoang2603/refurbished-marketplace/shared/err/grpcerr => ../err/grpcerr
	github.com/phuchoang2603/refurbished-marketplace/shared/messaging => ../messaging
	github.com/phuchoang2603/refurbished-marketplace/shared/observe/log => ../observe/log
	github.com/phuchoang2603/refurbished-marketplace/shared/observe/metric => ../observe/metric
	github.com/phuchoang2603/refurbished-marketplace/shared/observe/trace => ../observe/trace
	github.com/phuchoang2603/refurbished-marketplace/shared/proto => ../proto
	github.com/phuchoang2603/refurbished-marketplace/shared/testutil/kafka => ../testutil/kafka
	github.com/phuchoang2603/refurbished-marketplace/shared/testutil/postgres => ../testutil/postgres
	github.com/phuchoang2603/refurbished-marketplace/shared/testutil/redis => ../testutil/redis
)
