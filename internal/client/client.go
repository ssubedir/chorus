package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// Client represents an HTTP client for the distributed KV store API
type Client struct {
	serverURL string
	timeout   time.Duration
	client    *http.Client
}

// NewClient creates a new HTTP client
func NewClient(serverURL string, timeout time.Duration) *Client {
	return &Client{
		serverURL: serverURL,
		timeout:   timeout,
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

// GetClusterStatus retrieves the cluster status from the API
func (c *Client) GetClusterStatus() (*ClusterStatus, error) {
	url := fmt.Sprintf("%s/cluster/status", c.serverURL)
	resp, err := c.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get cluster status: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error: %d", resp.StatusCode)
	}

	var status ClusterStatus
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &status, nil
}

// GetLeader retrieves the current leader information
func (c *Client) GetLeader() (*LeaderInfo, error) {
	url := fmt.Sprintf("%s/cluster/leader", c.serverURL)
	resp, err := c.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get leader info: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error: %d", resp.StatusCode)
	}

	var leader LeaderInfo
	if err := json.NewDecoder(resp.Body).Decode(&leader); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &leader, nil
}

// GetNodes retrieves the list of nodes in the cluster
func (c *Client) GetNodes() ([]string, error) {
	url := fmt.Sprintf("%s/cluster/nodes", c.serverURL)
	resp, err := c.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get nodes: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error: %d", resp.StatusCode)
	}

	var nodes []string
	if err := json.NewDecoder(resp.Body).Decode(&nodes); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return nodes, nil
}

// Get retrieves a value by key from the KV store
func (c *Client) Get(key string) (interface{}, error) {
	url := fmt.Sprintf("%s/kv/%s", c.serverURL, key)
	resp, err := c.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get key %s: %w", key, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("key not found: %s", key)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error: %d", resp.StatusCode)
	}

	var value interface{}
	if err := json.NewDecoder(resp.Body).Decode(&value); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return value, nil
}

// Set sets a key-value pair in the KV store
func (c *Client) Set(key string, value interface{}) error {
	url := fmt.Sprintf("%s/kv", c.serverURL)

	payload := map[string]interface{}{
		"key":   key,
		"value": value,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := c.client.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to set key %s: %w", key, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusServiceUnavailable {
		// Check if this is a follower redirecting to leader
		body, _ := io.ReadAll(resp.Body)
		var errorResp map[string]interface{}
		if err := json.Unmarshal(body, &errorResp); err == nil {
			if leader, ok := errorResp["leader"].(string); ok && leader != "" {
				// Inform user that we're redirecting to leader
				fmt.Fprintf(os.Stderr, "⚠ Warning: Connected to follower node. Write operations must go to leader.\n")
				fmt.Fprintf(os.Stderr, "ℹ Redirecting to leader at %s...\n", leader)
				// Try to redirect to leader
				if err := c.SetOnLeader(key, value, leader); err == nil {
					fmt.Fprintf(os.Stderr, "✓ Successfully completed write operation through leader.\n")
					return nil
				}
			}
		}
		return fmt.Errorf("API error: %d, response: %s", resp.StatusCode, string(body))
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error: %d, response: %s", resp.StatusCode, string(body))
	}

	return nil
}

// SetOnLeader sets a key-value pair directly on the leader
func (c *Client) SetOnLeader(key string, value interface{}, leaderAddr string) error {
	// RECOMMENDED: Implement service discovery or configure HTTP endpoints in node metadata
	leaderHTTPAddr := leaderAddr
	if len(leaderAddr) > 0 && leaderAddr[len(leaderAddr)-4:] == "8081" {
		leaderHTTPAddr = leaderAddr[:len(leaderAddr)-4] + "8080"
	} else if len(leaderAddr) > 0 && leaderAddr[len(leaderAddr)-4:] == "8083" {
		leaderHTTPAddr = leaderAddr[:len(leaderAddr)-4] + "8082"
	} else if len(leaderAddr) > 0 && leaderAddr[len(leaderAddr)-4:] == "8085" {
		leaderHTTPAddr = leaderAddr[:len(leaderAddr)-4] + "8084"
	}

	leaderURL := fmt.Sprintf("http://%s", leaderHTTPAddr)

	payload := map[string]interface{}{
		"key":   key,
		"value": value,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := c.client.Post(leaderURL+"/kv", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to set key %s on leader: %w", key, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error on leader: %d, response: %s", resp.StatusCode, string(body))
	}
	return nil
}

// Delete deletes a key from the KV store
func (c *Client) Delete(key string) error {
	url := fmt.Sprintf("%s/kv/%s", c.serverURL, key)

	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to delete key %s: %w", key, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusServiceUnavailable {
		// Check if this is a follower redirecting to leader
		body, _ := io.ReadAll(resp.Body)
		var errorResp map[string]interface{}
		if err := json.Unmarshal(body, &errorResp); err == nil {
			if leader, ok := errorResp["leader"].(string); ok && leader != "" {
				// Inform user that we're redirecting to leader
				fmt.Fprintf(os.Stderr, "⚠ Warning: Connected to follower node. Delete operations must go to leader.\n")
				fmt.Fprintf(os.Stderr, "ℹ Redirecting to leader at %s...\n", leader)
				// Try to redirect to leader
				if err := c.DeleteOnLeader(key, leader); err == nil {
					fmt.Fprintf(os.Stderr, "✓ Successfully completed delete operation through leader.\n")
					return nil
				}
			}
		}
		return fmt.Errorf("API error: %d, response: %s", resp.StatusCode, string(body))
	}

	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("key not found: %s", key)
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error: %d, response: %s", resp.StatusCode, string(body))
	}

	return nil
}

// DeleteOnLeader deletes a key directly on the leader
func (c *Client) DeleteOnLeader(key string, leaderAddr string) error {
	// RECOMMENDED: Implement service discovery or configure HTTP endpoints in node metadata
	leaderHTTPAddr := leaderAddr
	if len(leaderAddr) > 0 && leaderAddr[len(leaderAddr)-4:] == "8081" {
		leaderHTTPAddr = leaderAddr[:len(leaderAddr)-4] + "8080"
	} else if len(leaderAddr) > 0 && leaderAddr[len(leaderAddr)-4:] == "8083" {
		leaderHTTPAddr = leaderAddr[:len(leaderAddr)-4] + "8082"
	} else if len(leaderAddr) > 0 && leaderAddr[len(leaderAddr)-4:] == "8085" {
		leaderHTTPAddr = leaderAddr[:len(leaderAddr)-4] + "8084"
	}

	leaderURL := fmt.Sprintf("http://%s", leaderHTTPAddr)

	req, err := http.NewRequest("DELETE", leaderURL+"/kv/"+key, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to delete key %s on leader: %w", key, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("key not found: %s", key)
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error on leader: %d, response: %s", resp.StatusCode, string(body))
	}

	return nil
}

// ListAll retrieves all key-value pairs from the KV store
func (c *Client) ListAll() ([]KVPair, error) {
	url := fmt.Sprintf("%s/kv/", c.serverURL)
	resp, err := c.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to list keys: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error: %d", resp.StatusCode)
	}

	var pairs []KVPair
	if err := json.NewDecoder(resp.Body).Decode(&pairs); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return pairs, nil
}

// GetNodeInfo retrieves information about a specific node
func (c *Client) GetNodeInfo() (*NodeInfo, error) {
	status, err := c.GetClusterStatus()
	if err != nil {
		return nil, err
	}

	return &NodeInfo{
		NodeID:   status.NodeID,
		State:    status.State,
		HTTPAddr: status.HTTPAddr,
		GRPCAddr: status.GRPCAddr,
		IsLeader: status.IsLeader,
	}, nil
}
