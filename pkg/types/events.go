// pkg/types/events.go
package types

import (
	"encoding/json"
	"time"
)

// ChangeEvent represents a database change
type ChangeEvent struct {
	ID        string                 `json:"id"`
	Timestamp time.Time              `json:"timestamp"`
	Region    string                 `json:"region"`
	Database  string                 `json:"database"`
	Table     string                 `json:"table"`
	Operation string                 `json:"operation"` // INSERT, UPDATE, DELETE
	PrimaryKey map[string]interface{} `json:"primary_key"`
	OldData   map[string]interface{} `json:"old_data,omitempty"`
	NewData   map[string]interface{} `json:"new_data,omitempty"`
	Checksum  string                 `json:"checksum"`
}

// ReplicationBatch groups multiple changes
type ReplicationBatch struct {
	BatchID   string         `json:"batch_id"`
	Region    string         `json:"region"`
	Timestamp time.Time      `json:"timestamp"`
	Changes   []ChangeEvent  `json:"changes"`
	Compressed bool          `json:"compressed"`
}

// HealthStatus represents node health
type HealthStatus struct {
	NodeID      string    `json:"node_id"`
	Region      string    `json:"region"`
	Timestamp   time.Time `json:"timestamp"`
	Status      string    `json:"status"` // healthy, degraded, down
	LastSync    time.Time `json:"last_sync"`
	QueueDepth  int       `json:"queue_depth"`
	Connections int       `json:"connections"`
}

// ConflictEvent represents a replication conflict
type ConflictEvent struct {
	ID            string      `json:"id"`
	Timestamp     time.Time   `json:"timestamp"`
	Table         string      `json:"table"`
	PrimaryKey    map[string]interface{} `json:"primary_key"`
	LocalChange   ChangeEvent `json:"local_change"`
	RemoteChange  ChangeEvent `json:"remote_change"`
	Resolution    string      `json:"resolution"` // pending, resolved, manual
}

// Helper methods
func (ce *ChangeEvent) ToJSON() ([]byte, error) {
	return json.Marshal(ce)
}

func (ce *ChangeEvent) FromJSON(data []byte) error {
	return json.Unmarshal(data, ce)
}

func (rb *ReplicationBatch) ToJSON() ([]byte, error) {
	return json.Marshal(rb)
}

func (rb *ReplicationBatch) FromJSON(data []byte) error {
	return json.Unmarshal(data, rb)
}