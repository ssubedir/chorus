package config

import (
	"fmt"
	"math/rand"
	"net"
	"os"
	"time"
)

type Config struct {
	// Node identification
	NodeID  string `json:"node_id" yaml:"node_id"`
	DataDir string `json:"data_dir" yaml:"data_dir"`

	// Network addresses
	HTTPAddr string `json:"http_addr" yaml:"http_addr"`
	RaftAddr string `json:"raft_addr" yaml:"raft_addr"`

	// Cluster configuration
	JoinAddr string   `json:"join_addr" yaml:"join_addr"`
	Peers    []string `json:"peers" yaml:"peers"`

	// Raft configuration
	Raft RaftConfig `json:"raft" yaml:"raft"`
}

type RaftConfig struct {
	HeartbeatTimeout   time.Duration `json:"heartbeat_timeout" yaml:"heartbeat_timeout"`
	ElectionTimeout    time.Duration `json:"election_timeout" yaml:"election_timeout"`
	CommitTimeout      time.Duration `json:"commit_timeout" yaml:"commit_timeout"`
	MaxAppendEntries   int           `json:"max_append_entries" yaml:"max_append_entries"`
	SnapshotInterval   time.Duration `json:"snapshot_interval" yaml:"snapshot_interval"`
	SnapshotThreshold  uint64        `json:"snapshot_threshold" yaml:"snapshot_threshold"`
	LeaderLeaseTimeout time.Duration `json:"leader_lease_timeout" yaml:"leader_lease_timeout"`
}

func DefaultConfig() *Config {
	return &Config{
		NodeID:  generateNodeID(),
		DataDir: "./data",

		HTTPAddr: ":8080",
		RaftAddr: ":8081",

		JoinAddr: "",
		Peers:    make([]string, 0),

		Raft: RaftConfig{
			HeartbeatTimeout:   1 * time.Second,
			ElectionTimeout:    1 * time.Second,
			CommitTimeout:      50 * time.Millisecond,
			MaxAppendEntries:   64,
			SnapshotInterval:   30 * time.Second,
			SnapshotThreshold:  1024,
			LeaderLeaseTimeout: 500 * time.Millisecond,
		},
	}
}

func generateNodeID() string {
	hostname, _ := os.Hostname()
	if hostname == "" {
		hostname = "unknown"
	}

	// Add timestamp and random component for uniqueness
	timestamp := time.Now().UnixNano()
	random := rand.Intn(1000)

	return fmt.Sprintf("%s-%d-%d", hostname, timestamp, random)
}

func ValidateConfig(config *Config) error {
	if config.NodeID == "" {
		return fmt.Errorf("node_id cannot be empty")
	}

	if config.HTTPAddr == "" {
		return fmt.Errorf("http_addr cannot be empty")
	}

	if config.RaftAddr == "" {
		return fmt.Errorf("raft_addr cannot be empty")
	}

	// Validate addresses
	if _, err := net.ResolveTCPAddr("tcp", config.HTTPAddr); err != nil {
		return fmt.Errorf("invalid http_addr %s: %v", config.HTTPAddr, err)
	}

	if _, err := net.ResolveTCPAddr("tcp", config.RaftAddr); err != nil {
		return fmt.Errorf("invalid raft_addr %s: %v", config.RaftAddr, err)
	}

	// Validate raft timeouts
	if config.Raft.HeartbeatTimeout <= 0 {
		return fmt.Errorf("raft heartbeat_timeout must be positive")
	}

	if config.Raft.ElectionTimeout <= 0 {
		return fmt.Errorf("raft election_timeout must be positive")
	}

	// Ensure HTTP and Raft ports are different
	httpPort := getPort(config.HTTPAddr)
	raftPort := getPort(config.RaftAddr)
	if httpPort == raftPort {
		return fmt.Errorf("http_addr and raft_addr cannot use the same port")
	}

	return nil
}

func getPort(addr string) string {
	_, port, _ := net.SplitHostPort(addr)
	return port
}
