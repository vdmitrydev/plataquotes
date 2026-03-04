package quotes

import (
	"fmt"
	"time"
)

type Logger interface {
	Error(msg string)
}

type ConsoleLogger struct{}

func NewConsoleLogger() *ConsoleLogger {
	return &ConsoleLogger{}
}

func (logger *ConsoleLogger) Error(msg string) {
	fmt.Printf("[%s] ERROR: %s\n", time.Now().Format("02.01.2006 15:04:05"), msg)
}
