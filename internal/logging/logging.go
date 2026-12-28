package logging

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"

	"jade/internal/config"
)

func Setup() (*os.File, error) {
	logFilePath := config.NewPaths().LogFile
	if err := os.MkdirAll(filepath.Dir(logFilePath), 0755); err != nil {
		return nil, err
	}

	logFile, err := os.OpenFile(logFilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return nil, err
	}

	log.SetOutput(io.MultiWriter(os.Stderr, logFile))
	log.SetFlags(log.LstdFlags | log.Lmicroseconds | log.Lshortfile)
	log.Printf("local log file: %s", logFilePath)

	return logFile, nil
}

func Error(err error) error {
	if err != nil {
		log.Printf("ERROR: %v", err)
	}
	return err
}

func Wrap(operation string, err error) error {
	if err == nil {
		return nil
	}
	wrapped := fmt.Errorf("%s: %w", operation, err)
	log.Printf("ERROR: %v", wrapped)
	return wrapped
}

func Errorf(format string, args ...any) error {
	err := fmt.Errorf(format, args...)
	log.Printf("ERROR: %v", err)
	return err
}
