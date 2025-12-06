package consensus

import (
	"bytes"
	"fmt"
	"io"
	"sync"

	"github.com/hashicorp/raft"
)

// InmemSnapshotStore implements the raft.SnapshotStore interface for in-memory storage
type InmemSnapshotStore struct {
	snapshots []*inmemSnapshot
	mutex     sync.RWMutex
}

type inmemSnapshot struct {
	meta   *raft.SnapshotMeta
	data   []byte
	closed bool
}

// NewInmemSnapshotStore creates a new in-memory snapshot store
func NewInmemSnapshotStore() *InmemSnapshotStore {
	return &InmemSnapshotStore{
		snapshots: make([]*inmemSnapshot, 0),
	}
}

// Create creates a new snapshot sink
func (i *InmemSnapshotStore) Create(version raft.SnapshotVersion, index, term uint64, configuration raft.Configuration, configurationIndex uint64, trans raft.Transport) (raft.SnapshotSink, error) {
	i.mutex.Lock()
	defer i.mutex.Unlock()

	// Create an in-memory buffer for the snapshot
	buf := &bytes.Buffer{}

	sink := &InmemSnapshotSink{
		store:    i,
		buffer:   buf,
		version:  version,
		index:    index,
		term:     term,
		config:   configuration,
		configIx: configurationIndex,
	}

	return sink, nil
}

// List lists all available snapshots
func (i *InmemSnapshotStore) List() ([]*raft.SnapshotMeta, error) {
	i.mutex.RLock()
	defer i.mutex.RUnlock()

	var meta []*raft.SnapshotMeta
	for _, snapshot := range i.snapshots {
		if !snapshot.closed {
			continue
		}
		meta = append(meta, snapshot.meta)
	}

	return meta, nil
}

// Open opens an existing snapshot
func (i *InmemSnapshotStore) Open(id string) (*raft.SnapshotMeta, io.ReadCloser, error) {
	i.mutex.RLock()
	defer i.mutex.RUnlock()

	// Find the snapshot with matching ID
	for _, snapshot := range i.snapshots {
		if snapshot.meta.ID == id && snapshot.closed {
			// Create a reader from the snapshot buffer
			reader := io.NopCloser(bytes.NewReader(snapshot.data))
			return snapshot.meta, reader, nil
		}
	}

	return nil, nil, fmt.Errorf("snapshot not found")
}

// addSnapshot is called by InmemSnapshotSink when it's closed
func (i *InmemSnapshotStore) addSnapshot(sink *InmemSnapshotSink) {
	i.mutex.Lock()
	defer i.mutex.Unlock()

	// Create snapshot metadata
	meta := &raft.SnapshotMeta{
		Version:            sink.version,
		ID:                 sink.ID(),
		Index:              sink.index,
		Term:               sink.term,
		Configuration:      sink.config,
		ConfigurationIndex: sink.configIx,
		Size:               int64(sink.buffer.Len()),
	}

	// Store the snapshot
	i.snapshots = append(i.snapshots, &inmemSnapshot{
		meta:   meta,
		data:   sink.buffer.Bytes(),
		closed: true,
	})
}

// InmemSnapshotSink implements raft.SnapshotSink for in-memory storage
type InmemSnapshotSink struct {
	store    *InmemSnapshotStore
	buffer   *bytes.Buffer
	version  raft.SnapshotVersion
	index    uint64
	term     uint64
	config   raft.Configuration
	configIx uint64
	closed   bool
}

// Write writes data to the snapshot
func (s *InmemSnapshotSink) Write(b []byte) (int, error) {
	if s.closed {
		return 0, io.ErrClosedPipe
	}
	return s.buffer.Write(b)
}

// Close closes the snapshot sink
func (s *InmemSnapshotSink) Close() error {
	if s.closed {
		return nil
	}
	s.closed = true

	// Add the snapshot to the store
	s.store.addSnapshot(s)
	return nil
}

// ID returns a unique ID for the snapshot
func (s *InmemSnapshotSink) ID() string {
	return fmt.Sprintf("inmem-snapshot-%d-%d", s.index, s.term)
}

// Cancel cancels the snapshot
func (s *InmemSnapshotSink) Cancel() error {
	s.closed = true
	return nil
}
