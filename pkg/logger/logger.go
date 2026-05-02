package logger

import (
	"fmt"

	"github.com/kaankarakoc42/taskforge-sdk/pkg/executor"
)

// ConsoleLogger writes prefixed lines to stdout via fmt.Println.
type ConsoleLogger struct{}

// NewConsoleLogger returns a TaskLogger backed by stderr/stdout prefixes.
func NewConsoleLogger() executor.TaskLogger {
	return ConsoleLogger{}
}

func (ConsoleLogger) Info(msg string) {
	fmt.Println("[INFO] " + msg)
}

func (ConsoleLogger) Error(msg string) {
	fmt.Println("[ERROR] " + msg)
}

func (ConsoleLogger) Debug(msg string) {
	fmt.Println("[DEBUG] " + msg)
}
