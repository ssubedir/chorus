package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

const (
	cliPath   = "../bin/chorus-cli"
	node1HTTP = "http://localhost:8080"
	node2HTTP = "http://localhost:8082"
	node3HTTP = "http://localhost:8084"
)

var (
	cliExists      bool
	clusterRunning bool
)

// TestMain runs once before all tests to check prerequisites
func TestMain(m *testing.M) {
	// Check if CLI binary exists
	if _, err := os.Stat(cliPath); os.IsNotExist(err) {
		fmt.Printf("⚠ Warning: CLI binary not found at %s\n", cliPath)
		fmt.Printf("  Run 'make build' to build the CLI binary\n")
		cliExists = false
	} else {
		cliExists = true
	}

	// Check if cluster is running
	if cliExists {
		if !checkClusterHealth() {
			fmt.Printf("⚠ Warning: Cluster is not running or not accessible\n")
			fmt.Printf("  Start the cluster with: ./scripts/cluster.sh\n")
			clusterRunning = false
		} else {
			clusterRunning = true
			fmt.Printf("✓ Cluster is running and accessible\n")
		}
	}

	// Run tests
	code := m.Run()
	os.Exit(code)
}

// checkClusterHealth checks if the cluster is accessible
func checkClusterHealth() bool {
	// Try all nodes to find if cluster is running
	nodes := []string{node1HTTP, node2HTTP, node3HTTP}
	client := &http.Client{Timeout: 5 * time.Second}

	for _, nodeURL := range nodes {
		resp, err := client.Get(nodeURL + "/cluster/status")
		if err == nil {
			defer resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return true
			}
		}
	}
	return false
}

// TestData represents a test key-value pair
type TestData struct {
	Key   string      `json:"key"`
	Value interface{} `json:"value"`
}

// ClusterStatus represents the cluster status response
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

// runCLI executes a CLI command and returns stdout, stderr, and error
func runCLI(args ...string) (stdout, stderr string, err error) {
	cmd := exec.Command(cliPath, args...)
	var stdoutBuf, stderrBuf bytes.Buffer
	cmd.Stdout = &stdoutBuf
	cmd.Stderr = &stderrBuf

	err = cmd.Run()
	return stdoutBuf.String(), stderrBuf.String(), err
}

// runCLIWithTimeout executes a CLI command with timeout
func runCLIWithTimeout(timeout time.Duration, args ...string) (stdout, stderr string, err error) {
	cmd := exec.Command(cliPath, args...)
	var stdoutBuf, stderrBuf bytes.Buffer
	cmd.Stdout = &stdoutBuf
	cmd.Stderr = &stderrBuf

	done := make(chan error, 1)
	go func() {
		done <- cmd.Run()
	}()

	select {
	case <-time.After(timeout):
		cmd.Process.Kill()
		return "", "", fmt.Errorf("command timed out after %v", timeout)
	case err := <-done:
		return stdoutBuf.String(), stderrBuf.String(), err
	}
}

// TestClusterHealth tests the overall cluster health
func TestClusterHealth(t *testing.T) {
	if !cliExists {
		t.Skip("CLI binary not found. Run 'make build' first.")
	}
	if !clusterRunning {
		t.Skip("Cluster not running. Start with: ../../scripts/cluster.sh")
	}

	stdout, stderr, err := runCLI("cluster", "health", "--timeout", "15s")
	if err != nil {
		t.Fatalf("Cluster health check failed: %v\nstderr: %s", err, stderr)
	}

	if !strings.Contains(stdout, "Cluster is healthy") {
		t.Errorf("Expected healthy cluster status, got: %s", stdout)
	}

	t.Logf("Cluster health output:\n%s", stdout)
}

// TestClusterStatus tests cluster status command on all nodes
func TestClusterStatus(t *testing.T) {
	if !cliExists {
		t.Skip("CLI binary not found. Run 'make build' first.")
	}
	if !clusterRunning {
		t.Skip("Cluster not running. Start with: ../../scripts/cluster.sh")
	}

	nodes := []string{node1HTTP, node2HTTP, node3HTTP}
	expectedNodes := []string{"node1", "node2", "node3"}

	for _, serverURL := range nodes {
		t.Run(fmt.Sprintf("Node%s", strings.Split(serverURL, ":")[2]), func(t *testing.T) {
			stdout, stderr, err := runCLI("--server", serverURL, "cluster", "status", "-o", "json")
			if err != nil {
				t.Fatalf("Cluster status failed: %v\nstderr: %s", err, stderr)
			}

			// Parse JSON output
			var status ClusterStatus
			if err := json.Unmarshal([]byte(stdout), &status); err != nil {
				t.Fatalf("Failed to parse cluster status JSON: %v\nOutput: %s", err, stdout)
			}

			// Verify expected nodes are present
			for _, expectedNode := range expectedNodes {
				found := false
				for _, node := range status.Nodes {
					if node == expectedNode {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("Expected node %s not found in cluster status", expectedNode)
				}
			}

			t.Logf("Node %s status: %s, Leader: %s", status.NodeID, status.State, status.Leader)
		})
	}
}

// TestKeyValueOperations tests basic CRUD operations
func TestKeyValueOperations(t *testing.T) {
	if !cliExists {
		t.Skip("CLI binary not found. Run 'make build' first.")
	}
	if !clusterRunning {
		t.Skip("Cluster not running. Start with: ../../scripts/cluster.sh")
	}

	testKey := fmt.Sprintf("test-key-%d", time.Now().UnixNano())
	testValue := fmt.Sprintf("test-value-%d", time.Now().UnixNano())

	// Test SET operation
	stdout, stderr, err := runCLI("kv", "set", testKey, testValue)
	if err != nil {
		t.Fatalf("SET operation failed: %v\nstderr: %s", err, stderr)
	}

	if !strings.Contains(stdout, "set successfully") {
		t.Errorf("Expected success message, got: %s", stdout)
	}

	// Test GET operation
	stdout, stderr, err = runCLI("kv", "get", testKey)
	if err != nil {
		t.Fatalf("GET operation failed: %v\nstderr: %s", err, stderr)
	}

	if !strings.Contains(stdout, testValue) {
		t.Errorf("Expected value %s, got: %s", testValue, stdout)
	}

	// Test LIST operation
	stdout, stderr, err = runCLI("kv", "list")
	if err != nil {
		t.Fatalf("LIST operation failed: %v\nstderr: %s", err, stderr)
	}

	if !strings.Contains(stdout, testKey) {
		t.Errorf("Expected key %s in list, got: %s", testKey, stdout)
	}

	// Test DELETE operation
	stdout, stderr, err = runCLI("kv", "delete", testKey)
	if err != nil {
		t.Fatalf("DELETE operation failed: %v\nstderr: %s", err, stderr)
	}

	if !strings.Contains(stdout, "deleted successfully") {
		t.Errorf("Expected delete success message, got: %s", stdout)
	}

	// Verify key is deleted
	_, _, err = runCLI("kv", "get", testKey)
	if err == nil {
		t.Error("Expected error when getting deleted key, but got none")
	}

	t.Log("Successfully completed CRUD operations")
}

// TestFollowerRedirect tests write operations on follower nodes
func TestFollowerRedirect(t *testing.T) {
	if !cliExists {
		t.Skip("CLI binary not found. Run 'make build' first.")
	}
	if !clusterRunning {
		t.Skip("Cluster not running. Start with: ../../scripts/cluster.sh")
	}

	// Find a follower node
	var followerURL string
	nodes := []string{node1HTTP, node2HTTP, node3HTTP}

	for _, serverURL := range nodes {
		stdout, stderr, err := runCLI("--server", serverURL, "cluster", "status", "-o", "json")
		if err != nil {
			t.Fatalf("Failed to get cluster status: %v\nstderr: %s", err, stderr)
		}

		var status ClusterStatus
		if err := json.Unmarshal([]byte(stdout), &status); err != nil {
			t.Fatalf("Failed to parse cluster status: %v", err)
		}

		if !status.IsLeader {
			followerURL = serverURL
			break
		}
	}

	if followerURL == "" {
		t.Skip("No follower node found for redirect test")
	}

	testKey := fmt.Sprintf("redirect-test-%d", time.Now().UnixNano())
	testValue := "redirect works!"

	// Test SET on follower (should redirect)
	stdout, stderr, err := runCLI("--server", followerURL, "kv", "set", testKey, testValue)
	if err != nil {
		t.Fatalf("SET on follower failed: %v\nstderr: %s", err, stderr)
	}

	// Check for redirect messages
	if !strings.Contains(stderr, "Connected to follower node") {
		t.Errorf("Expected follower warning message in stderr: %s", stderr)
	}

	if !strings.Contains(stderr, "Redirecting to leader") {
		t.Errorf("Expected redirect message in stderr: %s", stderr)
	}

	if !strings.Contains(stdout, "set successfully") {
		t.Errorf("Expected success message, got: %s", stdout)
	}

	// Wait a moment for replication
	time.Sleep(500 * time.Millisecond)

	// Verify key was set by getting it first from leader (avoid follower read issues)
	_, _, err = runCLI("kv", "get", testKey)
	if err != nil {
		t.Fatalf("Failed to retrieve test key before delete: %v", err)
	}

	// Test DELETE on follower (should redirect)
	stdout, stderr, err = runCLI("--server", followerURL, "kv", "delete", testKey)
	if err != nil {
		t.Fatalf("DELETE on follower failed: %v\nstderr: %s", err, stderr)
	}

	if !strings.Contains(stderr, "Connected to follower node") {
		t.Errorf("Expected follower warning message in stderr: %s", stderr)
	}

	if !strings.Contains(stdout, "deleted successfully") {
		t.Errorf("Expected delete success message, got: %s", stdout)
	}

	t.Logf("Successfully tested follower redirect on %s", followerURL)
}

// TestDataReplication tests data replication across nodes
func TestDataReplication(t *testing.T) {
	if !cliExists {
		t.Skip("CLI binary not found. Run 'make build' first.")
	}
	if !clusterRunning {
		t.Skip("Cluster not running. Start with: ../../scripts/cluster.sh")
	}

	testKey := fmt.Sprintf("replication-test-%d", time.Now().UnixNano())
	testValue := fmt.Sprintf("replicated-value-%d", time.Now().UnixNano())

	// Set key on leader
	_, _, err := runCLI("kv", "set", testKey, testValue)
	if err != nil {
		t.Fatalf("Failed to set test key: %v", err)
	}

	// Wait a moment for replication
	time.Sleep(2 * time.Second)

	// Verify on all nodes
	nodes := []string{node1HTTP, node2HTTP, node3HTTP}
	for _, serverURL := range nodes {
		t.Run(fmt.Sprintf("ReplicationTo%s", strings.Split(serverURL, ":")[2]), func(t *testing.T) {
			stdout, stderr, err := runCLI("--server", serverURL, "kv", "get", testKey)
			if err != nil {
				t.Fatalf("Failed to get key from %s: %v\nstderr: %s", serverURL, err, stderr)
			}

			if !strings.Contains(stdout, testValue) {
				t.Errorf("Expected value %s on %s, got: %s", testValue, serverURL, stdout)
			}
		})
	}

	// Clean up
	runCLI("kv", "delete", testKey)

	t.Log("Successfully verified data replication across all nodes")
}

// TestOutputFormats tests different output formats
func TestOutputFormats(t *testing.T) {
	if !cliExists {
		t.Skip("CLI binary not found. Run 'make build' first.")
	}
	if !clusterRunning {
		t.Skip("Cluster not running. Start with: ../../scripts/cluster.sh")
	}

	testKey := fmt.Sprintf("format-test-%d", time.Now().UnixNano())
	testValue := fmt.Sprintf("format-value-%d", time.Now().UnixNano())

	// Set a test key
	runCLI("kv", "set", testKey, testValue)
	defer runCLI("kv", "delete", testKey)

	// Test JSON format
	stdout, stderr, err := runCLI("kv", "get", testKey, "-o", "json")
	if err != nil {
		t.Fatalf("JSON format test failed: %v\nstderr: %s", err, stderr)
	}

	var jsonOutput map[string]interface{}
	if err := json.Unmarshal([]byte(stdout), &jsonOutput); err != nil {
		t.Errorf("Failed to parse JSON output: %v", err)
	}

	// Test table format
	stdout, stderr, err = runCLI("kv", "get", testKey, "-o", "table")
	if err != nil {
		t.Fatalf("Table format test failed: %v\nstderr: %s", err, stderr)
	}

	if !strings.Contains(stdout, "KEY") || !strings.Contains(stdout, "VALUE") {
		t.Errorf("Expected table headers in output: %s", stdout)
	}

	// Test raw format
	stdout, stderr, err = runCLI("kv", "get", testKey, "-o", "raw")
	if err != nil {
		t.Fatalf("Raw format test failed: %v\nstderr: %s", err, stderr)
	}

	if strings.TrimSpace(stdout) != testValue {
		t.Errorf("Expected raw value '%s', got: '%s'", testValue, strings.TrimSpace(stdout))
	}

	t.Log("Successfully tested all output formats")
}

// TestErrorHandling tests error conditions
func TestErrorHandling(t *testing.T) {
	if !cliExists {
		t.Skip("CLI binary not found. Run 'make build' first.")
	}
	if !clusterRunning {
		t.Skip("Cluster not running. Start with: ../../scripts/cluster.sh")
	}

	// Test getting non-existent key
	_, stderr, err := runCLI("kv", "get", "non-existent-key-12345")
	if err == nil {
		t.Error("Expected error when getting non-existent key, but got none")
	}

	if !strings.Contains(stderr, "key not found") {
		t.Errorf("Expected 'key not found' error, got: %s", stderr)
	}

	// Test deleting non-existent key
	_, stderr, err = runCLI("kv", "delete", "non-existent-key-12345")
	if err == nil {
		t.Error("Expected error when deleting non-existent key, but got none")
	}

	if !strings.Contains(stderr, "key not found") {
		t.Errorf("Expected 'key not found' error, got: %s", stderr)
	}

	// Test connecting to non-existent server
	_, stderr, err = runCLI("--server", "http://localhost:9999", "cluster", "status")
	if err == nil {
		t.Error("Expected error when connecting to non-existent server")
	}

	// The error message might vary, so we just check that there is an error
	if err == nil {
		t.Error("Expected connection error")
	}

	t.Log("Successfully tested error handling")
}

// TestComplexValues tests complex data types
func TestComplexValues(t *testing.T) {
	if !cliExists {
		t.Skip("CLI binary not found. Run 'make build' first.")
	}
	if !clusterRunning {
		t.Skip("Cluster not running. Start with: ../../scripts/cluster.sh")
	}

	// Test JSON value
	jsonKey := "json-config"
	jsonValue := `{"debug": true, "port": 8080, "features": ["auth", "logging"]}`

	_, _, err := runCLI("kv", "set", jsonKey, jsonValue)
	if err != nil {
		t.Fatalf("Failed to set JSON value: %v", err)
	}
	defer runCLI("kv", "delete", jsonKey)

	stdout, _, err := runCLI("kv", "get", jsonKey)
	if err != nil {
		t.Fatalf("Failed to get JSON value: %v", err)
	}

	if !strings.Contains(stdout, "debug") && !strings.Contains(stdout, "8080") {
		t.Errorf("JSON value not properly stored/retrieved: %s", stdout)
	}

	// Test numeric value with --parse flag
	numberKey := "number-test"
	numberValue := "42"

	_, _, err = runCLI("kv", "set", numberKey, numberValue, "--parse")
	if err != nil {
		t.Fatalf("Failed to set numeric value: %v", err)
	}
	defer runCLI("kv", "delete", numberKey)

	stdout, _, err = runCLI("kv", "get", numberKey)
	if err != nil {
		t.Fatalf("Failed to get numeric value: %v", err)
	}

	if !strings.Contains(stdout, "42") {
		t.Errorf("Numeric value not properly stored/retrieved: %s", stdout)
	}

	t.Log("Successfully tested complex data types")
}

// TestPerformance is a basic performance test
func TestPerformance(t *testing.T) {
	if !cliExists {
		t.Skip("CLI binary not found. Run 'make build' first.")
	}
	if !clusterRunning {
		t.Skip("Cluster not running. Start with: ../../scripts/cluster.sh")
	}

	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	numOps := 100
	start := time.Now()

	// Perform multiple SET operations
	for i := 0; i < numOps; i++ {
		key := fmt.Sprintf("perf-test-%d", i)
		value := fmt.Sprintf("value-%d", i)
		_, _, err := runCLI("kv", "set", key, value)
		if err != nil {
			t.Fatalf("Failed to set key %s: %v", key, err)
		}
	}

	setDuration := time.Since(start)

	// Perform multiple GET operations
	start = time.Now()
	for i := 0; i < numOps; i++ {
		key := fmt.Sprintf("perf-test-%d", i)
		_, _, err := runCLI("kv", "get", key)
		if err != nil {
			t.Fatalf("Failed to get key %s: %v", key, err)
		}
	}

	getDuration := time.Since(start)

	// Cleanup
	for i := 0; i < numOps; i++ {
		key := fmt.Sprintf("perf-test-%d", i)
		runCLI("kv", "delete", key)
	}

	t.Logf("Performance: %d SET operations in %v (%.2f ops/sec)", numOps, setDuration, float64(numOps)/setDuration.Seconds())
	t.Logf("Performance: %d GET operations in %v (%.2f ops/sec)", numOps, getDuration, float64(numOps)/getDuration.Seconds())

	// Basic performance assertions (adjust as needed)
	if setDuration > 30*time.Second {
		t.Errorf("SET operations too slow: %v for %d operations", setDuration, numOps)
	}

	if getDuration > 10*time.Second {
		t.Errorf("GET operations too slow: %v for %d operations", getDuration, numOps)
	}
}

// TestNodeInfo tests node information commands
func TestNodeInfo(t *testing.T) {
	if !cliExists {
		t.Skip("CLI binary not found. Run 'make build' first.")
	}
	if !clusterRunning {
		t.Skip("Cluster not running. Start with: ../../scripts/cluster.sh")
	}

	nodes := []string{node1HTTP, node2HTTP, node3HTTP}

	for _, serverURL := range nodes {
		t.Run(fmt.Sprintf("NodeInfo%s", strings.Split(serverURL, ":")[2]), func(t *testing.T) {
			stdout, stderr, err := runCLI("--server", serverURL, "node", "info")
			if err != nil {
				t.Fatalf("Node info failed: %v\nstderr: %s", err, stderr)
			}

			// Check for expected content (node IDs and states)
			expectedContent := []string{"node1", "node2", "node3", "Leader", "Follower"}
			foundAny := false
			for _, content := range expectedContent {
				if strings.Contains(stdout, content) {
					foundAny = true
					break
				}
			}

			if !foundAny {
				t.Errorf("Expected node information in output: %s", stdout)
			}

			// Check that we have a table structure
			if !strings.Contains(stdout, "+") && !strings.Contains(stdout, "|") {
				t.Errorf("Expected table format in node info output: %s", stdout)
			}

			t.Logf("Node info for %s: %s", serverURL, stdout)
		})
	}
}
