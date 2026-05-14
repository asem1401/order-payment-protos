package main

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/redis/go-redis/v9"

	httpHandler "order-service/internal/transport/http"
	"order-service/internal/repository"
)

func main() {
	// 🔥 Redis
	rdb := redis.NewClient(&redis.Options{
		Addr: "redis:6379",
	})

	// 🔥 RabbitMQ (retry)
	var conn *amqp.Connection
	var err error

	for i := 0; i < 10; i++ {
		conn, err = amqp.Dial("amqp://guest:guest@rabbitmq:5672/")
		if err == nil {
			break
		}
		log.Println("Waiting for RabbitMQ...")
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatal("RabbitMQ connection failed")
	}

	ch, err := conn.Channel()
	if err != nil {
		log.Fatal(err)
	}

	// 🔥 DLX
	err = ch.ExchangeDeclare(
		"dlx.exchange",
		"direct",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatal(err)
	}

	// 🔥 очередь (ОДИН РАЗ!)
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
		args,
	)
	if err != nil {
		log.Fatal(err)
	}

	// 🔥 Repo
	repo := repository.NewOrderRepo()

	// 🔥 Handler
	handler := httpHandler.NewHandler(repo, rdb, ch)

	r := gin.Default()

	r.POST("/orders", handler.CreateOrder)
	r.GET("/orders/:id", handler.GetOrder)

	log.Println("Order service running on :8080")
	r.Run(":8080")
}