package storage

import "sync"

// KVStore represents our in-memory key-value store
type KVStore struct {
	store sync.Map
}

// NewKVStore creates a new key-value store
func NewKVStore() *KVStore {
	return &KVStore{}
}

// Set stores a key-value pair
func (kv *KVStore) Set(key string, value interface{}) {
	kv.store.Store(key, value)
}

// Get retrieves a value by key
func (kv *KVStore) Get(key string) (interface{}, bool) {
	return kv.store.Load(key)
}

// Delete removes a key-value pair
func (kv *KVStore) Delete(key string) {
	kv.store.Delete(key)
}

// GetAll returns all key-value pairs as an array of objects
func (kv *KVStore) GetAll() []map[string]interface{} {
	result := make([]map[string]interface{}, 0)
	kv.store.Range(func(key, value interface{}) bool {
		result = append(result, map[string]interface{}{
			"key":   key.(string),
			"value": value,
		})
		return true
	})
	return result
}
