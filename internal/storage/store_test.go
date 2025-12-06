package storage

import (
	"testing"
)

// TestNewKVStore verifies a new KV store is created correctly
func TestNewKVStore(t *testing.T) {
	store := NewKVStore()
	if store == nil {
		t.Fatal("NewKVStore returned nil")
	}
}

// TestKVStoreSetGet verifies setting and getting values works correctly
func TestKVStoreSetGet(t *testing.T) {
	store := NewKVStore()

	// Test setting and getting a string value
	store.Set("key1", "value1")
	value, exists := store.Get("key1")
	if !exists {
		t.Error("Expected key to exist")
	}
	if value != "value1" {
		t.Errorf("Expected 'value1', got %v", value)
	}

	// Test setting and getting an integer value
	store.Set("key2", 42)
	value, exists = store.Get("key2")
	if !exists {
		t.Error("Expected key to exist")
	}
	if value != 42 {
		t.Errorf("Expected 42, got %v", value)
	}

	// Test setting and getting a boolean value
	store.Set("key3", true)
	value, exists = store.Get("key3")
	if !exists {
		t.Error("Expected key to exist")
	}
	if value != true {
		t.Errorf("Expected true, got %v", value)
	}

	// Test setting and getting a nil value
	store.Set("key4", nil)
	value, exists = store.Get("key4")
	if !exists {
		t.Error("Expected key to exist")
	}
	if value != nil {
		t.Errorf("Expected nil, got %v", value)
	}
}

// TestKVStoreGetNonExistent verifies getting non-existent keys returns false
func TestKVStoreGetNonExistent(t *testing.T) {
	store := NewKVStore()

	_, exists := store.Get("nonexistent")
	if exists {
		t.Error("Expected non-existent key to not exist")
	}
}

// TestKVStoreDelete verifies deleting keys works correctly
func TestKVStoreDelete(t *testing.T) {
	store := NewKVStore()

	// Set a key
	store.Set("key1", "value1")

	// Verify it exists
	_, exists := store.Get("key1")
	if !exists {
		t.Error("Expected key to exist before deletion")
	}

	// Delete the key
	store.Delete("key1")

	// Verify it no longer exists
	_, exists = store.Get("key1")
	if exists {
		t.Error("Expected key to not exist after deletion")
	}

	// Test deleting non-existent key (should not panic)
	store.Delete("nonexistent")
}

// TestKVStoreGetAll verifies getting all key-value pairs works correctly
func TestKVStoreGetAll(t *testing.T) {
	store := NewKVStore()

	// Initially empty
	all := store.GetAll()
	if len(all) != 0 {
		t.Errorf("Expected empty store, got %d items", len(all))
	}

	// Add some items
	store.Set("key1", "value1")
	store.Set("key2", 42)
	store.Set("key3", true)

	// Get all items
	all = store.GetAll()
	if len(all) != 3 {
		t.Errorf("Expected 3 items, got %d", len(all))
	}

	// Verify items are correctly formatted
	found := make(map[string]bool)
	for _, item := range all {
		key, ok := item["key"].(string)
		if !ok {
			t.Error("Expected key to be a string")
			continue
		}
		found[key] = true

		// Verify value exists
		if _, hasValue := item["value"]; !hasValue {
			t.Errorf("Expected value for key %s", key)
		}
	}

	// Verify all expected keys are present
	expectedKeys := []string{"key1", "key2", "key3"}
	for _, key := range expectedKeys {
		if !found[key] {
			t.Errorf("Expected to find key %s in results", key)
		}
	}

	// Test after deletion
	store.Delete("key2")
	all = store.GetAll()
	if len(all) != 2 {
		t.Errorf("Expected 2 items after deletion, got %d", len(all))
	}
}

// TestKVStoreOverwrite verifies overwriting existing keys works correctly
func TestKVStoreOverwrite(t *testing.T) {
	store := NewKVStore()

	// Set initial value
	store.Set("key1", "value1")
	value, _ := store.Get("key1")
	if value != "value1" {
		t.Errorf("Expected 'value1', got %v", value)
	}

	// Overwrite with different type
	store.Set("key1", 999)
	value, _ = store.Get("key1")
	if value != 999 {
		t.Errorf("Expected 999, got %v", value)
	}
}

// TestKVStoreConcurrentAccess verifies concurrent access works safely
func TestKVStoreConcurrentAccess(t *testing.T) {
	store := NewKVStore()
	done := make(chan bool, 2)

	// Goroutine 1: Write values
	go func() {
		for i := 0; i < 100; i++ {
			store.Set("key1", i)
		}
		done <- true
	}()

	// Goroutine 2: Read values
	go func() {
		for i := 0; i < 100; i++ {
			store.Get("key1")
		}
		done <- true
	}()

	// Wait for both goroutines to complete
	<-done
	<-done

	// Verify store is still functional
	store.Set("final", "test")
	value, exists := store.Get("final")
	if !exists || value != "test" {
		t.Error("Store not functioning correctly after concurrent access")
	}
}
