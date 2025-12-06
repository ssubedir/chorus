package client

import "time"

// ClusterStatus represents the status of the cluster
type ClusterStatus struct {
	NodeID   string   `json:"node_id"`
	State    string   `json:"state"`
	Leader   string   `json:"leader"`
	LeaderID string   `json:"leader_id"`
	HTTPAddr string   `json:"http_addr"`
	GRPCAddr string   `json:"grpc_addr"`
	Nodes    []string `json:"nodes"`
	IsLeader bool     `json:"is_leader"`
}

// LeaderInfo represents leader information
type LeaderInfo struct {
	Leader   string `json:"leader"`
	LeaderID string `json:"leader_id"`
}

// NodeInfo represents information about a specific node
type NodeInfo struct {
	NodeID   string `json:"node_id"`
	State    string `json:"state"`
	HTTPAddr string `json:"http_addr"`
	GRPCAddr string `json:"grpc_addr"`
	IsLeader bool   `json:"is_leader"`
}

// KVPair represents a key-value pair
type KVPair struct {
	Key   string      `json:"key"`
	Value interface{} `json:"value"`
}

// ClientConfig represents the configuration for the HTTP client
type ClientConfig struct {
	ServerURL string        `json:"server_url"`
	Timeout   time.Duration `json:"timeout"`
}

// OutputFormat represents the output format type
type OutputFormat int

const (
	Table OutputFormat = iota
	JSON
	Raw
)

// String returns the string representation of OutputFormat
func (of OutputFormat) String() string {
	switch of {
	case Table:
		return "table"
	case JSON:
		return "json"
	case Raw:
		return "raw"
	default:
		return "table"
	}
}

// ParseOutputFormat parses a string into OutputFormat
func ParseOutputFormat(s string) OutputFormat {
	switch s {
	case "json":
		return JSON
	case "raw":
		return Raw
	default:
		return Table
	}
}
