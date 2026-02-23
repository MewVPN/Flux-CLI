package log

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

const (
	colorReset = "\033[0m"
	colorGreen = "\033[32m"
	colorRed   = "\033[31m"
	colorGray  = "\033[90m"
	colorCyan  = "\033[36m"
)

type Level string

const (
	LevelInfo   Level = "info"
	LevelError  Level = "error"
	LevelRemote Level = "remote"
	LevelResult Level = "result"
)

type Event struct {
	Time       string `json:"time"`
	Level      Level  `json:"level"`
	Message    string `json:"message,omitempty"`
	Command    string `json:"command,omitempty"`
	Operation  string `json:"operation,omitempty"`
	Status     string `json:"status,omitempty"`
	Error      string `json:"error,omitempty"`
	DurationMS int64  `json:"duration_ms,omitempty"`
}

var (
	jsonMode bool
	noColor  bool
	mu       sync.Mutex
)

func SetJSONMode(enabled bool) {
	mu.Lock()
	defer mu.Unlock()
	jsonMode = enabled
}

func SetNoColor(disabled bool) {
	mu.Lock()
	defer mu.Unlock()
	noColor = disabled
}

func timestamp() string {
	return time.Now().Format(time.RFC3339)
}

func Info(message string) {
	logEvent(LevelInfo, message, "")
}

func Error(message string) {
	logEvent(LevelError, message, "")
}

func Remote(command string) {
	logEvent(LevelRemote, "", command)
}

func Result(operation string, success bool, err error, duration time.Duration) {
	mu.Lock()
	defer mu.Unlock()

	if !jsonMode {
		return
	}

	status := "success"
	errMsg := ""
	if !success {
		status = "failed"
		if err != nil {
			errMsg = err.Error()
		}
	}

	ev := Event{
		Time:       timestamp(),
		Level:      LevelResult,
		Operation:  operation,
		Status:     status,
		Error:      errMsg,
		DurationMS: duration.Milliseconds(),
	}

	enc := json.NewEncoder(os.Stdout)
	_ = enc.Encode(ev)
}

func logEvent(level Level, message, command string) {
	mu.Lock()
	defer mu.Unlock()

	if jsonMode {
		ev := Event{
			Time:    timestamp(),
			Level:   level,
			Message: message,
			Command: command,
		}
		enc := json.NewEncoder(os.Stdout)
		_ = enc.Encode(ev)
		return
	}

	useColor := !noColor && isTerminal()
	timeShort := time.Now().Format("15:04:05")

	switch level {
	case LevelInfo:
		if useColor {
			fmt.Printf("%s[%s] [INFO]%s %s%s%s\n",
				colorGreen, timeShort, colorReset,
				colorCyan, message, colorReset)
		} else {
			fmt.Printf("[%s] [INFO] %s\n", timeShort, message)
		}

	case LevelError:
		if useColor {
			fmt.Printf("%s[%s] [ERROR]%s %s%s%s\n",
				colorRed, timeShort, colorReset,
				colorRed, message, colorReset)
		} else {
			fmt.Printf("[%s] [ERROR] %s\n", timeShort, message)
		}

	case LevelRemote:
		if useColor {
			fmt.Printf("%s[%s] [REMOTE]%s %s\n",
				colorGray, timeShort, colorReset,
				command)
		} else {
			fmt.Printf("[%s] [REMOTE] %s\n", timeShort, command)
		}
	}
}

func isTerminal() bool {
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}
