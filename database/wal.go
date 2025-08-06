package database

import (
	"encoding/json"
	"sync"
	"time"
)

type WriteAheadLog struct {
	Entries []WALEntry `json:"entries"`
	mu      sync.RWMutex
	nextLSN int64 // Log Sequence Number
}

type WALEntry struct {
	LSN       int64                  `json:"lsn"`
	Type      string                 `json:"type"` // "CREATE_TABLE", "INSERT", "UPDATE", "DELETE", "COMMIT", "ABORT"
	Table     string                 `json:"table,omitempty"`
	RowID     string                 `json:"row_id,omitempty"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
	TxnID     string                 `json:"txn_id,omitempty"`
}

func NewWAL() *WriteAheadLog {
	return &WriteAheadLog{
		Entries: make([]WALEntry, 0),
		nextLSN: 1,
	}
}

func (wal *WriteAheadLog) WriteEntry(entry WALEntry) int64 {
	wal.mu.Lock()
	defer wal.mu.Unlock()

	entry.LSN = wal.nextLSN
	wal.nextLSN++

	wal.Entries = append(wal.Entries, entry)

	return entry.LSN
}

func (wal *WriteAheadLog) GetEntries() []WALEntry {
	wal.mu.RLock()
	defer wal.mu.RUnlock()

	// Return a copy to avoid race conditions
	entries := make([]WALEntry, len(wal.Entries))
	copy(entries, wal.Entries)

	return entries
}

func (wal *WriteAheadLog) GetCurrentLSN() int64 {
	wal.mu.RLock()
	defer wal.mu.RUnlock()
	return wal.nextLSN
}

func (wal *WriteAheadLog) GetEntriesAfterLSN(lsn int64) []WALEntry {
	wal.mu.RLock()
	defer wal.mu.RUnlock()

	var result []WALEntry
	for _, entry := range wal.Entries {
		if entry.LSN > lsn {
			result = append(result, entry)
		}
	}

	return result
}

func (wal *WriteAheadLog) Checkpoint() error {
	wal.mu.Lock()
	defer wal.mu.Unlock()

	// In a real database, this would flush the WAL to persistent storage
	// For demo purposes, we'll just log the checkpoint
	checkpointEntry := WALEntry{
		LSN:       wal.nextLSN,
		Type:      "CHECKPOINT",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"entries_count": len(wal.Entries),
		},
	}

	wal.nextLSN++
	wal.Entries = append(wal.Entries, checkpointEntry)

	return nil
}

func (wal *WriteAheadLog) ExportJSON() ([]byte, error) {
	wal.mu.RLock()
	defer wal.mu.RUnlock()

	return json.Marshal(wal.Entries)
}

// Simulate crash recovery by replaying WAL entries
func (wal *WriteAheadLog) Replay(db *Database, fromLSN int64) error {
	entries := wal.GetEntriesAfterLSN(fromLSN)

	for _, entry := range entries {
		switch entry.Type {
		case "CREATE_TABLE":
			if schema, ok := entry.Data["schema"].(map[string]string); ok {
				db.CreateTable(entry.Table, schema)
			}
		case "INSERT":
			if rowData, ok := entry.Data["row"].(map[string]interface{}); ok {
				db.Insert(entry.Table, rowData, entry.TxnID)
			}
			// Add more replay logic for other operations
		}
	}

	return nil
}
