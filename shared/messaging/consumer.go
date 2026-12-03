package messaging

import (
	"context"
	"fmt"
	"strings"

	sharedlog "github.com/phuchoang2603/refurbished-marketplace/shared/observe/log"

	sharedtrace "github.com/phuchoang2603/refurbished-marketplace/shared/observe/trace"

	"github.com/twmb/franz-go/pkg/kgo"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"golang.org/x/sync/errgroup"
)

type KafkaMessage struct {
	Topic     string
	Partition int32
	Offset    int64
	Value     []byte
	Headers   map[string]string
}

func KafkaMessageID(m KafkaMessage) string {
	return fmt.Sprintf("%s/%d/%d", m.Topic, m.Partition, m.Offset)
}

type KafkaHandler func(ctx context.Context, msg KafkaMessage) error

type KafkaConsumerConfig struct {
	BootstrapServers []string
	GroupID          string
	Topics           []string
	// TracerName scopes consumer process spans; empty uses "kafka-consumer".
	TracerName string
}

type consumerClient interface {
	PollFetches(context.Context) kgo.Fetches
	CommitUncommittedOffsets(context.Context) error
	Close()
}

type KafkaConsumer struct {
	client     consumerClient
	handler    KafkaHandler
	tracerName string
}

func NewKafkaConsumer(cfg KafkaConsumerConfig, h KafkaHandler) (*KafkaConsumer, error) {
	if len(cfg.BootstrapServers) == 0 || cfg.GroupID == "" || len(cfg.Topics) == 0 || h == nil {
		return nil, fmt.Errorf("bootstrapServers, groupID, topics and handler are required")
	}

	cl, err := kgo.NewClient(
		kgo.SeedBrokers(cfg.BootstrapServers...),
		kgo.ConsumerGroup(cfg.GroupID),
		kgo.ConsumeTopics(cfg.Topics...),
		kgo.Balancers(kgo.RangeBalancer()),
		kgo.DisableAutoCommit(),
	)
	if err != nil {
		return nil, err
	}
	name := cfg.TracerName
	if name == "" {
		name = "kafka-consumer"
	}
	return &KafkaConsumer{client: cl, handler: h, tracerName: name}, nil
}

func (c *KafkaConsumer) Close() {
	if c.client != nil {
		c.client.Close()
	}
}

func RunConsumer(ctx context.Context, cfg KafkaConsumerConfig, h KafkaHandler) error {
	consumer, err := NewKafkaConsumer(cfg, h)
	if err != nil {
		return err
	}
	defer consumer.Close()
	sharedlog.Info("kafka consumer started", "topics", strings.Join(cfg.Topics, ","), "group", cfg.GroupID)
	return consumer.Run(ctx)
}

func (c *KafkaConsumer) Run(ctx context.Context) error {
	for {
		fetches := c.client.PollFetches(ctx)
		if fetches.IsClientClosed() {
			return nil
		}
		if err := fetches.Err(); err != nil {
			return err
		}
		if fetches.Empty() {
			continue
		}

		g, gctx := errgroup.WithContext(ctx)
		fetches.EachPartition(func(p kgo.FetchTopicPartition) {
			g.Go(func() error {
				for _, r := range p.Records {
					headers := headersFromRecord(r)
					msgCtx := sharedtrace.ContextFromHeaders(gctx, headers)
					msgCtx, span := sharedtrace.Tracer(c.tracerName).Start(
						msgCtx, "messaging process "+r.Topic,
						trace.WithSpanKind(trace.SpanKindConsumer),
						trace.WithAttributes(
							attribute.String("messaging.system", "kafka"),
							attribute.String("messaging.destination.name", r.Topic),
							attribute.String("messaging.operation.type", "process"),
							attribute.Int("messaging.kafka.offset", int(r.Offset)),
							attribute.Int("messaging.kafka.destination.partition", int(r.Partition)),
						),
					)
					err := c.handler(msgCtx, KafkaMessage{
						Topic: r.Topic, Partition: r.Partition, Offset: r.Offset, Value: r.Value, Headers: headers,
					})
					if err != nil {
						span.RecordError(err)
						span.SetStatus(codes.Error, err.Error())
						sharedlog.ErrorContext(
							msgCtx, "kafka message handler failed",
							"topic", r.Topic,
							"partition", r.Partition,
							"offset", r.Offset,
							"err", err,
						)
					}
					span.End()
					if err != nil {
						return err
					}
				}
				return nil
			})
		})
		if err := g.Wait(); err != nil {
			return fmt.Errorf("process kafka batch: %w", err)
		}
		if err := c.client.CommitUncommittedOffsets(ctx); err != nil {
			return fmt.Errorf("commit kafka batch: %w", err)
		}
	}
}

func headersFromRecord(r *kgo.Record) map[string]string {
	if r == nil || len(r.Headers) == 0 {
		return nil
	}
	out := make(map[string]string, len(r.Headers))
	for _, h := range r.Headers {
		out[h.Key] = string(h.Value)
	}
	return out
}
