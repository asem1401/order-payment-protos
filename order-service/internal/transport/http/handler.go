package http

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/redis/go-redis/v9"

	"order-service/internal/domain"
)

type Handler struct {
	repo interface {
		GetByID(id string) *domain.Order
		Save(order domain.Order)
	}
	redis *redis.Client
	mq    *amqp.Channel
}

func NewHandler(r interface {
	GetByID(id string) *domain.Order
	Save(order domain.Order)
}, rdb *redis.Client, mq *amqp.Channel) *Handler {
	return &Handler{
		repo:  r,
		redis: rdb,
		mq:    mq,
	}
}

func (h *Handler) CreateOrder(c *gin.Context) {
	var req struct {
		Amount int64  `json:"amount"`
		Email  string `json:"email"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid"})
		return
	}

	order := domain.Order{
		ID:        fmt.Sprintf("%d", time.Now().UnixNano()),
		Amount:    req.Amount,
		Status:    "CREATED",
		CreatedAt: time.Now(),
	}

	h.repo.Save(order)

	event := domain.PaymentEvent{
		EventID: uuid.New().String(),
		Email:   req.Email,
		OrderID: order.ID,
	}

	body, err := json.Marshal(event)
	if err != nil {
		log.Println("❌ marshal error:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "event error"})
		return
	}

	err = h.mq.Publish(
		"",
		"order_created",
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)

	if err != nil {
		log.Println("❌ publish error:", err)
	} else {
		log.Println("✅ Order event sent to RabbitMQ")
	}

	ctx := context.Background()
	h.redis.Del(ctx, "order:"+order.ID)

	c.JSON(http.StatusOK, gin.H{
		"order_id": order.ID,
		"status":   order.Status,
	})
}

func (h *Handler) GetOrder(c *gin.Context) {
	ctx := context.Background()
	id := c.Param("id")

	val, err := h.redis.Get(ctx, "order:"+id).Result()
	if err == nil {
		c.JSON(http.StatusOK, gin.H{
			"source": "cache",
			"data":   val,
		})
		return
	}

	order := h.repo.GetByID(id)
	if order == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}

	h.redis.Set(ctx, "order:"+id, order.ID, 10*time.Second)

	c.JSON(http.StatusOK, gin.H{
		"source": "db",
		"data":   order,
	})
}