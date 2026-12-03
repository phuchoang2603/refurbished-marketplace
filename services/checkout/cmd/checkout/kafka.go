package main

import (
	"context"

	"github.com/phuchoang2603/refurbished-marketplace/shared/messaging"
)

var resultTopics = []string{
	messaging.EventTypeCheckoutOrderCreated,
	messaging.EventTypeCheckoutOrderRejected,
	messaging.EventTypeCheckoutStockReserved,
	messaging.EventTypeCheckoutStockRejected,
	messaging.EventTypeCheckoutStockReleased,
	messaging.EventTypeCheckoutStockCommitted,
	messaging.EventTypeCheckoutOrderFinalized,
}

func runCheckoutResultConsumer(ctx context.Context, handler messaging.KafkaHandler, brokers []string, groupID string) error {
	return messaging.RunConsumer(ctx, messaging.KafkaConsumerConfig{
		BootstrapServers: brokers,
		GroupID:          groupID,
		Topics:           resultTopics,
		TracerName:       "checkout",
	}, handler)
}
