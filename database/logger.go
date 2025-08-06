package database

import (
	"encoding/json"
	"sync"
	"time"
)

type DatabaseLogger struct {
	Entries []LogEntry `json:"entries"`
	mu      sync.RWMutex
}

type LogEntry struct {
	ID        int64                  `json:"id"`
	Level     string                 `json:"level"` // "INFO", "WARN", "ERROR", "DEBUG"
	Message   string                 `json:"message"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
}

func NewLogger() *DatabaseLogger {
	return &DatabaseLogger{
		Entries: make([]LogEntry, 0),
	}
}

func (logger *DatabaseLogger) Log(level, message string, data map[string]interface{}) {
	logger.mu.Lock()
	defer logger.mu.Unlock()

	entry := LogEntry{
		ID:        int64(len(logger.Entries) + 1),
		Level:     level,
		Message:   message,
		Data:      data,
		Timestamp: time.Now(),
	}

	logger.Entries = append(logger.Entries, entry)
}

func (logger *DatabaseLogger) GetEntries() []LogEntry {
	logger.mu.RLock()
	defer logger.mu.RUnlock()

	// Return a copy to avoid race conditions
	entries := make([]LogEntry, len(logger.Entries))
	copy(entries, logger.Entries)

	return entries
}

func (logger *DatabaseLogger) GetRecentEntries(count int) []LogEntry {
	logger.mu.RLock()
	defer logger.mu.RUnlock()

	if count >= len(logger.Entries) {
		entries := make([]LogEntry, len(logger.Entries))
		copy(entries, logger.Entries)
		return entries
	}

	start := len(logger.Entries) - count
	entries := make([]LogEntry, count)
	copy(entries, logger.Entries[start:])

	return entries
}

func (logger *DatabaseLogger) FilterByLevel(level string) []LogEntry {
	logger.mu.RLock()
	defer logger.mu.RUnlock()

	var filtered []LogEntry
	for _, entry := range logger.Entries {
		if entry.Level == level {
			filtered = append(filtered, entry)
		}
	}

	return filtered
}

func (logger *DatabaseLogger) ExportJSON() ([]byte, error) {
	logger.mu.RLock()
	defer logger.mu.RUnlock()

	return json.Marshal(logger.Entries)
}

func (logger *DatabaseLogger) Clear() {
	logger.mu.Lock()
	defer logger.mu.Unlock()

	logger.Entries = make([]LogEntry, 0)
}
