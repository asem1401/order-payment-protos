package provider

import "os"

type EmailSender interface {
	Send(to string, message string) error
}

func NewProvider() EmailSender {
	mode := os.Getenv("PROVIDER_MODE")

	if mode == "REAL" {
		return NewRealSender()
	}

	return NewMockSender()
}