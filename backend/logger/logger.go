package logger

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"
)

var logFile *os.File

// Init initializes the logger writing to the given path (creates dirs as needed)
func Init(path string) error {
	if path == "" {
		return nil
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	logFile = f
	return nil
}

// Close closes the underlying log file
func Close() {
	if logFile != nil {
		_ = logFile.Close()
	}
}

// Info logs to stdout (using log) and appends to the file with a timestamp
func Info(format string, v ...interface{}) {
	msg := fmt.Sprintf(format, v...)
	log.Println(msg)
	if logFile != nil {
		ts := time.Now().Format(time.RFC3339)
		_, _ = logFile.WriteString(ts + " " + msg + "\n")
	}
}

// Error behaves like Info but prefixes with ERROR
func Error(format string, v ...interface{}) {
	msg := fmt.Sprintf("ERROR: "+format, v...)
	log.Println(msg)
	if logFile != nil {
		ts := time.Now().Format(time.RFC3339)
		_, _ = logFile.WriteString(ts + " " + msg + "\n")
	}
}
