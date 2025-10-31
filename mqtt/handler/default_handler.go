package handler

import (
	"log"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type DefaultHandler struct {
}

func (h *DefaultHandler) GetInfo(client mqtt.Client, itemId string, payload interface{}) {
	log.Printf("Default Handler - GET INFO id: %s | paylaod: %s\n", itemId, payload)
	// ตรรกะสำหรับข้อความที่ไม่ถูกจัดการ
}
