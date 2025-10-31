package main

import (
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/putteror/mqtt-services/mqtt"
	"github.com/putteror/mqtt-services/mqtt/handler"
)

type SensorData struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	Value     float64   `json:"value"`
	Unit      string    `json:"unit"`
}

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Println("Note: Error loading .env file. Proceeding with system environment variables.")
	}

	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
	clientID := os.Getenv("CLIENT_ID")
	println(clientID)
	brokerAddress := os.Getenv("BROKER_ADDRESS")
	brokerPortStr := os.Getenv("BROKER_PORT")
	brokerPort, err := strconv.Atoi(brokerPortStr)
	if err != nil {
		log.Fatalf("Invalid value for BROKER_PORT ('%s'). Must be an integer. Error: %v", brokerPortStr, err)
	}
	client := mqtt.ConnectBroker(brokerAddress, brokerPort, clientID)

	topics := map[string]byte{
		"default/#": byte(1), // QoS 1
	}

	router := mqtt.MQTTRouter{
		DefaultHandler: &handler.DefaultHandler{},
	}

	mqtt.SubscribeMultiple(client, topics, router.CallbackMessage)

	//////////////////////////////////////
	// Create channel for wait signal ////
	//////////////////////////////////////
	stopCh := make(chan os.Signal, 1)

	signal.Notify(stopCh, syscall.SIGINT, syscall.SIGTERM)

	log.Println("---------------------------------------------------------")
	log.Println("[INFO] Service is running and listening for MQTT messages.")
	log.Println("       Press Ctrl+C to initiate graceful shutdown.")
	log.Println("---------------------------------------------------------")

	// 3.2 บล็อกการทำงาน และรอ Signal
	<-stopCh // Program still here until receive signal ( ex. ctrl+c )

	log.Println("[SHUTDOWN] Initiating graceful shutdown...")
	client.Disconnect(250)
	log.Println("[SHUTDOWN] MQTT Client disconnected. Application closed.")
}
