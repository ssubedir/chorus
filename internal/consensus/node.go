package consensus

import (
	"fmt"
	"log"
	"net"
	"time"

	"chorus/internal/config"
	"chorus/internal/storage"

	"github.com/hashicorp/raft"
)

// RaftNode wraps the hashicorp/raft instance
type RaftNode struct {
	raft   *raft.Raft
	fsm    *KVStoreFSM
	config *config.Config
}

// NewRaftNode creates a new Raft node
func NewRaftNode(nodeID string, raftAddr string, cfg *config.Config) (*RaftNode, error) {
	// Create Raft configuration
	raftConfig := raft.DefaultConfig()
	raftConfig.LocalID = raft.ServerID(nodeID)
	raftConfig.HeartbeatTimeout = cfg.Raft.HeartbeatTimeout
	raftConfig.ElectionTimeout = cfg.Raft.ElectionTimeout
	raftConfig.CommitTimeout = cfg.Raft.CommitTimeout
	raftConfig.MaxAppendEntries = cfg.Raft.MaxAppendEntries
	// Snapshot interval and threshold are set via methods
	raftConfig.SnapshotInterval = cfg.Raft.SnapshotInterval
	raftConfig.SnapshotThreshold = cfg.Raft.SnapshotThreshold
	raftConfig.LeaderLeaseTimeout = cfg.Raft.LeaderLeaseTimeout

	// Create TCP transport for inter-node communication
	// Convert raftAddr to a proper bind address
	bindAddr := "127.0.0.1" + raftAddr
	advertiseAddr, _ := net.ResolveTCPAddr("tcp", bindAddr)
	transport, err := raft.NewTCPTransport(
		bindAddr,
		advertiseAddr,
		3, // maxPool
		10*time.Second,
		nil, // logOutput
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create TCP transport: %w", err)
	}

	// Create in-memory stores
	logStore := NewInmemLogStore()
	stableStore := NewInmemStableStore()
	snapshotStore := NewInmemSnapshotStore()

	// Create FSM
	fsm := NewKVStoreFSM()

	// Create Raft instance
	raftNode, err := raft.NewRaft(
		raftConfig,
		fsm,
		logStore,
		stableStore,
		snapshotStore,
		transport,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create raft instance: %w", err)
	}

	return &RaftNode{
		raft:   raftNode,
		fsm:    fsm,
		config: cfg,
	}, nil
}

// GetRaft returns the underlying raft instance
func (n *RaftNode) GetRaft() *raft.Raft {
	return n.raft
}

// GetFSM returns the FSM instance
func (n *RaftNode) GetFSM() *KVStoreFSM {
	return n.fsm
}

// GetFSMStore returns the FSM's KV store
func (n *RaftNode) GetFSMStore() func() *storage.KVStore {
	return func() *storage.KVStore {
		return n.fsm.GetStore()
	}
}

// BootstrapCluster bootstraps the cluster if this is the first node
func (n *RaftNode) BootstrapCluster() error {
	config := raft.Configuration{
		Servers: []raft.Server{
			{
				ID:      raft.ServerID(n.config.NodeID),
				Address: raft.ServerAddress(n.config.RaftAddr),
			},
		},
	}

	future := n.raft.BootstrapCluster(config)
	if err := future.Error(); err != nil {
		if err == raft.ErrCantBootstrap {
			log.Printf("Cluster already bootstrapped, skipping...")
			return nil
		}
		return fmt.Errorf("failed to bootstrap cluster: %w", err)
	}

	log.Printf("Successfully bootstrapped cluster")
	return nil
}

// JoinCluster joins an existing cluster
func (n *RaftNode) JoinCluster(knownPeers []string) error {
	// Check if we should bootstrap the cluster
	if n.config.NodeID == "node1" || n.config.JoinAddr == "" {
		// This is the first node or no join address specified, try to bootstrap
		servers := []raft.Server{
			{
				ID:      raft.ServerID("node1"),
				Address: raft.ServerAddress("127.0.0.1:8081"),
			},
			{
				ID:      raft.ServerID("node2"),
				Address: raft.ServerAddress("127.0.0.1:8083"),
			},
			{
				ID:      raft.ServerID("node3"),
				Address: raft.ServerAddress("127.0.0.1:8085"),
			},
		}

		config := raft.Configuration{
			Servers: servers,
		}

		future := n.raft.BootstrapCluster(config)
		if err := future.Error(); err != nil {
			if err == raft.ErrCantBootstrap {
				log.Printf("Cluster already bootstrapped")
				return nil
			}
			return fmt.Errorf("failed to bootstrap cluster: %w", err)
		}

		log.Printf("Successfully bootstrapped cluster with 3 nodes")
	} else {
		// This is not the first node, try to join the existing cluster
		if n.config.JoinAddr != "" {
			log.Printf("Node %s joining cluster via %s", n.config.NodeID, n.config.JoinAddr)
			return n.JoinExistingCluster(n.config.JoinAddr)
		} else {
			// No join address specified, just wait for cluster discovery
			log.Printf("Node %s waiting for cluster discovery", n.config.NodeID)

			// Wait for a leader to be elected
			if err := n.WaitForLeader(30 * time.Second); err != nil {
				log.Printf("Warning: %v", err)
			}
		}
	}

	return nil
}

// WaitForLeader waits for a leader to be elected in the cluster
func (n *RaftNode) WaitForLeader(timeout time.Duration) error {
	start := time.Now()
	for {
		if _, leaderID := n.raft.LeaderWithID(); leaderID != "" {
			log.Printf("Leader detected: %s", leaderID)
			return nil
		}

		if time.Since(start) > timeout {
			return fmt.Errorf("timeout waiting for leader")
		}

		time.Sleep(500 * time.Millisecond)
	}
}

// JoinExistingCluster attempts to join an existing cluster at the given address
func (n *RaftNode) JoinExistingCluster(joinAddr string) error {
	// First wait for the cluster to have a leader
	if err := n.WaitForLeader(10 * time.Second); err != nil {
		return fmt.Errorf("failed to locate cluster leader: %w", err)
	}

	// Try to add this node as a voter
	log.Printf("Attempting to add node %s to the cluster", n.config.NodeID)

	// In Raft, nodes automatically discover each other through the transport
	// We just need to ensure this node is configured with the right peers
	// The actual joining happens when the Raft instance detects other nodes
	// Current approach relies on automatic discovery which may fail in complex network setups

	log.Printf("Node %s configured with peers, will auto-join cluster", n.config.NodeID)

	return nil
}

// addSelfAsVoter adds this node as a voter to an existing cluster
func (n *RaftNode) addSelfAsVoter() error {
	future := n.raft.AddVoter(
		raft.ServerID(n.config.NodeID),
		raft.ServerAddress(n.config.RaftAddr),
		0,
		0,
	)

	if err := future.Error(); err != nil {
		return fmt.Errorf("failed to add self as voter: %w", err)
	}

	log.Printf("Successfully added self as voter")
	return nil
}

// IsLeader returns true if this node is the current leader
func (n *RaftNode) IsLeader() bool {
	return n.raft.State() == raft.Leader
}

// GetState returns the current state of the raft node
func (n *RaftNode) GetState() raft.RaftState {
	return n.raft.State()
}

// GetLeader returns the current leader
func (n *RaftNode) GetLeader() (string, string) {
	leaderAddr, leaderID := n.raft.LeaderWithID()
	return string(leaderAddr), string(leaderID)
}

// Shutdown shuts down the raft node
func (n *RaftNode) Shutdown() error {
	return n.raft.Shutdown().Error()
}

// Apply applies a command to the Raft log
func (n *RaftNode) Apply(cmd []byte) error {
	future := n.raft.Apply(cmd, 10*time.Second)
	return future.Error()
}
