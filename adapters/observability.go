package adapters

import (
	"fmt"
	"log"
	"os"
	"sync"
	"time"
)

const logPermissions = 0600

type FileLogger struct {
	file   *os.File
	logger *log.Logger
}

func NewFileLogger(path string) (*FileLogger, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, logPermissions)
	if err != nil {
		return nil, err
	}
	return &FileLogger{file: f, logger: log.New(f, "", log.LstdFlags)}, nil
}

func (l *FileLogger) Write(status string) error {
	return l.logger.Output(2, "status="+status)
}

func (l *FileLogger) Close() error {
	return l.file.Close()
}

type Counters struct {
	mu       sync.Mutex
	requests uint64
	errors   uint64
	seconds  float64
}

func (m *Counters) Observe(duration time.Duration, failed bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.requests++
	if failed {
		m.errors++
	}
	m.seconds += duration.Seconds()
}

func (m *Counters) Text() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return fmt.Sprintf("sms_requests_total %d\nsms_errors_total %d\nsms_processing_seconds_sum %g\n", m.requests, m.errors, m.seconds)
}
