package mqtt

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	mqttPaho "github.com/eclipse/paho.mqtt.golang"
)

func defaultCallback(client mqttPaho.Client, msg mqttPaho.Message) {
	fmt.Printf("default callback")
}

func ConnectBroker(brokerAddress string, brokerPort int, clientID string) mqttPaho.Client {
	opts := mqttPaho.NewClientOptions()
	opts.AddBroker(fmt.Sprintf("tcp://%s:%d", brokerAddress, brokerPort))
	opts.SetClientID(clientID)
	opts.SetDefaultPublishHandler(defaultCallback) // ตั้งค่า Handler สำหรับข้อความที่เข้ามา
	opts.SetPingTimeout(60 * time.Second)
	opts.SetConnectRetry(true)

	client := mqttPaho.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatalf("Error connecting to MQTT Broker: %v", token.Error())
	}
	log.Printf("[CLIENT %s] Connected successfully to MQTT Broker: %s:%d", clientID, brokerAddress, brokerPort)
	return client
}

/*
	QOS
	1 : send and forgot
	2 : send again if not answer
	3 : handshake for make sure to send one time
*/

func Subscribe(client mqttPaho.Client, topic string) {
	token := client.Subscribe(topic, 1, nil)
	token.Wait()
	if token.Error() != nil {
		log.Fatalf("Error subscribing to topic %s: %v", topic, token.Error())
	}
	log.Printf("[SUBSCRIBER] Subscribed to topic: %s", topic)
}

func SubscribeMultiple(client mqttPaho.Client, topics map[string]byte, handler mqttPaho.MessageHandler) {
	log.Printf("[SUBSCRIBER] Subscribing to %d topics...", len(topics))
	if handler == nil {
		token := client.SubscribeMultiple(topics, handler)
		if token.Wait() && token.Error() != nil {
			log.Fatalf("Error subscribing to multiple topics: %v", token.Error())
		}

		log.Println("[SUBSCRIBER] Subscribed successfully to the following topics:")
		for topic, qos := range topics {
			log.Printf("  - %s (QoS %d)", topic, qos)
		}

	} else {
		token := client.SubscribeMultiple(topics, handler)

		if token.Wait() && token.Error() != nil {
			log.Fatalf("Error subscribing to multiple topics: %v", token.Error())
		}

		log.Println("[SUBSCRIBER] Subscribed successfully to the following topics:")
		for topic, qos := range topics {
			log.Printf("  - %s (QoS %d)", topic, qos)
		}
	}
}

func Publish(client mqttPaho.Client, topic string, data interface{}) {
	payload, err := json.Marshal(data)
	if err != nil {
		log.Printf("ERROR marshalling JSON: %v", err)
		return
	}

	qos := byte(1)
	token := client.Publish(topic, qos, false, payload)

	if token.WaitTimeout(10 * time.Second) {
		if token.Error() != nil {
			log.Printf("!! FATAL PUBLISH ERROR !! Topic: %s, QoS: %d. Error: %v, Payload: %s",
				topic, qos, token.Error(), string(payload))
		} else {
			log.Printf("[PUBLISHER] SUCCESS. Topic: %s, QoS: %d", topic, qos)
		}
	} else {
		log.Printf("!! PUBLISH TIMEOUT !! Topic: %s, QoS: %d. Did not receive ACK within timeout.", topic, qos)
	}
}
