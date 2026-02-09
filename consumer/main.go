package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"syscall"

	amqp "github.com/rabbitmq/amqp091-go"
)

type UpdateMessage struct {
	SKU   string   `json:"sku"`
	Price *float64 `json:"price,omitempty"`
	Stock *int     `json:"stock,omitempty"`
}

func main() {
	conn, err := amqp.Dial("amqp://guest:guest@rabbitmq:5672/")
	if err != nil {
		log.Fatalf("failed to connect to rabbitmq: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("failed to open channel: %v", err)
	}
	defer ch.Close()

	ctx := context.Background()
	queues := []string{"price_updates", "stock_updates"}

	for _, q := range queues {
		if _, err := ch.QueueDeclare(q, true, false, false, false, nil); err != nil {
			log.Fatalf("failed to declare queue %s: %v", q, err)
		}

		msgs, err := ch.ConsumeWithContext(ctx, q, "", true, false, false, false, nil)
		if err != nil {
			log.Fatalf("failed to register consumer for %s: %v", q, err)
		}

		go func(queue string, deliveries <-chan amqp.Delivery) {
			for d := range deliveries {
				var m UpdateMessage
				if err := json.Unmarshal(d.Body, &m); err != nil {
					log.Printf("error decoding message from %s: %v", queue, err)
					continue
				}

				if m.Price != nil {
					log.Printf("[%s] SKU %s price updated -> %.2f", queue, m.SKU, *m.Price)
				}
				if m.Stock != nil {
					log.Printf("[%s] SKU %s stock updated -> %d", queue, m.SKU, *m.Stock)
				}
			}
		}(q, msgs)
	}

	log.Println("Consumer started. Waiting for messages...")

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	<-sigs

	log.Println("Shutting down consumer")
}