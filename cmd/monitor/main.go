package main

import (
	"fmt"
	"os"
	"os/signal"
	"time"

	"downtime-monitor/internal/adapters/config"
	"downtime-monitor/internal/core/usecase"
	"downtime-monitor/internal/infrastructure/http"
	"downtime-monitor/internal/infrastructure/macos"
)

func main() {
	// 1. Initialize Adapters
	configProvider := config.NewProvider()
	configProvider.Parse()

	// 2. Load Configuration
	envs, err := configProvider.Load()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		configProvider.Usage()
		os.Exit(1)
	}

	// 3. Initialize Infrastructure
	checker := http.NewChecker(5*time.Second, 3)
	notifier := macos.NewNotifier()

	// 4. Initialize Use Case (Service)
	monitorService := usecase.NewMonitorService(checker, notifier)

	// 5. Set up OS signal handling for graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)

	// 6. Start the Monitor
	monitorService.Start(envs, configProvider.Interval, stop)
}
