package consensus

import (
	"encoding/json"
	"fmt"
	"io"
	"sync"

	"chorus/internal/storage"

	"github.com/hashicorp/raft"
)

// KVStoreFSM implements the raft.FSM interface for our KV store
type KVStoreFSM struct {
	store *storage.KVStore
	mutex sync.RWMutex
}

// NewKVStoreFSM creates a new KVStoreFSM
func NewKVStoreFSM() *KVStoreFSM {
	return &KVStoreFSM{
		store: storage.NewKVStore(),
	}
}

// Apply applies a Raft log entry to the KV store
func (f *KVStoreFSM) Apply(log *raft.Log) interface{} {
	var cmd storage.Command
	if err := json.Unmarshal(log.Data, &cmd); err != nil {
		return fmt.Errorf("failed to unmarshal command: %w", err)
	}

	f.mutex.Lock()
	defer f.mutex.Unlock()

	switch cmd.Op {
	case storage.SetOp:
		f.store.Set(cmd.Key, cmd.Value)
		return nil
	case storage.DeleteOp:
		f.store.Delete(cmd.Key)
		return nil
	default:
		return fmt.Errorf("unknown command type: %s", cmd.Op)
	}
}

// Snapshot creates a snapshot of the current KV store state
func (f *KVStoreFSM) Snapshot() (raft.FSMSnapshot, error) {
	f.mutex.RLock()
	defer f.mutex.RUnlock()

	// Get all data from the store
	allData := f.store.GetAll()

	return &KVStoreSnapshot{
		data: allData,
	}, nil
}

// Restore restores the KV store from a snapshot
func (f *KVStoreFSM) Restore(rc io.ReadCloser) error {
	defer rc.Close()

	var snapshotData []map[string]interface{}
	if err := json.NewDecoder(rc).Decode(&snapshotData); err != nil {
		return fmt.Errorf("failed to decode snapshot: %w", err)
	}

	f.mutex.Lock()
	defer f.mutex.Unlock()

	// Clear current store
	f.store = storage.NewKVStore()

	// Restore data
	for _, item := range snapshotData {
		key, ok := item["key"].(string)
		if !ok {
			continue
		}
		value := item["value"]
		f.store.Set(key, value)
	}

	return nil
}

// GetStore returns the underlying KV store (for reads)
func (f *KVStoreFSM) GetStore() *storage.KVStore {
	f.mutex.RLock()
	defer f.mutex.RUnlock()
	return f.store
}

// KVStoreSnapshot implements the raft.FSMSnapshot interface
type KVStoreSnapshot struct {
	data []map[string]interface{}
}

// Persist writes the snapshot to the given sink
func (s *KVStoreSnapshot) Persist(sink raft.SnapshotSink) error {
	err := json.NewEncoder(sink).Encode(s.data)
	if err != nil {
		sink.Cancel()
		return fmt.Errorf("failed to encode snapshot: %w", err)
	}
	return sink.Close()
}

// Release is called when we are finished with the snapshot
func (s *KVStoreSnapshot) Release() {}
