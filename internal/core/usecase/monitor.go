package usecase

import (
	"encoding/base64"
	"fmt"
	"os"
	"sync"
	"time"

	"downtime-monitor/internal/core/domain"
)

const encodedBanner = "IF8gICBfICBfX19fICAgX18gIF9fIAp8IHwgfCB8fCAgXyBcIHwgIFwvICB8CnwgfCB8IHx8IHwgfCB8fCB8XC98IHwKfCB8X3wgfHwgfF98IHx8IHwgIHwgfAogXF9fXy8gfF9fX18vIHxffCAgfF98CiAgVVJMIERvd250aW1lIE1vbml0b3IKRGVzaWduZWQgJiBCdWlsdCBieSBGYXRpbgo="


// URLChecker defines the interface for checking URL health
type URLChecker interface {
	Check(env domain.Environment) bool
}

// AlertNotifier defines the interface for sending notifications
type AlertNotifier interface {
	Notify(title, message string)
}

// ConfigProvider defines the interface for loading environment configurations
type ConfigProvider interface {
	Load() ([]domain.Environment, error)
}

// MonitorService coordinates health checks and notifications
type MonitorService struct {
	checker  URLChecker
	notifier AlertNotifier
}

// NewMonitorService creates a new instance of MonitorService
func NewMonitorService(checker URLChecker, notifier AlertNotifier) *MonitorService {
	return &MonitorService{
		checker:  checker,
		notifier: notifier,
	}
}

// Start runs the monitoring loop
func (s *MonitorService) Start(envs []domain.Environment, interval time.Duration, stopCh <-chan os.Signal) {
	banner, _ := base64.StdEncoding.DecodeString(encodedBanner)
	fmt.Printf("\n%s\n\n", string(banner))

	stateTracks := make(map[string]bool)
	for _, env := range envs {
		stateTracks[env.Label] = true
	}

	fmt.Printf("🚀 Starting monitor with %d environments...\n", len(envs))
	for _, env := range envs {
		fmt.Printf(" - %s: %s\n", env.Label, env.URL)
	}
	fmt.Println("Press Ctrl+C to stop.")

	// Run initial check
	s.runChecks(envs, stateTracks)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.runChecks(envs, stateTracks)
		case <-stopCh:
			fmt.Println("\n🛑 Shutting down gracefully...")
			return
		}
	}
}

func (s *MonitorService) runChecks(envs []domain.Environment, stateTracks map[string]bool) {
	fmt.Printf("\n[%s] Running health checks...\n", time.Now().Format("15:04:05"))

	results := make(chan domain.HealthResult, len(envs))
	var wg sync.WaitGroup

	for _, env := range envs {
		wg.Add(1)
		go func(e domain.Environment) {
			defer wg.Done()
			isUp := s.checker.Check(e)
			results <- domain.HealthResult{Label: e.Label, Up: isUp}
		}(env)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	for res := range results {
		previousStatus := stateTracks[res.Label]

		if res.Up {
			fmt.Printf(" ✅ %s is UP\n", res.Label)
			if !previousStatus {
				s.notifier.Notify("✅ Recovery Alert", fmt.Sprintf("%s is back online!", res.Label))
				stateTracks[res.Label] = true
			}
		} else {
			fmt.Printf(" ❌ %s is DOWN\n", res.Label)
			if previousStatus {
				s.notifier.Notify("🚨 Downtime Alert", fmt.Sprintf("%s is DOWN and unresponsive!", res.Label))
				stateTracks[res.Label] = false
			}
		}
	}
}
