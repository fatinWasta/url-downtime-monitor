package macos

import (
	"fmt"
	"os/exec"
)

// Notifier implements usecase.AlertNotifier using osascript
type Notifier struct{}

// NewNotifier creates a new macOS notifier
func NewNotifier() *Notifier {
	return &Notifier{}
}

// Notify triggers a macOS system alert
func (n *Notifier) Notify(title, message string) {
	script := fmt.Sprintf("display notification %q with title %q sound name \"Ping\"", message, title)
	cmd := exec.Command("osascript", "-e", script)

	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Printf("Error sending notification: %v\n", err)
		fmt.Printf("Command Output: %s\n", string(output))
	} else {
		fmt.Printf(" [System] Notification sent: %s\n", title)
	}
}
