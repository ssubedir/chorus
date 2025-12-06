package client

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/olekukonko/tablewriter"
)

// PrintClusterStatus prints cluster status in the specified format
func PrintClusterStatus(status *ClusterStatus, format OutputFormat) {
	switch format {
	case JSON:
		PrintJSON(status)
	case Raw:
		fmt.Printf("NodeID: %s\n", status.NodeID)
		fmt.Printf("State: %s\n", status.State)
		fmt.Printf("Leader: %s\n", status.Leader)
		fmt.Printf("LeaderID: %s\n", status.LeaderID)
		fmt.Printf("HTTPAddr: %s\n", status.HTTPAddr)
		fmt.Printf("GRPCAddr: %s\n", status.GRPCAddr)
		fmt.Printf("Nodes: %s\n", strings.Join(status.Nodes, ", "))
		fmt.Printf("IsLeader: %t\n", status.IsLeader)
	default: // Table
		table := tablewriter.NewWriter(os.Stdout)
		table.SetHeader([]string{"NodeID", "State", "Leader", "LeaderID", "HTTPAddr", "GRPCAddr", "IsLeader"})
		table.Append([]string{
			status.NodeID,
			status.State,
			status.Leader,
			status.LeaderID,
			status.HTTPAddr,
			status.GRPCAddr,
			fmt.Sprintf("%t", status.IsLeader),
		})
		table.Render()
	}
}

// PrintLeader prints leader information in the specified format
func PrintLeader(leader *LeaderInfo, format OutputFormat) {
	switch format {
	case JSON:
		PrintJSON(leader)
	case Raw:
		fmt.Printf("Leader: %s\n", leader.Leader)
		fmt.Printf("LeaderID: %s\n", leader.LeaderID)
	default: // Table
		table := tablewriter.NewWriter(os.Stdout)
		table.SetHeader([]string{"Leader", "LeaderID"})
		table.Append([]string{leader.Leader, leader.LeaderID})
		table.Render()
	}
}

// PrintNodes prints the list of nodes in the specified format
func PrintNodes(nodes []string, format OutputFormat) {
	switch format {
	case JSON:
		PrintJSON(nodes)
	case Raw:
		for _, node := range nodes {
			fmt.Println(node)
		}
	default: // Table
		table := tablewriter.NewWriter(os.Stdout)
		table.SetHeader([]string{"Nodes"})
		for _, node := range nodes {
			table.Append([]string{node})
		}
		table.Render()
	}
}

// PrintKVList prints key-value pairs in the specified format
func PrintKVList(kvs []KVPair, format OutputFormat) {
	switch format {
	case JSON:
		PrintJSON(kvs)
	case Raw:
		for _, kv := range kvs {
			fmt.Printf("%s=%v\n", kv.Key, kv.Value)
		}
	default: // Table
		table := tablewriter.NewWriter(os.Stdout)
		table.SetHeader([]string{"Key", "Value"})
		for _, kv := range kvs {
			valueStr := fmt.Sprintf("%v", kv.Value)
			// Truncate long values for table display
			if len(valueStr) > 50 {
				valueStr = valueStr[:47] + "..."
			}
			table.Append([]string{kv.Key, valueStr})
		}
		table.Render()
	}
}

// PrintKVValue prints a single key-value pair in the specified format
func PrintKVValue(key string, value interface{}, format OutputFormat) {
	switch format {
	case JSON:
		PrintJSON(map[string]interface{}{key: value})
	case Raw:
		fmt.Printf("%v\n", value)
	default: // Table
		table := tablewriter.NewWriter(os.Stdout)
		table.SetHeader([]string{"Key", "Value"})
		valueStr := fmt.Sprintf("%v", value)
		// Truncate long values for table display
		if len(valueStr) > 50 {
			valueStr = valueStr[:47] + "..."
		}
		table.Append([]string{key, valueStr})
		table.Render()
	}
}

// PrintNodeInfo prints node information in the specified format
func PrintNodeInfo(info *NodeInfo, format OutputFormat) {
	switch format {
	case JSON:
		PrintJSON(info)
	case Raw:
		fmt.Printf("NodeID: %s\n", info.NodeID)
		fmt.Printf("State: %s\n", info.State)
		fmt.Printf("HTTPAddr: %s\n", info.HTTPAddr)
		fmt.Printf("GRPCAddr: %s\n", info.GRPCAddr)
		fmt.Printf("IsLeader: %t\n", info.IsLeader)
	default: // Table
		table := tablewriter.NewWriter(os.Stdout)
		table.SetHeader([]string{"NodeID", "State", "HTTPAddr", "GRPCAddr", "IsLeader"})
		table.Append([]string{
			info.NodeID,
			info.State,
			info.HTTPAddr,
			info.GRPCAddr,
			fmt.Sprintf("%t", info.IsLeader),
		})
		table.Render()
	}
}

// PrintJSON prints data as JSON
func PrintJSON(data interface{}) {
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		fmt.Printf("Error: failed to marshal JSON: %v\n", err)
		return
	}
	fmt.Println(string(jsonData))
}

// PrintSuccess prints a success message
func PrintSuccess(message string) {
	fmt.Printf("✓ %s\n", message)
}

// PrintError prints an error message
func PrintError(message string) {
	fmt.Printf("✗ Error: %s\n", message)
}

// PrintWarning prints a warning message
func PrintWarning(message string) {
	fmt.Printf("⚠ Warning: %s\n", message)
}

// PrintInfo prints an info message
func PrintInfo(message string) {
	fmt.Printf("ℹ %s\n", message)
}
