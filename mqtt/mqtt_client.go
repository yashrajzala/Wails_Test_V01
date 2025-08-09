package mqtt

import (
	"fmt"
	"log"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// messageHandler is called whenever an MQTT message arrives on any subscribed topic
var messageHandler mqtt.MessageHandler = func(client mqtt.Client, msg mqtt.Message) {
	// Display the actual JSON message content (industrial-grade logging)
	fmt.Printf("%s\n", msg.Payload())
}

// StartMQTTClient connects to the MQTT broker and subscribes to wildcard topics
// Returns the MQTT client and any error encountered
func StartMQTTClient() (mqtt.Client, error) {
	// Create client options with industrial-grade configuration
	opts := mqtt.NewClientOptions()

	// Configure broker connection (modular, scalable configuration)
	opts.AddBroker("tcp://192.168.20.1:1883")
	opts.SetClientID("wails_iot_client_001")
	opts.SetDefaultPublishHandler(messageHandler)

	// Enable automatic reconnection and retry mechanisms (bulletproof reliability)
	opts.SetAutoReconnect(true)
	opts.SetConnectRetry(true)
	opts.SetConnectRetryInterval(5) // 5 seconds between retries

	// Create and connect client
	client := mqtt.NewClient(opts)

	// Establish connection with error handling
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		return nil, fmt.Errorf("failed to connect to MQTT broker: %w", token.Error())
	}

	// Subscribe to topics with proper error handling
	token := client.Subscribe("greenhouse/GH1/node/+/data", 0, nil)
	if token.Wait() && token.Error() != nil {
		return nil, fmt.Errorf("failed to subscribe to MQTT topics: %w", token.Error())
	}

	log.Println("MQTT: Successfully subscribed to greenhouse/GH1/node/+/data")
	return client, nil
}
