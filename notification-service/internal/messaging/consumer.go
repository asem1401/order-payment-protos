package messaging

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"notification-service/internal/domain"
	"notification-service/internal/provider"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/redis/go-redis/v9"
)

func StartConsumer() {
	var conn *amqp.Connection
	var err error

	for i := 0; i < 10; i++ {
		conn, err = amqp.Dial("amqp://guest:guest@rabbitmq:5672/")
		if err == nil {
			break
		}
		log.Println("Waiting for RabbitMQ...")
		time.Sleep(3 * time.Second)
	}

	if err != nil {
		log.Fatal(err)
	}

	ch, err := conn.Channel()
	if err != nil {
		log.Fatal(err)
	}

	args := amqp.Table{
		"x-dead-letter-exchange":    "dlx.exchange",
		"x-dead-letter-routing-key": "payment.dlq",
	}

	_, err = ch.QueueDeclare(
		"order_created",
		true,
		false,
		false,
		false,
		args, // ✅ ТЕПЕРЬ СОВПАДАЕТ
	)
	if err != nil {
		log.Fatal(err)
	}

	msgs, err := ch.Consume(
		"order_created",
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Notification service is listening...")

	ctx := context.Background()
	rdb := redis.NewClient(&redis.Options{
		Addr: "redis:6379",
	})

	sender := provider.NewProvider()

	for msg := range msgs {
		var event domain.PaymentEvent

		err := json.Unmarshal(msg.Body, &event)
		if err != nil {
			msg.Nack(false, false)
			continue
		}

		key := "processed:" + event.EventID

		exists, _ := rdb.Get(ctx, key).Result()
		if exists == "1" {
			msg.Ack(false)
			continue
		}

		err = sender.Send(event.Email, "Order created!")
		if err != nil {
			msg.Nack(false, false)
			continue
		}

		rdb.Set(ctx, key, "1", time.Hour)
		log.Println("✅ notification sent:", event.Email)

		msg.Ack(false)
	}
}
