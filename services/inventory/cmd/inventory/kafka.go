package main

import (
	"context"

	"github.com/phuchoang2603/refurbished-marketplace/services/inventory/internal/service"
	"github.com/phuchoang2603/refurbished-marketplace/shared/messaging"
)

func runReservationConsumer(ctx context.Context, svc *service.Service, bootstrap []string, groupID string) error {
	return messaging.RunConsumer(ctx, messaging.KafkaConsumerConfig{
		BootstrapServers: bootstrap,
		GroupID:          groupID,
		Topics: []string{
			messaging.EventTypeCheckoutPrepare,
			messaging.EventTypeCheckoutCancelStock,
			messaging.EventTypeCheckoutCommitStock,
		},
		TracerName: "inventory",
	}, svc.HandleCheckoutCommand)
}

func runProductCreatedConsumer(ctx context.Context, svc *service.Service, bootstrap []string, groupID string) error {
	return messaging.RunConsumer(ctx, messaging.KafkaConsumerConfig{
		BootstrapServers: bootstrap,
		GroupID:          groupID,
		Topics:           []string{messaging.EventTypeProductCreated},
		TracerName:       "inventory",
	}, svc.KafkaProductCreatedHandler())
}
