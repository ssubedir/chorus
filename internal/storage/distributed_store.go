package storage

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/hashicorp/raft"
)

// DistributedKVStore extends the KVStore with Raft consensus support
type DistributedKVStore struct {
	*KVStore
	raftNode     *raft.Raft
	getStoreFunc func() *KVStore // Function to get the current store from FSM
	timeout      time.Duration
}

// NewDistributedKVStore creates a new distributed KV store
func NewDistributedKVStore(raftNode *raft.Raft, getStoreFunc func() *KVStore) *DistributedKVStore {
	// Create an empty store initially (will be replaced by the FSM's store)
	d := &DistributedKVStore{
		KVStore:      NewKVStore(),
		raftNode:     raftNode,
		getStoreFunc: getStoreFunc,
		timeout:      10 * time.Second,
	}

	// If store function is provided, use it
	if getStoreFunc != nil {
		d.KVStore = getStoreFunc()
	}

	return d
}

// SetWithConsensus submits a SET operation to Raft consensus
func (d *DistributedKVStore) SetWithConsensus(key string, value interface{}) error {
	cmd := Command{
		Op:    SetOp,
		Key:   key,
		Value: value,
	}

	cmdBytes, err := json.Marshal(cmd)
	if err != nil {
		return fmt.Errorf("failed to marshal command: %w", err)
	}

	future := d.raftNode.Apply(cmdBytes, d.timeout)
	if err := future.Error(); err != nil {
		return fmt.Errorf("failed to apply command: %w", err)
	}

	return nil
}

// DeleteWithConsensus submits a DELETE operation to Raft consensus
func (d *DistributedKVStore) DeleteWithConsensus(key string) error {
	cmd := Command{
		Op:  DeleteOp,
		Key: key,
	}

	cmdBytes, err := json.Marshal(cmd)
	if err != nil {
		return fmt.Errorf("failed to marshal command: %w", err)
	}

	future := d.raftNode.Apply(cmdBytes, d.timeout)
	if err := future.Error(); err != nil {
		return fmt.Errorf("failed to apply command: %w", err)
	}

	return nil
}

// CanRead checks if the node can serve reads (leader or follower with relaxed consistency)
func (d *DistributedKVStore) CanRead() bool {
	return d.raftNode.State() != raft.Candidate
}

// IsLeader checks if this node is the current leader
func (d *DistributedKVStore) IsLeader() bool {
	return d.raftNode.State() == raft.Leader
}

// Get retrieves a value from the FSM's store
func (d *DistributedKVStore) Get(key string) (interface{}, bool) {
	if d.getStoreFunc != nil {
		store := d.getStoreFunc()
		return store.Get(key)
	}
	return d.KVStore.Get(key)
}

// GetAll retrieves all key-value pairs from the FSM's store
func (d *DistributedKVStore) GetAll() []map[string]interface{} {
	if d.getStoreFunc != nil {
		store := d.getStoreFunc()
		return store.GetAll()
	}
	return d.KVStore.GetAll()
}

// GetLeader returns the current leader's address
func (d *DistributedKVStore) GetLeader() (string, string) {
	leaderAddr, leaderID := d.raftNode.LeaderWithID()
	return string(leaderAddr), string(leaderID)
}
