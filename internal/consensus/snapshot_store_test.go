package consensus

import (
	"io"
	"testing"

	"github.com/hashicorp/raft"
)

// TestNewInmemSnapshotStore verifies a new snapshot store is created correctly
func TestNewInmemSnapshotStore(t *testing.T) {
	store := NewInmemSnapshotStore()
	if store == nil {
		t.Fatal("NewInmemSnapshotStore returned nil")
	}
}

// TestInmemSnapshotStoreCreateList verifies creating and listing snapshots works
func TestInmemSnapshotStoreCreateList(t *testing.T) {
	store := NewInmemSnapshotStore()

	// Initially no snapshots
	snapshots, err := store.List()
	if err != nil {
		t.Errorf("List returned error: %v", err)
	}
	if len(snapshots) != 0 {
		t.Errorf("Expected 0 snapshots initially, got %d", len(snapshots))
	}

	// Create a snapshot
	sink, err := store.Create(
		raft.SnapshotVersionMax,
		1, // index
		1, // term
		raft.Configuration{},
		0,   // configurationIndex
		nil, // transport
	)
	if err != nil {
		t.Fatalf("Failed to create snapshot: %v", err)
	}

	// Write some data to the snapshot
	testData := []byte("test snapshot data")
	n, err := sink.Write(testData)
	if err != nil {
		t.Errorf("Failed to write to snapshot: %v", err)
	}
	if n != len(testData) {
		t.Errorf("Expected to write %d bytes, wrote %d", len(testData), n)
	}

	// Close the sink to finalize the snapshot
	err = sink.Close()
	if err != nil {
		t.Errorf("Failed to close snapshot sink: %v", err)
	}

	// List snapshots again
	snapshots, err = store.List()
	if err != nil {
		t.Errorf("List returned error: %v", err)
	}
	if len(snapshots) != 1 {
		t.Errorf("Expected 1 snapshot, got %d", len(snapshots))
	}

	// Verify snapshot metadata
	meta := snapshots[0]
	if meta.Index != 1 {
		t.Errorf("Expected index 1, got %d", meta.Index)
	}
	if meta.Term != 1 {
		t.Errorf("Expected term 1, got %d", meta.Term)
	}
	if meta.Size != int64(len(testData)) {
		t.Errorf("Expected size %d, got %d", len(testData), meta.Size)
	}
}

// TestInmemSnapshotStoreOpen verifies opening snapshots works
func TestInmemSnapshotStoreOpen(t *testing.T) {
	store := NewInmemSnapshotStore()

	// Create a snapshot with test data
	sink, err := store.Create(
		raft.SnapshotVersionMax,
		1, // index
		1, // term
		raft.Configuration{},
		0,   // configurationIndex
		nil, // transport
	)
	if err != nil {
		t.Fatalf("Failed to create snapshot: %v", err)
	}

	testData := []byte("test snapshot data for open")
	_, err = sink.Write(testData)
	if err != nil {
		t.Errorf("Failed to write to snapshot: %v", err)
	}
	err = sink.Close()
	if err != nil {
		t.Errorf("Failed to close snapshot sink: %v", err)
	}

	// Get the snapshot ID from list
	snapshots, err := store.List()
	if err != nil {
		t.Fatalf("Failed to list snapshots: %v", err)
	}
	if len(snapshots) != 1 {
		t.Fatalf("Expected 1 snapshot, got %d", len(snapshots))
	}

	snapshotID := snapshots[0].ID

	// Open the snapshot
	meta, rc, err := store.Open(snapshotID)
	if err != nil {
		t.Fatalf("Failed to open snapshot: %v", err)
	}
	defer rc.Close()

	// Verify metadata
	if meta.Index != 1 {
		t.Errorf("Expected index 1, got %d", meta.Index)
	}
	if meta.Term != 1 {
		t.Errorf("Expected term 1, got %d", meta.Term)
	}

	// Read the data
	data, err := io.ReadAll(rc)
	if err != nil {
		t.Errorf("Failed to read snapshot data: %v", err)
	}
	if string(data) != string(testData) {
		t.Errorf("Expected data %s, got %s", string(testData), string(data))
	}
}

// TestInmemSnapshotStoreOpenNonExistent verifies error handling for non-existent snapshots
func TestInmemSnapshotStoreOpenNonExistent(t *testing.T) {
	store := NewInmemSnapshotStore()

	// Try to open non-existent snapshot
	_, _, err := store.Open("non-existent-id")
	if err == nil {
		t.Error("Expected error when opening non-existent snapshot")
	}
}

// TestInmemSnapshotSinkID verifies snapshot sink ID generation
func TestInmemSnapshotSinkID(t *testing.T) {
	store := NewInmemSnapshotStore()

	// Create multiple snapshots and verify unique IDs
	ids := make(map[string]bool)
	for i := 0; i < 3; i++ {
		sink, err := store.Create(
			raft.SnapshotVersionMax,
			uint64(i+1), // index
			1,           // term
			raft.Configuration{},
			0,   // configurationIndex
			nil, // transport
		)
		if err != nil {
			t.Fatalf("Failed to create snapshot %d: %v", i, err)
		}

		id := sink.ID()
		if id == "" {
			t.Errorf("Snapshot %d has empty ID", i)
		}
		if ids[id] {
			t.Errorf("Duplicate snapshot ID generated: %s", id)
		}
		ids[id] = true

		sink.Close()
	}
}

// TestInmemSnapshotSinkCancel verifies canceling snapshot works
func TestInmemSnapshotSinkCancel(t *testing.T) {
	store := NewInmemSnapshotStore()

	// Create a snapshot
	sink, err := store.Create(
		raft.SnapshotVersionMax,
		1, // index
		1, // term
		raft.Configuration{},
		0,   // configurationIndex
		nil, // transport
	)
	if err != nil {
		t.Fatalf("Failed to create snapshot: %v", err)
	}

	// Write some data
	_, err = sink.Write([]byte("test data"))
	if err != nil {
		t.Errorf("Failed to write to snapshot: %v", err)
	}

	// Cancel the snapshot
	err = sink.Cancel()
	if err != nil {
		t.Errorf("Failed to cancel snapshot: %v", err)
	}

	// Verify it's not in the list
	snapshots, err := store.List()
	if err != nil {
		t.Errorf("List returned error: %v", err)
	}
	if len(snapshots) != 0 {
		t.Errorf("Expected 0 snapshots after cancel, got %d", len(snapshots))
	}
}

// TestInmemSnapshotSinkWriteAfterClose verifies error handling for writing after close
func TestInmemSnapshotSinkWriteAfterClose(t *testing.T) {
	store := NewInmemSnapshotStore()

	// Create a snapshot
	sink, err := store.Create(
		raft.SnapshotVersionMax,
		1, // index
		1, // term
		raft.Configuration{},
		0,   // configurationIndex
		nil, // transport
	)
	if err != nil {
		t.Fatalf("Failed to create snapshot: %v", err)
	}

	// Close the sink
	err = sink.Close()
	if err != nil {
		t.Errorf("Failed to close snapshot sink: %v", err)
	}

	// Try to write after close
	_, err = sink.Write([]byte("more data"))
	if err != io.ErrClosedPipe {
		t.Errorf("Expected ErrClosedPipe when writing after close, got %v", err)
	}
}

// TestInmemSnapshotSinkDoubleClose verifies closing twice doesn't error
func TestInmemSnapshotSinkDoubleClose(t *testing.T) {
	store := NewInmemSnapshotStore()

	// Create a snapshot
	sink, err := store.Create(
		raft.SnapshotVersionMax,
		1, // index
		1, // term
		raft.Configuration{},
		0,   // configurationIndex
		nil, // transport
	)
	if err != nil {
		t.Fatalf("Failed to create snapshot: %v", err)
	}

	// Close the sink twice
	err = sink.Close()
	if err != nil {
		t.Errorf("Failed to close snapshot sink: %v", err)
	}
	err = sink.Close()
	if err != nil {
		t.Errorf("Second close should not error: %v", err)
	}
}

// TestInmemSnapshotStoreMultipleSnapshots verifies handling multiple snapshots
func TestInmemSnapshotStoreMultipleSnapshots(t *testing.T) {
	store := NewInmemSnapshotStore()

	// Create multiple snapshots
	snapshotsData := [][]byte{
		[]byte("snapshot 1 data"),
		[]byte("snapshot 2 data"),
		[]byte("snapshot 3 data"),
	}

	for i, data := range snapshotsData {
		sink, err := store.Create(
			raft.SnapshotVersionMax,
			uint64(i+1), // index
			uint64(i+1), // term
			raft.Configuration{},
			0,   // configurationIndex
			nil, // transport
		)
		if err != nil {
			t.Fatalf("Failed to create snapshot %d: %v", i, err)
		}

		_, err = sink.Write(data)
		if err != nil {
			t.Errorf("Failed to write to snapshot %d: %v", i, err)
		}
		err = sink.Close()
		if err != nil {
			t.Errorf("Failed to close snapshot %d: %v", i, err)
		}
	}

	// List all snapshots
	snapshots, err := store.List()
	if err != nil {
		t.Fatalf("Failed to list snapshots: %v", err)
	}
	if len(snapshots) != 3 {
		t.Errorf("Expected 3 snapshots, got %d", len(snapshots))
	}

	// Open and verify each snapshot
	for i, meta := range snapshots {
		_, rc, err := store.Open(meta.ID)
		if err != nil {
			t.Fatalf("Failed to open snapshot %d: %v", i, err)
		}

		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Errorf("Failed to read snapshot %d: %v", i, err)
		}

		if string(data) != string(snapshotsData[i]) {
			t.Errorf("Snapshot %d: expected data %s, got %s", i, string(snapshotsData[i]), string(data))
		}
	}
}
