# macOS URL Downtime Monitor

<img width="381" height="272" alt="Screenshot 2026-04-26 at 20 27 47" src="https://github.com/user-attachments/assets/83b923c5-95ba-487e-a413-76630e9d59a2" />

A lightweight, concurrent command-line tool written in Go that monitors the health of various web environments (PROD, QA, UAT) and triggers native macOS notifications when a site goes down or recovers.

This project was built as a learning exercise for Go, demonstrating concurrency (Goroutines/Channels), JSON parsing, CLI flag handling, system command execution (`osascript`), and graceful shutdowns.

## Features

*   **Native macOS Alerts:** Uses built-in `osascript` to trigger desktop notifications without heavy third-party UI libraries.
*   **High Performance:** Checks all configured URLs concurrently using Goroutines.
*   **Smart State Tracking:** Only alerts you on *state changes* (e.g., UP -> DOWN), preventing notification spam.
*   **Resilience:** Includes customizable timeouts and automatic retries (up to 3 times) to handle temporary network blips.
*   **Flexible Configuration:** Load URLs via a `config.json` file, CLI flags, or a combination of both.
*   **Standalone Binary:** Compiles into a single, dependency-free binary you can run anywhere on your Mac.

---

## 🚀 Getting Started

### 1. Build the Binary
You can run the source code directly using `go run cmd/monitor/main.go`, but it is highly recommended to build the binary for speed and portability.

```bash
# Build the binary
go build -o monitor ./cmd/monitor

# Make it executable (optional, Go usually handles this)
chmod +x monitor
```

### 2. Configuration (`config.json`)
By default, the tool looks for a `config.json` file in the same directory. You can create one with the environments you want to track:

```json
[
  {
    "label": "PROD",
    "url": "https://example.com"
  },
  {
    "label": "QA",
    "url": "https://qa.example.com"
  }
]
```

### 3. Run the Monitor
Run the tool using the default config file:
```bash
./monitor
```

---

## 🛠️ Advanced Usage

### Customizing the Check Interval
Use the `-interval` flag to change how often the checks run (default is `1m`).
```bash
./monitor -interval 30s
```

### Using a Specific Config File
If you have multiple projects, you can point the tool to a specific JSON file:
```bash
./monitor -config project_alpha.json
```

### Using Command Line Flags (No JSON required)
You can completely bypass the JSON file and pass environments directly via the CLI using the `-env` flag (`Label=URL`). You can use this flag multiple times.
```bash
./monitor -env LOCAL=http://localhost:8080 -env STAGING=https://staging.example.com
```

### Mixing JSON and CLI Flags
You can combine both methods. The tool will merge the URLs from your config file with any passed via the CLI.
```bash
./monitor -config default.json -env TEMPORARY_TEST=http://localhost:3000
```

---

## 🛑 Stopping the Monitor
The tool runs continuously until you stop it. To stop the monitor gracefully, press:
**`Ctrl + C`**

## Running in the Background
If you want to keep the monitor running while you close your terminal, you can use `nohup`:
```bash
nohup ./monitor > monitor.log 2>&1 &
```
To stop a background process, use `pkill -f monitor`.
