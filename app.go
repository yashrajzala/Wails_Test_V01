package main

import (
	"context"
	"log"

	mqtt "Test_V01/mqtt"

	mqttlib "github.com/eclipse/paho.mqtt.golang"
)

// App struct represents the main application
type App struct {
	ctx        context.Context
	mqttClient mqttlib.Client // MQTT client reference for modular scalability
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// Initialize MQTT client using modular, bulletproof function
	client, err := mqtt.StartMQTTClient()
	if err != nil {
		// Log error and continue gracefully (no bloat, no unnecessary printing)
		log.Printf("WARNING: MQTT client initialization failed: %v", err)
		// Application continues to work without MQTT functionality
		return
	}

	a.mqttClient = client
	log.Println("MQTT: Client started successfully")
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return "Hello " + name + ", It's show time!"
}
