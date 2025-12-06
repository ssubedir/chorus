package storage

// OpType represents the type of operation for a command
type OpType string

const (
	SetOp    OpType = "SET"
	DeleteOp OpType = "DELETE"
)

// Command represents a command to be applied to the KV store
type Command struct {
	Op    OpType      `json:"op"`
	Key   string      `json:"key"`
	Value interface{} `json:"value,omitempty"`
}
