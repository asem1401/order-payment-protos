package provider

import (
	"errors"
	"log"
	"math/rand"
	"time"
)

type MockSender struct{}

func NewMockSender() *MockSender {
	return &MockSender{}
}

func (m *MockSender) Send(to string, message string) error {
	// 🔥 имитация задержки
	time.Sleep(2 * time.Second)

	// 🔥 случайная ошибка (30%)
	if rand.Intn(10) < 3 {
		return errors.New("simulated failure")
	}

	log.Println("📧 Mock email sent to:", to)
	return nil
}