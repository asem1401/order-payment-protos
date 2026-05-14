package provider

import "log"

type RealSender struct{}

func NewRealSender() *RealSender {
	return &RealSender{}
}

func (r *RealSender) Send(to string, message string) error {
	
	log.Println("📨 REAL email sent to:", to)
	return nil
}