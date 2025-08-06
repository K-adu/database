package database

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

type Database struct {
	Name         string                  `json:"name"`
	Tables       map[string]*Table       `json:"tables"`
	Transactions map[string]*Transaction `json:"transactions"`
	WAL          *WriteAheadLog          `json:"wal"`
	Logger       *DatabaseLogger         `json:"logger"`
	mu           sync.RWMutex
	nextTxnID    int64
}

type Table struct {
	Name    string            `json:"name"`
	Schema  map[string]string `json:"schema"` // column_name -> type
	Rows    map[string]Row    `json:"rows"`   // row_id -> row_data
	Indexes map[string]*Index `json:"indexes"`
	mu      sync.RWMutex
	nextID  int64
}

type Row map[string]interface{}

type Index struct {
	Name   string                   `json:"name"`
	Column string                   `json:"column"`
	Type   string                   `json:"type"` // "btree", "hash"
	Data   map[interface{}][]string `json:"data"` // value -> []row_ids
}

type Transaction struct {
	ID         string            `json:"id"`
	Status     string            `json:"status"` // "active", "committed", "aborted"
	StartTime  time.Time         `json:"start_time"`
	EndTime    *time.Time        `json:"end_time,omitempty"`
	Operations []Operation       `json:"operations"`
	Locks      map[string]string `json:"locks"` // resource_id -> lock_type
}

type Operation struct {
	Type      string    `json:"type"` // "insert", "update", "delete", "select"
	Table     string    `json:"table"`
	RowID     string    `json:"row_id,omitempty"`
	OldData   Row       `json:"old_data,omitempty"`
	NewData   Row       `json:"new_data,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

func NewDatabase(name string) *Database {
	db := &Database{
		Name:         name,
		Tables:       make(map[string]*Table),
		Transactions: make(map[string]*Transaction),
		WAL:          NewWAL(),
		Logger:       NewLogger(),
		nextTxnID:    1,
	}

	db.Logger.Log("INFO", "Database initialized", map[string]interface{}{
		"name":      name,
		"timestamp": time.Now(),
	})

	return db
}

func (db *Database) CreateTable(name string, schema map[string]string) error {
	db.Logger.Log("DEBUG", "CreateTable operation started", map[string]interface{}{
		"operation":       "CREATE_TABLE",
		"table_name":      name,
		"step":            "1_operation_initiated",
		"schema_provided": schema,
	})

	db.Logger.Log("DEBUG", "Acquiring database mutex lock", map[string]interface{}{
		"step":      "2_acquiring_lock",
		"lock_type": "database_write_lock",
	})

	db.mu.Lock()
	defer func() {
		db.mu.Unlock()
		db.Logger.Log("DEBUG", "Database mutex lock released", map[string]interface{}{
			"step": "final_lock_released",
		})
	}()

	db.Logger.Log("DEBUG", "Database mutex lock acquired", map[string]interface{}{
		"step": "3_lock_acquired",
	})

	db.Logger.Log("DEBUG", "Checking if table already exists", map[string]interface{}{
		"step":       "4_existence_check",
		"table_name": name,
		"current_tables": func() []string {
			tables := make([]string, 0, len(db.Tables))
			for tableName := range db.Tables {
				tables = append(tables, tableName)
			}
			return tables
		}(),
	})

	if _, exists := db.Tables[name]; exists {
		db.Logger.Log("ERROR", "Table already exists", map[string]interface{}{
			"step":       "4_existence_check_failed",
			"table_name": name,
			"error":      "table_already_exists",
		})
		return fmt.Errorf("table %s already exists", name)
	}

	db.Logger.Log("DEBUG", "Table name available, proceeding with creation", map[string]interface{}{
		"step":       "5_name_validated",
		"table_name": name,
	})

	db.Logger.Log("DEBUG", "Validating schema types", map[string]interface{}{
		"step":   "6_schema_validation_start",
		"schema": schema,
	})

	// Validate schema types
	validTypes := map[string]bool{
		"int": true, "string": true, "float": true, "bool": true,
	}
	for column, dataType := range schema {
		db.Logger.Log("DEBUG", "Validating column type", map[string]interface{}{
			"step":   "6_validating_column",
			"column": column,
			"type":   dataType,
		})

		if !validTypes[dataType] {
			db.Logger.Log("ERROR", "Invalid column type", map[string]interface{}{
				"step":         "6_validation_failed",
				"column":       column,
				"invalid_type": dataType,
				"valid_types":  []string{"int", "string", "float", "bool"},
			})
			return fmt.Errorf("invalid type %s for column %s", dataType, column)
		}
	}

	db.Logger.Log("DEBUG", "Schema validation completed", map[string]interface{}{
		"step":          "7_schema_validated",
		"columns_count": len(schema),
	})

	db.Logger.Log("DEBUG", "Creating table structure", map[string]interface{}{
		"step":       "8_creating_table_struct",
		"table_name": name,
	})

	table := &Table{
		Name:    name,
		Schema:  schema,
		Rows:    make(map[string]Row),
		Indexes: make(map[string]*Index),
		nextID:  1,
	}

	db.Logger.Log("DEBUG", "Table structure created in memory", map[string]interface{}{
		"step":                "9_table_struct_created",
		"table_name":          name,
		"initial_row_count":   0,
		"initial_index_count": 0,
		"next_id":             table.nextID,
	})

	db.Logger.Log("DEBUG", "Adding table to database tables map", map[string]interface{}{
		"step":                "10_adding_to_tables_map",
		"table_name":          name,
		"total_tables_before": len(db.Tables),
	})

	db.Tables[name] = table

	db.Logger.Log("DEBUG", "Table added to database", map[string]interface{}{
		"step":               "11_table_added",
		"table_name":         name,
		"total_tables_after": len(db.Tables),
	})

	db.Logger.Log("DEBUG", "Preparing WAL entry", map[string]interface{}{
		"step":           "12_preparing_wal_entry",
		"operation_type": "CREATE_TABLE",
	})

	// Log to WAL
	walEntry := WALEntry{
		Type:      "CREATE_TABLE",
		Table:     name,
		Data:      map[string]interface{}{"schema": schema},
		Timestamp: time.Now(),
	}

	db.Logger.Log("DEBUG", "WAL entry prepared", map[string]interface{}{
		"step":      "13_wal_entry_prepared",
		"wal_type":  walEntry.Type,
		"wal_table": walEntry.Table,
	})

	db.Logger.Log("DEBUG", "Writing to WAL", map[string]interface{}{
		"step":            "14_writing_to_wal",
		"wal_current_lsn": db.WAL.GetCurrentLSN(),
	})

	lsn := db.WAL.WriteEntry(walEntry)

	db.Logger.Log("DEBUG", "WAL entry written", map[string]interface{}{
		"step":              "15_wal_written",
		"assigned_lsn":      lsn,
		"wal_new_lsn":       db.WAL.GetCurrentLSN(),
		"wal_total_entries": len(db.WAL.GetEntries()),
	})

	db.Logger.Log("INFO", "Table created successfully", map[string]interface{}{
		"step":         "16_operation_completed",
		"table":        name,
		"schema":       schema,
		"wal_lsn":      lsn,
		"total_tables": len(db.Tables),
	})

	db.Logger.Log("DEBUG", "CreateTable operation completed", map[string]interface{}{
		"step":                "17_final_step",
		"operation":           "CREATE_TABLE",
		"table_name":          name,
		"status":              "SUCCESS",
		"duration_checkpoint": "operation_end",
	})

	return nil
}

func (db *Database) BeginTransaction() string {
	db.mu.Lock()
	defer db.mu.Unlock()

	txnID := fmt.Sprintf("txn_%d", db.nextTxnID)
	db.nextTxnID++

	txn := &Transaction{
		ID:         txnID,
		Status:     "active",
		StartTime:  time.Now(),
		Operations: make([]Operation, 0),
		Locks:      make(map[string]string),
	}

	db.Transactions[txnID] = txn

	db.Logger.Log("INFO", "Transaction started", map[string]interface{}{
		"transaction_id": txnID,
	})

	return txnID
}

func (db *Database) Insert(tableName string, data Row, txnID string) (string, error) {
	db.Logger.Log("DEBUG", "Insert operation started", map[string]interface{}{
		"operation":      "INSERT",
		"step":           "1_operation_initiated",
		"table_name":     tableName,
		"data":           data,
		"transaction_id": txnID,
	})

	db.Logger.Log("DEBUG", "Acquiring database read lock", map[string]interface{}{
		"step":      "2_acquiring_read_lock",
		"lock_type": "database_read_lock",
	})

	db.mu.RLock()
	table, exists := db.Tables[tableName]
	db.mu.RUnlock()

	db.Logger.Log("DEBUG", "Database read lock released", map[string]interface{}{
		"step": "3_read_lock_released",
	})

	db.Logger.Log("DEBUG", "Checking table existence", map[string]interface{}{
		"step":         "4_table_existence_check",
		"table_name":   tableName,
		"table_exists": exists,
	})

	if !exists {
		db.Logger.Log("ERROR", "Table does not exist", map[string]interface{}{
			"step":       "4_table_not_found",
			"table_name": tableName,
			"error":      "table_does_not_exist",
		})
		return "", fmt.Errorf("table %s does not exist", tableName)
	}

	db.Logger.Log("DEBUG", "Table found, acquiring table lock", map[string]interface{}{
		"step":       "5_acquiring_table_lock",
		"table_name": tableName,
		"lock_type":  "table_write_lock",
	})

	table.mu.Lock()
	defer func() {
		table.mu.Unlock()
		db.Logger.Log("DEBUG", "Table lock released", map[string]interface{}{
			"step":       "final_table_lock_released",
			"table_name": tableName,
		})
	}()

	db.Logger.Log("DEBUG", "Table lock acquired, starting schema validation", map[string]interface{}{
		"step":         "6_table_lock_acquired",
		"table_name":   tableName,
		"table_schema": table.Schema,
		"data_columns": func() []string {
			cols := make([]string, 0, len(data))
			for col := range data {
				cols = append(cols, col)
			}
			return cols
		}(),
	})

	// Validate schema
	for col, value := range data {
		db.Logger.Log("DEBUG", "Validating column", map[string]interface{}{
			"step":       "7_validating_column",
			"column":     col,
			"value":      value,
			"value_type": fmt.Sprintf("%T", value),
		})

		expectedType, exists := table.Schema[col]
		if !exists {
			db.Logger.Log("ERROR", "Column does not exist in schema", map[string]interface{}{
				"step":         "7_column_validation_failed",
				"column":       col,
				"table_schema": table.Schema,
				"error":        "column_not_in_schema",
			})
			return "", fmt.Errorf("column %s does not exist in table %s", col, tableName)
		}

		db.Logger.Log("DEBUG", "Column exists, validating type", map[string]interface{}{
			"step":          "7_type_validation",
			"column":        col,
			"expected_type": expectedType,
			"actual_value":  value,
			"actual_type":   fmt.Sprintf("%T", value),
		})

		if !db.validateType(value, expectedType) {
			db.Logger.Log("ERROR", "Type validation failed", map[string]interface{}{
				"step":          "7_type_validation_failed",
				"column":        col,
				"expected_type": expectedType,
				"actual_type":   fmt.Sprintf("%T", value),
				"value":         value,
			})
			return "", fmt.Errorf("invalid type for column %s: expected %s", col, expectedType)
		}
	}

	db.Logger.Log("DEBUG", "Schema validation completed", map[string]interface{}{
		"step":              "8_schema_validated",
		"validated_columns": len(data),
	})

	db.Logger.Log("DEBUG", "Generating row ID", map[string]interface{}{
		"step":          "9_generating_row_id",
		"table_next_id": table.nextID,
	})

	rowID := fmt.Sprintf("%s_%d", tableName, table.nextID)
	table.nextID++

	db.Logger.Log("DEBUG", "Row ID generated", map[string]interface{}{
		"step":              "10_row_id_generated",
		"row_id":            rowID,
		"table_new_next_id": table.nextID,
	})

	db.Logger.Log("DEBUG", "Storing row data", map[string]interface{}{
		"step":              "11_storing_row",
		"row_id":            rowID,
		"data":              data,
		"table_rows_before": len(table.Rows),
	})

	table.Rows[rowID] = data

	db.Logger.Log("DEBUG", "Row stored successfully", map[string]interface{}{
		"step":             "12_row_stored",
		"row_id":           rowID,
		"table_rows_after": len(table.Rows),
	})

	db.Logger.Log("DEBUG", "Updating indexes", map[string]interface{}{
		"step":                "13_updating_indexes",
		"table_indexes_count": len(table.Indexes),
	})

	// Update indexes
	for indexName, index := range table.Indexes {
		db.Logger.Log("DEBUG", "Processing index", map[string]interface{}{
			"step":         "13_processing_index",
			"index_name":   indexName,
			"index_column": index.Column,
			"index_type":   index.Type,
		})

		if value, exists := data[index.Column]; exists {
			db.Logger.Log("DEBUG", "Updating index entry", map[string]interface{}{
				"step":         "13_updating_index_entry",
				"index_name":   indexName,
				"index_column": index.Column,
				"index_value":  value,
				"row_id":       rowID,
			})

			if index.Data[value] == nil {
				index.Data[value] = make([]string, 0)
			}
			index.Data[value] = append(index.Data[value], rowID)

			db.Logger.Log("DEBUG", "Index updated", map[string]interface{}{
				"step":              "13_index_updated",
				"index_name":        indexName,
				"index_value":       value,
				"row_ids_for_value": index.Data[value],
			})
		} else {
			db.Logger.Log("DEBUG", "Column not present for index", map[string]interface{}{
				"step":         "13_index_skipped",
				"index_name":   indexName,
				"index_column": index.Column,
				"reason":       "column_not_in_data",
			})
		}
	}

	db.Logger.Log("DEBUG", "Index updates completed", map[string]interface{}{
		"step": "14_indexes_updated",
	})

	// Record operation in transaction
	if txnID != "" {
		db.Logger.Log("DEBUG", "Recording operation in transaction", map[string]interface{}{
			"step":           "15_recording_transaction_operation",
			"transaction_id": txnID,
		})

		db.recordOperation(txnID, Operation{
			Type:      "insert",
			Table:     tableName,
			RowID:     rowID,
			NewData:   data,
			Timestamp: time.Now(),
		})

		db.Logger.Log("DEBUG", "Operation recorded in transaction", map[string]interface{}{
			"step":           "16_transaction_operation_recorded",
			"transaction_id": txnID,
		})
	} else {
		db.Logger.Log("DEBUG", "No transaction context", map[string]interface{}{
			"step":   "15_no_transaction",
			"reason": "txnID_empty",
		})
	}

	db.Logger.Log("DEBUG", "Preparing WAL entry", map[string]interface{}{
		"step":           "17_preparing_wal_entry",
		"operation_type": "INSERT",
	})

	// Log to WAL
	walEntry := WALEntry{
		Type:      "INSERT",
		Table:     tableName,
		RowID:     rowID,
		Data:      map[string]interface{}{"row": data},
		TxnID:     txnID,
		Timestamp: time.Now(),
	}

	db.Logger.Log("DEBUG", "WAL entry prepared", map[string]interface{}{
		"step":       "18_wal_entry_prepared",
		"wal_type":   walEntry.Type,
		"wal_table":  walEntry.Table,
		"wal_row_id": walEntry.RowID,
		"wal_txn_id": walEntry.TxnID,
	})

	db.Logger.Log("DEBUG", "Writing to WAL", map[string]interface{}{
		"step":            "19_writing_to_wal",
		"wal_current_lsn": db.WAL.GetCurrentLSN(),
	})

	lsn := db.WAL.WriteEntry(walEntry)

	db.Logger.Log("DEBUG", "WAL entry written", map[string]interface{}{
		"step":         "20_wal_written",
		"assigned_lsn": lsn,
		"wal_new_lsn":  db.WAL.GetCurrentLSN(),
	})

	db.Logger.Log("INFO", "Row inserted successfully", map[string]interface{}{
		"step":           "21_operation_completed",
		"table":          tableName,
		"row_id":         rowID,
		"data":           data,
		"transaction_id": txnID,
		"wal_lsn":        lsn,
		"total_rows":     len(table.Rows),
	})

	db.Logger.Log("DEBUG", "Insert operation completed", map[string]interface{}{
		"step":       "22_final_step",
		"operation":  "INSERT",
		"table_name": tableName,
		"row_id":     rowID,
		"status":     "SUCCESS",
	})

	return rowID, nil
}

func (db *Database) Select(tableName string, conditions map[string]interface{}) ([]Row, error) {
	db.mu.RLock()
	table, exists := db.Tables[tableName]
	db.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("table %s does not exist", tableName)
	}

	table.mu.RLock()
	defer table.mu.RUnlock()

	var results []Row

	for _, row := range table.Rows {
		matches := true
		for col, expectedValue := range conditions {
			if row[col] != expectedValue {
				matches = false
				break
			}
		}
		if matches {
			results = append(results, row)
		}
	}

	db.Logger.Log("INFO", "Select query executed", map[string]interface{}{
		"table":      tableName,
		"conditions": conditions,
		"results":    len(results),
	})

	return results, nil
}

func (db *Database) CommitTransaction(txnID string) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	txn, exists := db.Transactions[txnID]
	if !exists {
		return fmt.Errorf("transaction %s not found", txnID)
	}

	if txn.Status != "active" {
		return fmt.Errorf("transaction %s is not active", txnID)
	}

	// Commit the transaction
	txn.Status = "committed"
	now := time.Now()
	txn.EndTime = &now

	// Release locks (simplified)
	txn.Locks = make(map[string]string)

	db.Logger.Log("INFO", "Transaction committed", map[string]interface{}{
		"transaction_id": txnID,
		"operations":     len(txn.Operations),
	})

	return nil
}

func (db *Database) CreateIndex(tableName, columnName, indexType string) error {
	db.mu.RLock()
	table, exists := db.Tables[tableName]
	db.mu.RUnlock()

	if !exists {
		return fmt.Errorf("table %s does not exist", tableName)
	}

	table.mu.Lock()
	defer table.mu.Unlock()

	indexName := fmt.Sprintf("%s_%s_idx", tableName, columnName)

	if _, exists := table.Indexes[indexName]; exists {
		return fmt.Errorf("index %s already exists", indexName)
	}

	index := &Index{
		Name:   indexName,
		Column: columnName,
		Type:   indexType,
		Data:   make(map[interface{}][]string),
	}

	// Build index for existing data
	for rowID, row := range table.Rows {
		if value, exists := row[columnName]; exists {
			if index.Data[value] == nil {
				index.Data[value] = make([]string, 0)
			}
			index.Data[value] = append(index.Data[value], rowID)
		}
	}

	table.Indexes[indexName] = index

	db.Logger.Log("INFO", "Index created", map[string]interface{}{
		"table":  tableName,
		"column": columnName,
		"type":   indexType,
		"name":   indexName,
	})

	return nil
}

func (db *Database) GetStats() map[string]interface{} {
	db.mu.RLock()
	defer db.mu.RUnlock()

	stats := map[string]interface{}{
		"name":                db.Name,
		"tables_count":        len(db.Tables),
		"active_transactions": 0,
		"total_transactions":  len(db.Transactions),
		"wal_entries":         len(db.WAL.Entries),
		"log_entries":         len(db.Logger.Entries),
	}

	for _, txn := range db.Transactions {
		if txn.Status == "active" {
			stats["active_transactions"] = stats["active_transactions"].(int) + 1
		}
	}

	// Table stats
	tableStats := make(map[string]interface{})
	for name, table := range db.Tables {
		table.mu.RLock()
		tableStats[name] = map[string]interface{}{
			"rows":    len(table.Rows),
			"indexes": len(table.Indexes),
			"schema":  table.Schema,
		}
		table.mu.RUnlock()
	}
	stats["tables"] = tableStats

	return stats
}

func (db *Database) validateType(value interface{}, expectedType string) bool {
	switch expectedType {
	case "string":
		_, ok := value.(string)
		return ok
	case "int":
		_, ok := value.(int)
		if !ok {
			_, ok = value.(float64) // JSON numbers are float64
		}
		return ok
	case "float":
		_, ok := value.(float64)
		return ok
	case "bool":
		_, ok := value.(bool)
		return ok
	default:
		return false
	}
}

func (db *Database) recordOperation(txnID string, op Operation) {
	if txn, exists := db.Transactions[txnID]; exists {
		txn.Operations = append(txn.Operations, op)
	}
}

func (db *Database) ExportState() ([]byte, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	return json.Marshal(db)
}
