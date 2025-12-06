package consensus

import (
	"testing"
)

// TestNewInmemStableStore verifies a new stable store is created with default values
func TestNewInmemStableStore(t *testing.T) {
	store := NewInmemStableStore()
	if store == nil {
		t.Fatal("NewInmemStableStore returned nil")
	}

	// Check that default Raft values are initialized
	val, err := store.Get([]byte("CurrentTerm"))
	if err != nil {
		t.Errorf("Expected CurrentTerm to exist, got error: %v", err)
	}
	if len(val) != 8 {
		t.Errorf("Expected CurrentTerm to be 8 bytes, got %d", len(val))
	}

	val, err = store.Get([]byte("LastVoteTerm"))
	if err != nil {
		t.Errorf("Expected LastVoteTerm to exist, got error: %v", err)
	}
	if len(val) != 8 {
		t.Errorf("Expected LastVoteTerm to be 8 bytes, got %d", len(val))
	}

	val, err = store.Get([]byte("LastVoteCand"))
	if err != nil {
		t.Errorf("Expected LastVoteCand to exist, got error: %v", err)
	}
	if len(val) != 0 {
		t.Errorf("Expected LastVoteCand to be empty, got %d bytes", len(val))
	}

	val, err = store.Get([]byte("VoteFor"))
	if err != nil {
		t.Errorf("Expected VoteFor to exist, got error: %v", err)
	}
	if len(val) != 0 {
		t.Errorf("Expected VoteFor to be empty, got %d bytes", len(val))
	}
}

// TestInmemStableStoreSetGet verifies setting and getting values works correctly
func TestInmemStableStoreSetGet(t *testing.T) {
	store := NewInmemStableStore()

	// Test setting and getting a value
	key := []byte("test-key")
	value := []byte("test-value")

	err := store.Set(key, value)
	if err != nil {
		t.Errorf("Failed to set value: %v", err)
	}

	retrieved, err := store.Get(key)
	if err != nil {
		t.Errorf("Failed to get value: %v", err)
	}

	if string(retrieved) != string(value) {
		t.Errorf("Expected %s, got %s", string(value), string(retrieved))
	}

	// Verify the value is a copy (modifying original shouldn't affect stored)
	value[0] = 'X'
	retrieved, err = store.Get(key)
	if err != nil {
		t.Errorf("Failed to get value after modification: %v", err)
	}
	if string(retrieved) != "test-value" {
		t.Errorf("Value was affected by external modification")
	}
}

// TestInmemStableStoreGetNonExistent verifies getting non-existent keys returns error
func TestInmemStableStoreGetNonExistent(t *testing.T) {
	store := NewInmemStableStore()

	_, err := store.Get([]byte("non-existent"))
	if err == nil {
		t.Error("Expected error for non-existent key")
	}
}

// TestInmemStableStoreSetUint64GetUint64 verifies uint64 operations work correctly
func TestInmemStableStoreSetUint64GetUint64(t *testing.T) {
	store := NewInmemStableStore()

	key := []byte("uint64-key")
	testValue := uint64(1234567890)

	// Set uint64
	err := store.SetUint64(key, testValue)
	if err != nil {
		t.Errorf("Failed to set uint64: %v", err)
	}

	// Get uint64
	retrieved, err := store.GetUint64(key)
	if err != nil {
		t.Errorf("Failed to get uint64: %v", err)
	}

	if retrieved != testValue {
		t.Errorf("Expected %d, got %d", testValue, retrieved)
	}

	// Test with zero value
	zeroKey := []byte("zero-key")
	err = store.SetUint64(zeroKey, 0)
	if err != nil {
		t.Errorf("Failed to set zero uint64: %v", err)
	}

	retrieved, err = store.GetUint64(zeroKey)
	if err != nil {
		t.Errorf("Failed to get zero uint64: %v", err)
	}
	if retrieved != 0 {
		t.Errorf("Expected 0, got %d", retrieved)
	}
}

// TestInmemStableStoreGetUint64InvalidLength verifies error handling for invalid length
func TestInmemStableStoreGetUint64InvalidLength(t *testing.T) {
	store := NewInmemStableStore()

	key := []byte("invalid-key")
	invalidValue := []byte{1, 2, 3} // Only 3 bytes instead of 8

	// Set invalid length value directly
	err := store.Set(key, invalidValue)
	if err != nil {
		t.Errorf("Failed to set invalid value: %v", err)
	}

	// Try to get as uint64
	_, err = store.GetUint64(key)
	if err == nil {
		t.Error("Expected error for invalid value length")
	}
}

// TestInmemStableStoreOverwrite verifies overwriting existing keys works correctly
func TestInmemStableStoreOverwrite(t *testing.T) {
	store := NewInmemStableStore()

	key := []byte("overwrite-key")

	// Set initial value
	err := store.Set(key, []byte("initial"))
	if err != nil {
		t.Errorf("Failed to set initial value: %v", err)
	}

	// Overwrite with different value
	err = store.Set(key, []byte("overwritten"))
	if err != nil {
		t.Errorf("Failed to overwrite value: %v", err)
	}

	// Verify new value
	retrieved, err := store.Get(key)
	if err != nil {
		t.Errorf("Failed to get overwritten value: %v", err)
	}
	if string(retrieved) != "overwritten" {
		t.Errorf("Expected 'overwritten', got %s", string(retrieved))
	}
}
