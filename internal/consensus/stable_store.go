package consensus

import (
	"encoding/binary"
	"fmt"
	"sync"
)

// InmemStableStore implements the raft.StableStore interface for in-memory storage
type InmemStableStore struct {
	kvs   map[string][]byte
	mutex sync.RWMutex
}

// NewInmemStableStore creates a new in-memory stable store
func NewInmemStableStore() *InmemStableStore {
	store := &InmemStableStore{
		kvs: make(map[string][]byte),
	}

	// Initialize with default Raft values
	store.Set([]byte("CurrentTerm"), []byte{0, 0, 0, 0, 0, 0, 0, 0})  // uint64(0)
	store.Set([]byte("LastVoteTerm"), []byte{0, 0, 0, 0, 0, 0, 0, 0}) // uint64(0)
	store.Set([]byte("LastVoteCand"), []byte(""))                     // Empty candidate
	store.Set([]byte("VoteFor"), []byte(""))                          // Empty vote

	return store
}

// Set sets a key-value pair
func (i *InmemStableStore) Set(key []byte, val []byte) error {
	i.mutex.Lock()
	defer i.mutex.Unlock()

	// Make a copy of the value to avoid external mutations
	cpy := make([]byte, len(val))
	copy(cpy, val)

	i.kvs[string(key)] = cpy
	return nil
}

// Get gets a value for a given key
func (i *InmemStableStore) Get(key []byte) ([]byte, error) {
	i.mutex.RLock()
	defer i.mutex.RUnlock()

	val, ok := i.kvs[string(key)]
	if !ok {
		return nil, fmt.Errorf("key not found: %s", string(key))
	}

	// Return a copy to avoid external mutations
	cpy := make([]byte, len(val))
	copy(cpy, val)
	return cpy, nil
}

// SetUint64 sets a uint64 value for a given key
func (i *InmemStableStore) SetUint64(key []byte, val uint64) error {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], val)
	return i.Set(key, buf[:])
}

// GetUint64 gets a uint64 value for a given key
func (i *InmemStableStore) GetUint64(key []byte) (uint64, error) {
	val, err := i.Get(key)
	if err != nil {
		return 0, err
	}

	if len(val) != 8 {
		return 0, fmt.Errorf("invalid value length: expected 8, got %d", len(val))
	}

	return binary.BigEndian.Uint64(val), nil
}
