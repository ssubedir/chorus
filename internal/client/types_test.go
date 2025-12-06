package client

import (
	"testing"
)

// TestOutputFormatString verifies OutputFormat enum values convert to correct string representations
func TestOutputFormatString(t *testing.T) {
	tests := []struct {
		name     string
		format   OutputFormat
		expected string
	}{
		{
			name:     "Table format",
			format:   Table,
			expected: "table",
		},
		{
			name:     "JSON format",
			format:   JSON,
			expected: "json",
		},
		{
			name:     "Raw format",
			format:   Raw,
			expected: "raw",
		},
		{
			name:     "Unknown format",
			format:   OutputFormat(99),
			expected: "table",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.format.String()
			if result != tt.expected {
				t.Errorf("OutputFormat(%d).String() = %s, expected %s", int(tt.format), result, tt.expected)
			}
		})
	}
}

// TestParseOutputFormat verifies string inputs are correctly parsed into OutputFormat enum values
func TestParseOutputFormat(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected OutputFormat
	}{
		{
			name:     "Parse json",
			input:    "json",
			expected: JSON,
		},
		{
			name:     "Parse raw",
			input:    "raw",
			expected: Raw,
		},
		{
			name:     "Parse table",
			input:    "table",
			expected: Table,
		},
		{
			name:     "Parse JSON (case sensitive)",
			input:    "JSON",
			expected: Table, // Function doesn't handle uppercase
		},
		{
			name:     "Parse RAW (case sensitive)",
			input:    "RAW",
			expected: Table, // Function doesn't handle uppercase
		},
		{
			name:     "Parse TABLE (case sensitive)",
			input:    "TABLE",
			expected: Table, // Function doesn't handle uppercase
		},
		{
			name:     "Parse unknown format defaults to table",
			input:    "xml",
			expected: Table,
		},
		{
			name:     "Parse empty string defaults to table",
			input:    "",
			expected: Table,
		},
		{
			name:     "Parse invalid format defaults to table",
			input:    "invalid",
			expected: Table,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ParseOutputFormat(tt.input)
			if result != tt.expected {
				t.Errorf("ParseOutputFormat(%s) = %v, expected %v", tt.input, result, tt.expected)
			}
		})
	}
}

// TestRoundTripParse verifies OutputFormat can be converted to string and back without losing information
func TestRoundTripParse(t *testing.T) {
	formats := []OutputFormat{Table, JSON, Raw}

	for _, format := range formats {
		t.Run(format.String(), func(t *testing.T) {
			// Convert to string
			str := format.String()

			// Parse back
			parsed := ParseOutputFormat(str)

			// Should be the same
			if parsed != format {
				t.Errorf("Round-trip failed: %v -> %s -> %v", format, str, parsed)
			}
		})
	}
}

// TestClientConfigDefaults verifies ClientConfig structure stores values correctly
func TestClientConfigDefaults(t *testing.T) {
	cfg := ClientConfig{
		ServerURL: "http://localhost:8080",
		Timeout:   5,
	}

	if cfg.ServerURL != "http://localhost:8080" {
		t.Errorf("Expected ServerURL 'http://localhost:8080', got '%s'", cfg.ServerURL)
	}
}

// TestClusterStatusStructure verifies ClusterStatus structure stores cluster information correctly
func TestClusterStatusStructure(t *testing.T) {
	status := ClusterStatus{
		NodeID:   "node1",
		State:    "Leader",
		Leader:   "node1",
		LeaderID: "node1-id",
		HTTPAddr: "http://localhost:8080",
		GRPCAddr: "localhost:8081",
		Nodes:    []string{"node1", "node2", "node3"},
		IsLeader: true,
	}

	if status.NodeID != "node1" {
		t.Errorf("Expected NodeID 'node1', got '%s'", status.NodeID)
	}

	if len(status.Nodes) != 3 {
		t.Errorf("Expected 3 nodes, got %d", len(status.Nodes))
	}
}

// TestLeaderInfoStructure verifies LeaderInfo structure stores leader information correctly
func TestLeaderInfoStructure(t *testing.T) {
	leader := LeaderInfo{
		Leader:   "node1",
		LeaderID: "node1-id",
	}

	if leader.Leader != "node1" {
		t.Errorf("Expected Leader 'node1', got '%s'", leader.Leader)
	}

	if leader.LeaderID != "node1-id" {
		t.Errorf("Expected LeaderID 'node1-id', got '%s'", leader.LeaderID)
	}
}

// TestNodeInfoStructure verifies NodeInfo structure stores node details correctly
func TestNodeInfoStructure(t *testing.T) {
	info := NodeInfo{
		NodeID:   "node1",
		State:    "Leader",
		HTTPAddr: "http://localhost:8080",
		GRPCAddr: "localhost:8081",
		IsLeader: true,
	}

	if info.NodeID != "node1" {
		t.Errorf("Expected NodeID 'node1', got '%s'", info.NodeID)
	}

	if info.IsLeader != true {
		t.Errorf("Expected IsLeader true, got %v", info.IsLeader)
	}
}

// TestKVPairStructure verifies KVPair structure stores key-value pairs correctly
func TestKVPairStructure(t *testing.T) {
	kv := KVPair{
		Key:   "test-key",
		Value: "test-value",
	}

	if kv.Key != "test-key" {
		t.Errorf("Expected Key 'test-key', got '%s'", kv.Key)
	}

	if kv.Value != "test-value" {
		t.Errorf("Expected Value 'test-value', got %v", kv.Value)
	}
}

// TestKVPairWithComplexValue verifies KVPair can handle nested objects and arrays as values
func TestKVPairWithComplexValue(t *testing.T) {
	complexValue := map[string]interface{}{
		"nested": map[string]string{
			"key": "value",
		},
		"array": []int{1, 2, 3},
	}

	kv := KVPair{
		Key:   "complex-key",
		Value: complexValue,
	}

	if kv.Key != "complex-key" {
		t.Errorf("Expected Key 'complex-key', got '%s'", kv.Key)
	}

	// Test that complex values are stored correctly
	nested, ok := kv.Value.(map[string]interface{})
	if !ok {
		t.Fatal("Could not assert Value as map[string]interface{}")
	}

	if nested["nested"] == nil {
		t.Error("Expected nested map in value")
	}
}
