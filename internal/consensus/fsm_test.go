package consensus

import (
	"encoding/json"
	"io"
	"testing"

	"chorus/internal/storage"

	"github.com/hashicorp/raft"
)

// TestNewKVStoreFSM verifies a new FSM is created correctly
func TestNewKVStoreFSM(t *testing.T) {
	fsm := NewKVStoreFSM()
	if fsm == nil {
		t.Fatal("NewKVStoreFSM returned nil")
	}

	// Verify it has a store
	store := fsm.GetStore()
	if store == nil {
		t.Error("FSM does not have a store")
	}
}

// TestKVStoreFSMApplySet verifies applying SET commands works
func TestKVStoreFSMApplySet(t *testing.T) {
	fsm := NewKVStoreFSM()

	// Create a SET command
	cmd := storage.Command{
		Op:    storage.SetOp,
		Key:   "test-key",
		Value: "test-value",
	}

	cmdBytes, err := json.Marshal(cmd)
	if err != nil {
		t.Fatalf("Failed to marshal command: %v", err)
	}

	// Create a Raft log entry
	log := &raft.Log{
		Index: 1,
		Term:  1,
		Type:  raft.LogCommand,
		Data:  cmdBytes,
	}

	// Apply the log
	resp := fsm.Apply(log)
	if resp != nil {
		t.Errorf("Expected nil response for successful apply, got %v", resp)
	}

	// Verify the value was set
	store := fsm.GetStore()
	value, exists := store.Get("test-key")
	if !exists {
		t.Error("Key was not set")
	}
	if value != "test-value" {
		t.Errorf("Expected 'test-value', got %v", value)
	}
}

// TestKVStoreFSMApplyDelete verifies applying DELETE commands works
func TestKVStoreFSMApplyDelete(t *testing.T) {
	fsm := NewKVStoreFSM()
	store := fsm.GetStore()

	// Set a value first
	store.Set("test-key", "test-value")

	// Verify it exists
	_, exists := store.Get("test-key")
	if !exists {
		t.Fatal("Failed to set initial value")
	}

	// Create a DELETE command
	cmd := storage.Command{
		Op:  storage.DeleteOp,
		Key: "test-key",
	}

	cmdBytes, err := json.Marshal(cmd)
	if err != nil {
		t.Fatalf("Failed to marshal command: %v", err)
	}

	// Create a Raft log entry
	log := &raft.Log{
		Index: 1,
		Term:  1,
		Type:  raft.LogCommand,
		Data:  cmdBytes,
	}

	// Apply the log
	resp := fsm.Apply(log)
	if resp != nil {
		t.Errorf("Expected nil response for successful apply, got %v", resp)
	}

	// Verify the key was deleted
	_, exists = store.Get("test-key")
	if exists {
		t.Error("Key was not deleted")
	}
}

// testSnapshotSink is a simple implementation for testing
type testSnapshotSink struct {
	writer io.Writer
}

func (s *testSnapshotSink) Write(p []byte) (int, error) {
	return s.writer.Write(p)
}

func (s *testSnapshotSink) Close() error {
	return nil
}

func (s *testSnapshotSink) ID() string {
	return "test-snapshot-id"
}

func (s *testSnapshotSink) Cancel() error {
	return nil
}
