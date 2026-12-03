package main

import (
	"context"

	"github.com/phuchoang2603/refurbished-marketplace/services/search/internal/service"
	"github.com/phuchoang2603/refurbished-marketplace/shared/messaging"
)

func runProductCreatedConsumer(ctx context.Context, svc *service.Service, bootstrap []string, groupID string) error {
	return messaging.RunConsumer(ctx, messaging.KafkaConsumerConfig{
		BootstrapServers: bootstrap,
		GroupID:          groupID,
		Topics:           []string{messaging.EventTypeProductCreated},
		TracerName:       "search",
	}, svc.KafkaProductCreatedHandler())
}
