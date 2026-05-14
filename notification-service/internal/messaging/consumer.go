package messaging

import (
	"context"
	"encoding/json"
	"log"
	"math/rand"
	"time"

	"notification-service/internal/domain"
	"notification-service/internal/provider"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/redis/go-redis/v9"
)

func StartConsumer() {
	conn, err := amqp.Dial("amqp://guest:guest@rabbitmq:5672/")
	if err != nil {
		log.Fatal(err)
	}

	ch, err := conn.Channel()
	if err != nil {
		log.Fatal(err)
	}

	_, err = ch.QueueDeclare(
		"order_created",
		true,
		false,
		false,
		false,
		nil,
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

	log.Println("📡 Notification service is listening...")

	rdb := redis.NewClient(&redis.Options{
		Addr: "redis:6379",
	})

	sender := provider.NewProvider()

	for msg := range msgs {
		go handleMessage(msg, rdb, sender)
	}
}

func handleMessage(
	msg amqp.Delivery,
	rdb *redis.Client,
	sender interface {
		Send(string, string) error
	},
) {
	ctx := context.Background()

	var event domain.PaymentEvent

	err := json.Unmarshal(msg.Body, &event)
	if err != nil {
		msg.Nack(false, false)
		return
	}

	key := "processed:" + event.EventID

	exists, _ := rdb.Get(ctx, key).Result()
	if exists == "1" {
		log.Println("⚠️ duplicate message skipped")
		msg.Ack(false)
		return
	}

	maxRetries := 5
	success := false

	for i := 1; i <= maxRetries; i++ {
		log.Printf("Attempt %d to send email to %s", i, event.Email)

		if rand.Intn(5) != 0 {
			log.Println("❌ failed attempt")
			time.Sleep(time.Second)
			continue
		}

		log.Println("📧 Mock email sent to:", event.Email)
		success = true
		break
	}

	if success {
		rdb.Set(ctx, key, "1", time.Hour)
		log.Println("✅ notification sent:", event.Email)
		msg.Ack(false)
	} else {
		log.Println("💀 message failed after retries")
		msg.Nack(false, false)
	}
}