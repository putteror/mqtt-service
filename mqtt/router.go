package mqtt

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"

	mqttPaho "github.com/eclipse/paho.mqtt.golang"
	"github.com/putteror/mqtt-services/mqtt/handler"
) // สมมติว่าใช้ Paho

type MQTTRouter struct {
	DefaultHandler *handler.DefaultHandler // Access Control Device Handler
	// ... อาจมี Handler อื่น ๆ อีก
}

func NewMQTTRouter(
	defaultHandler *handler.DefaultHandler,
	// ... อาจมี Handler อื่น ๆ อีก
) *MQTTRouter {
	return &MQTTRouter{
		DefaultHandler: defaultHandler,
	}
}

func (h *MQTTRouter) CallbackMessage(client mqttPaho.Client, msg mqttPaho.Message) {
	log.Printf("[HANDLER] Message received on topic: %s", msg.Topic())

	var payload interface{}
	var topic string = msg.Topic()

	err := json.Unmarshal(msg.Payload(), &payload)
	if err != nil {
		log.Printf("ERROR unmarshalling JSON: %v", err)
		return
	}

	h.RouteHandler(client, topic, payload)
}

func (h *MQTTRouter) RouteHandler(client mqttPaho.Client, topic string, payload interface{}) {

	parts := strings.Split(topic, "/")
	if len(parts) < 2 {
		fmt.Printf("Error: Invalid topic format: %s\n", topic)
		return
	}

	resource := parts[0]
	action := parts[1]
	itemId := ""

	if len(parts) > 2 {
		itemId = parts[2]
	}

	switch resource {
	case "default":
		h.routeDefaultAction(client, itemId, action, payload)
	default:
		fmt.Printf("Warning: Unknown resource type: %s in topic %s\n", resource, topic)
	}
}

func (h *MQTTRouter) routeDefaultAction(client mqttPaho.Client, itemId string, action string, payload interface{}) {

	switch action {
	case "get":
		h.DefaultHandler.GetInfo(client, itemId, payload)
	default:
		fmt.Printf("Warning: Unknown action for user: %s\n", action)
	}
}
