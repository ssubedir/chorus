package client

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// captureOutput captures stdout from a function
func captureOutput(fn func()) string {
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	fn()

	w.Close()
	os.Stdout = oldStdout

	var buf bytes.Buffer
	buf.ReadFrom(r)
	return buf.String()
}

// TestPrintJSON verifies JSON output formatting for different data types
func TestPrintJSON(t *testing.T) {
	tests := []struct {
		name     string
		data     interface{}
		contains []string // Check for these substrings instead of exact match
	}{
		{
			name:     "Simple string",
			data:     "test",
			contains: []string{"\"test\""},
		},
		{
			name:     "Simple number",
			data:     42,
			contains: []string{"42"},
		},
		{
			name: "Simple object",
			data: map[string]string{
				"key": "value",
			},
			contains: []string{"\"key\"", "\"value\""},
		},
		{
			name: "Complex object",
			data: ClusterStatus{
				NodeID:   "node1",
				State:    "Leader",
				Leader:   "node1",
				LeaderID: "node1-id",
				HTTPAddr: "http://localhost:8080",
				GRPCAddr: "localhost:8081",
				Nodes:    []string{"node1", "node2", "node3"},
				IsLeader: true,
			},
			contains: []string{"node_id", "node1", "state", "Leader", "is_leader", "true"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output := captureOutput(func() {
				PrintJSON(tt.data)
			})

			for _, expected := range tt.contains {
				if !strings.Contains(output, expected) {
					t.Errorf("PrintJSON() output = %q, expected to contain %q", output, expected)
				}
			}
		})
	}
}

// TestPrintClusterStatus verifies cluster status can be displayed in JSON, raw, and table formats
func TestPrintClusterStatus(t *testing.T) {
	status := &ClusterStatus{
		NodeID:   "node1",
		State:    "Leader",
		Leader:   "node1",
		LeaderID: "node1-id",
		HTTPAddr: "http://localhost:8080",
		GRPCAddr: "localhost:8081",
		Nodes:    []string{"node1", "node2", "node3"},
		IsLeader: true,
	}

	tests := []struct {
		name   string
		format OutputFormat
		check  func(string) bool
	}{
		{
			name:   "JSON format",
			format: JSON,
			check: func(output string) bool {
				var result ClusterStatus
				err := json.Unmarshal([]byte(output), &result)
				return err == nil && result.NodeID == "node1"
			},
		},
		{
			name:   "Raw format",
			format: Raw,
			check: func(output string) bool {
				return strings.Contains(output, "NodeID: node1") &&
					strings.Contains(output, "State: Leader") &&
					strings.Contains(output, "IsLeader: true")
			},
		},
		{
			name:   "Table format",
			format: Table,
			check: func(output string) bool {
				return strings.Contains(output, "+") &&
					strings.Contains(output, "|") &&
					strings.Contains(output, "node1")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output := captureOutput(func() {
				PrintClusterStatus(status, tt.format)
			})

			if !tt.check(output) {
				t.Errorf("PrintClusterStatus() format=%v failed check. Output: %q", tt.format, output)
			}
		})
	}
}

// TestPrintLeader verifies leader information can be displayed in JSON, raw, and table formats
func TestPrintLeader(t *testing.T) {
	leader := &LeaderInfo{
		Leader:   "node1",
		LeaderID: "node1-id",
	}

	tests := []struct {
		name   string
		format OutputFormat
		check  func(string) bool
	}{
		{
			name:   "JSON format",
			format: JSON,
			check: func(output string) bool {
				var result LeaderInfo
				err := json.Unmarshal([]byte(output), &result)
				return err == nil && result.Leader == "node1"
			},
		},
		{
			name:   "Raw format",
			format: Raw,
			check: func(output string) bool {
				return strings.Contains(output, "Leader: node1") &&
					strings.Contains(output, "LeaderID: node1-id")
			},
		},
		{
			name:   "Table format",
			format: Table,
			check: func(output string) bool {
				return strings.Contains(output, "+") &&
					strings.Contains(output, "|") &&
					strings.Contains(output, "node1")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output := captureOutput(func() {
				PrintLeader(leader, tt.format)
			})

			if !tt.check(output) {
				t.Errorf("PrintLeader() format=%v failed check. Output: %q", tt.format, output)
			}
		})
	}
}

// TestPrintNodes verifies node lists can be displayed in JSON, raw, and table formats
func TestPrintNodes(t *testing.T) {
	nodes := []string{"node1", "node2", "node3"}

	tests := []struct {
		name   string
		format OutputFormat
		check  func(string) bool
	}{
		{
			name:   "JSON format",
			format: JSON,
			check: func(output string) bool {
				var result []string
				err := json.Unmarshal([]byte(output), &result)
				return err == nil && len(result) == 3
			},
		},
		{
			name:   "Raw format",
			format: Raw,
			check: func(output string) bool {
				lines := strings.Split(strings.TrimSpace(output), "\n")
				return len(lines) == 3 &&
					strings.Contains(output, "node1") &&
					strings.Contains(output, "node2") &&
					strings.Contains(output, "node3")
			},
		},
		{
			name:   "Table format",
			format: Table,
			check: func(output string) bool {
				return strings.Contains(output, "+") &&
					strings.Contains(output, "|") &&
					strings.Contains(output, "node1")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output := captureOutput(func() {
				PrintNodes(nodes, tt.format)
			})

			if !tt.check(output) {
				t.Errorf("PrintNodes() format=%v failed check. Output: %q", tt.format, output)
			}
		})
	}
}

// TestPrintKVList verifies key-value pairs can be displayed in JSON, raw, and table formats
func TestPrintKVList(t *testing.T) {
	kvs := []KVPair{
		{Key: "key1", Value: "value1"},
		{Key: "key2", Value: 42},
		{Key: "key3", Value: true},
	}

	tests := []struct {
		name   string
		format OutputFormat
		check  func(string) bool
	}{
		{
			name:   "JSON format",
			format: JSON,
			check: func(output string) bool {
				var result []KVPair
				err := json.Unmarshal([]byte(output), &result)
				return err == nil && len(result) == 3
			},
		},
		{
			name:   "Raw format",
			format: Raw,
			check: func(output string) bool {
				return strings.Contains(output, "key1=value1") &&
					strings.Contains(output, "key2=42") &&
					strings.Contains(output, "key3=true")
			},
		},
		{
			name:   "Table format",
			format: Table,
			check: func(output string) bool {
				return strings.Contains(output, "+") &&
					strings.Contains(output, "KEY") &&
					strings.Contains(output, "VALUE") &&
					strings.Contains(output, "key1")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output := captureOutput(func() {
				PrintKVList(kvs, tt.format)
			})

			if !tt.check(output) {
				t.Errorf("PrintKVList() format=%v failed check. Output: %q", tt.format, output)
			}
		})
	}
}

// TestPrintKVValue verifies individual key-value pairs can be displayed in JSON, raw, and table formats
func TestPrintKVValue(t *testing.T) {
	tests := []struct {
		name   string
		key    string
		value  interface{}
		format OutputFormat
		check  func(string) bool
	}{
		{
			name:   "String value JSON format",
			key:    "test-key",
			value:  "test-value",
			format: JSON,
			check: func(output string) bool {
				var result map[string]interface{}
				err := json.Unmarshal([]byte(output), &result)
				return err == nil && result["test-key"] == "test-value"
			},
		},
		{
			name:   "Number value JSON format",
			key:    "number-key",
			value:  42,
			format: JSON,
			check: func(output string) bool {
				var result map[string]interface{}
				err := json.Unmarshal([]byte(output), &result)
				return err == nil && result["number-key"] == float64(42)
			},
		},
		{
			name:   "String value Raw format",
			key:    "test-key",
			value:  "test-value",
			format: Raw,
			check: func(output string) bool {
				return strings.TrimSpace(output) == "test-value"
			},
		},
		{
			name:   "Number value Raw format",
			key:    "number-key",
			value:  42,
			format: Raw,
			check: func(output string) bool {
				return strings.TrimSpace(output) == "42"
			},
		},
		{
			name:   "Table format",
			key:    "test-key",
			value:  "test-value",
			format: Table,
			check: func(output string) bool {
				return strings.Contains(output, "+") &&
					strings.Contains(output, "KEY") &&
					strings.Contains(output, "VALUE") &&
					strings.Contains(output, "test-key") &&
					strings.Contains(output, "test-value")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output := captureOutput(func() {
				PrintKVValue(tt.key, tt.value, tt.format)
			})

			if !tt.check(output) {
				t.Errorf("PrintKVValue() key=%s value=%v format=%v failed check. Output: %q",
					tt.key, tt.value, tt.format, output)
			}
		})
	}
}

// TestPrintNodeInfo verifies node information can be displayed in JSON, raw, and table formats
func TestPrintNodeInfo(t *testing.T) {
	info := &NodeInfo{
		NodeID:   "node1",
		State:    "Leader",
		HTTPAddr: "http://localhost:8080",
		GRPCAddr: "localhost:8081",
		IsLeader: true,
	}

	tests := []struct {
		name   string
		format OutputFormat
		check  func(string) bool
	}{
		{
			name:   "JSON format",
			format: JSON,
			check: func(output string) bool {
				var result NodeInfo
				err := json.Unmarshal([]byte(output), &result)
				return err == nil && result.NodeID == "node1"
			},
		},
		{
			name:   "Raw format",
			format: Raw,
			check: func(output string) bool {
				return strings.Contains(output, "NodeID: node1") &&
					strings.Contains(output, "State: Leader") &&
					strings.Contains(output, "HTTPAddr: http://localhost:8080")
			},
		},
		{
			name:   "Table format",
			format: Table,
			check: func(output string) bool {
				return strings.Contains(output, "+") &&
					strings.Contains(output, "|") &&
					strings.Contains(output, "node1")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output := captureOutput(func() {
				PrintNodeInfo(info, tt.format)
			})

			if !tt.check(output) {
				t.Errorf("PrintNodeInfo() format=%v failed check. Output: %q", tt.format, output)
			}
		})
	}
}

// TestPrintMessages verifies user notification messages are formatted correctly with appropriate icons
func TestPrintMessages(t *testing.T) {
	tests := []struct {
		name     string
		function func(string)
		message  string
		expected string
	}{
		{
			name:     "PrintSuccess",
			function: PrintSuccess,
			message:  "Success message",
			expected: "✓ Success message\n",
		},
		{
			name:     "PrintError",
			function: PrintError,
			message:  "Error message",
			expected: "✗ Error: Error message\n",
		},
		{
			name:     "PrintWarning",
			function: PrintWarning,
			message:  "Warning message",
			expected: "⚠ Warning: Warning message\n",
		},
		{
			name:     "PrintInfo",
			function: PrintInfo,
			message:  "Info message",
			expected: "ℹ Info message\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output := captureOutput(func() {
				tt.function(tt.message)
			})

			if output != tt.expected {
				t.Errorf("%s() output = %q, expected %q", tt.name, output, tt.expected)
			}
		})
	}
}

// TestPrintKVValueTruncation verifies long values are properly truncated with ellipsis in table format
func TestPrintKVValueTruncation(t *testing.T) {
	longValue := strings.Repeat("a", 100)

	output := captureOutput(func() {
		PrintKVValue("key", longValue, Table)
	})

	// Check that output contains truncation indicator
	if !strings.Contains(output, "...") {
		t.Errorf("Expected long value to be truncated with '...' in table format, got: %q", output)
	}
}
