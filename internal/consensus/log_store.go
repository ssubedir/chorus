package consensus

import (
	"sync"

	"github.com/hashicorp/raft"
)

// InmemLogStore implements the raft.LogStore interface for in-memory storage
type InmemLogStore struct {
	logs  []*raft.Log
	mutex sync.RWMutex
}

// NewInmemLogStore creates a new in-memory log store
func NewInmemLogStore() *InmemLogStore {
	return &InmemLogStore{
		logs: make([]*raft.Log, 0),
	}
}

// FirstIndex returns the first index written
func (i *InmemLogStore) FirstIndex() (uint64, error) {
	i.mutex.RLock()
	defer i.mutex.RUnlock()

	if len(i.logs) == 0 {
		return 0, nil
	}
	return i.logs[0].Index, nil
}

// LastIndex returns the last index written
func (i *InmemLogStore) LastIndex() (uint64, error) {
	i.mutex.RLock()
	defer i.mutex.RUnlock()

	if len(i.logs) == 0 {
		return 0, nil
	}
	return i.logs[len(i.logs)-1].Index, nil
}

// GetLog gets a log entry at a given index
func (i *InmemLogStore) GetLog(index uint64, log *raft.Log) error {
	i.mutex.RLock()
	defer i.mutex.RUnlock()

	if len(i.logs) == 0 || index < i.logs[0].Index || index > i.logs[len(i.logs)-1].Index {
		return raft.ErrLogNotFound
	}

	*log = *i.logs[index-i.logs[0].Index]
	return nil
}

// StoreLog stores a log entry
func (i *InmemLogStore) StoreLog(log *raft.Log) error {
	return i.StoreLogs([]*raft.Log{log})
}

// StoreLogs stores multiple log entries
func (i *InmemLogStore) StoreLogs(logs []*raft.Log) error {
	i.mutex.Lock()
	defer i.mutex.Unlock()

	i.logs = append(i.logs, logs...)
	return nil
}

// DeleteRange deletes a range of log entries
func (i *InmemLogStore) DeleteRange(min, max uint64) error {
	i.mutex.Lock()
	defer i.mutex.Unlock()

	if len(i.logs) == 0 {
		return nil
	}

	if min > max {
		return nil
	}

	// Find start and end positions
	startPos := -1
	endPos := -1

	for idx, log := range i.logs {
		if log.Index >= min && startPos == -1 {
			startPos = idx
		}
		if log.Index > max && endPos == -1 {
			endPos = idx
			break
		}
	}

	// If we didn't find an end position, delete to the end
	if endPos == -1 {
		endPos = len(i.logs)
	}

	// If we didn't find a start position, nothing to delete
	if startPos == -1 {
		return nil
	}

	// Remove the range
	i.logs = append(i.logs[:startPos], i.logs[endPos:]...)
	return nil
}
