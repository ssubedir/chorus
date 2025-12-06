package consensus

import (
	"testing"

	"github.com/hashicorp/raft"
)

// TestNewInmemLogStore verifies a new log store is created correctly
func TestNewInmemLogStore(t *testing.T) {
	store := NewInmemLogStore()
	if store == nil {
		t.Fatal("NewInmemLogStore returned nil")
	}
}

// TestInmemLogStoreEmpty verifies empty log store behavior
func TestInmemLogStoreEmpty(t *testing.T) {
	store := NewInmemLogStore()

	// Test FirstIndex on empty store
	firstIdx, err := store.FirstIndex()
	if err != nil {
		t.Errorf("FirstIndex on empty store returned error: %v", err)
	}
	if firstIdx != 0 {
		t.Errorf("Expected FirstIndex 0 on empty store, got %d", firstIdx)
	}

	// Test LastIndex on empty store
	lastIdx, err := store.LastIndex()
	if err != nil {
		t.Errorf("LastIndex on empty store returned error: %v", err)
	}
	if lastIdx != 0 {
		t.Errorf("Expected LastIndex 0 on empty store, got %d", lastIdx)
	}

	// Test GetLog on empty store
	var log raft.Log
	err = store.GetLog(1, &log)
	if err != raft.ErrLogNotFound {
		t.Errorf("Expected ErrLogNotFound for empty store, got %v", err)
	}
}

// TestInmemLogStoreStoreLog verifies storing and retrieving logs works
func TestInmemLogStoreStoreLog(t *testing.T) {
	store := NewInmemLogStore()

	// Create a test log entry
	testLog := &raft.Log{
		Index: 1,
		Term:  1,
		Type:  raft.LogCommand,
		Data:  []byte("test data"),
	}

	// Store the log
	err := store.StoreLog(testLog)
	if err != nil {
		t.Errorf("Failed to store log: %v", err)
	}

	// Verify First Index
	firstIdx, err := store.FirstIndex()
	if err != nil {
		t.Errorf("Failed to get first index: %v", err)
	}
	if firstIdx != 1 {
		t.Errorf("Expected FirstIndex 1, got %d", firstIdx)
	}

	// Verify Last Index
	lastIdx, err := store.LastIndex()
	if err != nil {
		t.Errorf("Failed to get last index: %v", err)
	}
	if lastIdx != 1 {
		t.Errorf("Expected LastIndex 1, got %d", lastIdx)
	}

	// Retrieve the log
	var retrievedLog raft.Log
	err = store.GetLog(1, &retrievedLog)
	if err != nil {
		t.Errorf("Failed to get log: %v", err)
	}

	// Verify the retrieved log matches
	if retrievedLog.Index != testLog.Index {
		t.Errorf("Expected Index %d, got %d", testLog.Index, retrievedLog.Index)
	}
	if retrievedLog.Term != testLog.Term {
		t.Errorf("Expected Term %d, got %d", testLog.Term, retrievedLog.Term)
	}
	if retrievedLog.Type != testLog.Type {
		t.Errorf("Expected Type %v, got %v", testLog.Type, retrievedLog.Type)
	}
	if string(retrievedLog.Data) != string(testLog.Data) {
		t.Errorf("Expected Data %s, got %s", string(testLog.Data), string(retrievedLog.Data))
	}
}

// TestInmemLogStoreStoreLogs verifies storing multiple logs works
func TestInmemLogStoreStoreLogs(t *testing.T) {
	store := NewInmemLogStore()

	// Create multiple test log entries
	logs := []*raft.Log{
		{
			Index: 1,
			Term:  1,
			Type:  raft.LogCommand,
			Data:  []byte("test data 1"),
		},
		{
			Index: 2,
			Term:  1,
			Type:  raft.LogCommand,
			Data:  []byte("test data 2"),
		},
		{
			Index: 3,
			Term:  2,
			Type:  raft.LogCommand,
			Data:  []byte("test data 3"),
		},
	}

	// Store all logs
	err := store.StoreLogs(logs)
	if err != nil {
		t.Errorf("Failed to store logs: %v", err)
	}

	// Verify First Index
	firstIdx, err := store.FirstIndex()
	if err != nil {
		t.Errorf("Failed to get first index: %v", err)
	}
	if firstIdx != 1 {
		t.Errorf("Expected FirstIndex 1, got %d", firstIdx)
	}

	// Verify Last Index
	lastIdx, err := store.LastIndex()
	if err != nil {
		t.Errorf("Failed to get last index: %v", err)
	}
	if lastIdx != 3 {
		t.Errorf("Expected LastIndex 3, got %d", lastIdx)
	}

	// Retrieve and verify each log
	for i, expectedLog := range logs {
		var retrievedLog raft.Log
		err := store.GetLog(uint64(i+1), &retrievedLog)
		if err != nil {
			t.Errorf("Failed to get log at index %d: %v", i+1, err)
		}

		if retrievedLog.Index != expectedLog.Index {
			t.Errorf("Log %d: Expected Index %d, got %d", i+1, expectedLog.Index, retrievedLog.Index)
		}
		if string(retrievedLog.Data) != string(expectedLog.Data) {
			t.Errorf("Log %d: Expected Data %s, got %s", i+1, string(expectedLog.Data), string(retrievedLog.Data))
		}
	}
}

// TestInmemLogStoreDeleteRange verifies deleting a range of logs works
func TestInmemLogStoreDeleteRange(t *testing.T) {
	store := NewInmemLogStore()

	// Store test logs
	logs := []*raft.Log{
		{Index: 1, Term: 1, Type: raft.LogCommand, Data: []byte("data1")},
		{Index: 2, Term: 1, Type: raft.LogCommand, Data: []byte("data2")},
		{Index: 3, Term: 1, Type: raft.LogCommand, Data: []byte("data3")},
		{Index: 4, Term: 1, Type: raft.LogCommand, Data: []byte("data4")},
		{Index: 5, Term: 1, Type: raft.LogCommand, Data: []byte("data5")},
	}

	err := store.StoreLogs(logs)
	if err != nil {
		t.Fatalf("Failed to store logs: %v", err)
	}

	// Delete logs 3-5 (delete from end to simplify)
	err = store.DeleteRange(3, 5)
	if err != nil {
		t.Errorf("Failed to delete range: %v", err)
	}

	// Verify remaining logs exist
	var log raft.Log
	err = store.GetLog(1, &log)
	if err != nil {
		t.Errorf("Expected log 1 to still exist, got error: %v", err)
	}

	err = store.GetLog(2, &log)
	if err != nil {
		t.Errorf("Expected log 2 to still exist, got error: %v", err)
	}

	// Verify indices are updated
	firstIdx, _ := store.FirstIndex()
	if firstIdx != 1 {
		t.Errorf("Expected FirstIndex 1 after deletion, got %d", firstIdx)
	}
	lastIdx, _ := store.LastIndex()
	if lastIdx != 2 {
		t.Errorf("Expected LastIndex 2 after deletion, got %d", lastIdx)
	}

	// Verify deleted logs don't exist
	err = store.GetLog(3, &log)
	if err != raft.ErrLogNotFound {
		t.Errorf("Expected log 3 to be deleted, got error: %v", err)
	}
}

// TestInmemLogStoreDeleteRangeEdgeCases verifies edge cases for range deletion
func TestInmemLogStoreDeleteRangeEdgeCases(t *testing.T) {
	store := NewInmemLogStore()

	// Store test logs
	logs := []*raft.Log{
		{Index: 1, Term: 1, Type: raft.LogCommand, Data: []byte("data1")},
		{Index: 2, Term: 1, Type: raft.LogCommand, Data: []byte("data2")},
		{Index: 3, Term: 1, Type: raft.LogCommand, Data: []byte("data3")},
	}

	err := store.StoreLogs(logs)
	if err != nil {
		t.Fatalf("Failed to store logs: %v", err)
	}

	// Test deleting empty range (min > max)
	err = store.DeleteRange(5, 3)
	if err != nil {
		t.Errorf("DeleteRange with min > max should not error: %v", err)
	}

	// Test all logs remain
	for i := 1; i <= 3; i++ {
		var log raft.Log
		err := store.GetLog(uint64(i), &log)
		if err != nil {
			t.Errorf("Log %d should still exist after invalid range deletion", i)
		}
	}

	// Test deleting non-existent range
	err = store.DeleteRange(10, 20)
	if err != nil {
		t.Errorf("DeleteRange with non-existent range should not error: %v", err)
	}

	// Test deleting from empty store
	emptyStore := NewInmemLogStore()
	err = emptyStore.DeleteRange(1, 10)
	if err != nil {
		t.Errorf("DeleteRange on empty store should not error: %v", err)
	}
}

// TestInmemLogStoreGetLogOutOfRange verifies error handling for out of range indices
func TestInmemLogStoreGetLogOutOfRange(t *testing.T) {
	store := NewInmemLogStore()

	// Store a test log
	testLog := &raft.Log{
		Index: 5,
		Term:  1,
		Type:  raft.LogCommand,
		Data:  []byte("test data"),
	}

	err := store.StoreLog(testLog)
	if err != nil {
		t.Fatalf("Failed to store log: %v", err)
	}

	// Test getting index below range
	var log raft.Log
	err = store.GetLog(4, &log)
	if err != raft.ErrLogNotFound {
		t.Errorf("Expected ErrLogNotFound for index below range, got %v", err)
	}

	// Test getting index above range
	err = store.GetLog(6, &log)
	if err != raft.ErrLogNotFound {
		t.Errorf("Expected ErrLogNotFound for index above range, got %v", err)
	}
}
