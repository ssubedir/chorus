package client

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"
)

// newNodeCommand creates a new node command
func newNodeCommand(cfg *ClientConfig) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "node",
		Short: "Node management commands",
		Long:  "Commands for managing and inspecting individual nodes in the cluster",
	}

	// Add subcommands
	cmd.AddCommand(newNodeInfoCommand(cfg))
	cmd.AddCommand(newNodeMetricsCommand(cfg))

	return cmd
}

// newNodeInfoCommand creates a new node info command
func newNodeInfoCommand(cfg *ClientConfig) *cobra.Command {
	var verbose bool

	cmd := &cobra.Command{
		Use:   "info",
		Short: "Get information about a node",
		Long:  "Get detailed information about the specified node, including its role in the cluster",
		RunE: func(cmd *cobra.Command, args []string) error {
			client := createClient(cmd, cfg)

			info, err := client.GetNodeInfo()
			if err != nil {
				return handleError(err)
			}

			format := getOutputFormat(cmd)
			PrintNodeInfo(info, format)

			if verbose {
				// Get additional cluster information
				status, err := client.GetClusterStatus()
				if err == nil {
					fmt.Println("\nCluster Context:")
					fmt.Printf("  - Total Nodes: %d\n", len(status.Nodes))
					fmt.Printf("  - Cluster Leader: %s\n", status.Leader)

					if info.IsLeader {
						PrintSuccess("This node is serving as cluster leader")
					} else {
						PrintInfo(fmt.Sprintf("This node is following %s", status.Leader))
					}
				}
			}

			return nil
		},
	}

	cmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Show additional cluster context")

	return cmd
}

// newNodeMetricsCommand creates a new node metrics command
func newNodeMetricsCommand(cfg *ClientConfig) *cobra.Command {
	var (
		watch      bool
		interval   time.Duration
		rawMetrics bool
	)

	cmd := &cobra.Command{
		Use:   "metrics",
		Short: "Get node metrics",
		Long:  "Get performance and operational metrics for the node (placeholder for future implementation)",
		RunE: func(cmd *cobra.Command, args []string) error {
			client := createClient(cmd, cfg)

			if watch {
				return watchNodeMetrics(client, cmd, interval)
			}

			// Get basic node information as metrics proxy
			info, err := client.GetNodeInfo()
			if err != nil {
				return handleError(err)
			}

			if rawMetrics {
				fmt.Printf("node_state=%s\n", info.State)
				fmt.Printf("is_leader=%t\n", info.IsLeader)
				fmt.Printf("grpc_addr=%s\n", info.GRPCAddr)
				fmt.Printf("http_addr=%s\n", info.HTTPAddr)
			} else {
				fmt.Println("Node Metrics:")
				fmt.Printf("  State: %s\n", info.State)
				fmt.Printf("  Is Leader: %t\n", info.IsLeader)
				fmt.Printf("  HTTP Address: %s\n", info.HTTPAddr)
				fmt.Printf("  gRPC Address: %s\n", info.GRPCAddr)
				fmt.Printf("  Node ID: %s\n", info.NodeID)

				PrintInfo("Detailed metrics not yet implemented")
			}

			return nil
		},
	}

	cmd.Flags().BoolVarP(&watch, "watch", "w", false, "Watch metrics continuously")
	cmd.Flags().DurationVarP(&interval, "interval", "i", 2*time.Second, "Watch interval")
	cmd.Flags().BoolVar(&rawMetrics, "raw", false, "Output metrics in raw key=value format")

	return cmd
}

// watchNodeMetrics continuously monitors node metrics
func watchNodeMetrics(client *Client, cmd *cobra.Command, interval time.Duration) error {
	PrintInfo(fmt.Sprintf("Monitoring node metrics (interval: %v). Press Ctrl+C to stop.", interval))

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			// Clear screen
			fmt.Print("\033[H\033[2J")

			fmt.Printf("Node Metrics - %s\n", time.Now().Format("2006-01-02 15:04:05"))
			fmt.Println("==================================")

			// Get node info
			info, err := client.GetNodeInfo()
			if err != nil {
				PrintError(fmt.Sprintf("Failed to get node info: %v", err))
				continue
			}

			fmt.Printf("Node ID: %s\n", info.NodeID)
			fmt.Printf("State: %s\n", info.State)
			fmt.Printf("Is Leader: %t\n", info.IsLeader)
			fmt.Printf("HTTP Address: %s\n", info.HTTPAddr)
			fmt.Printf("gRPC Address: %s\n", info.GRPCAddr)

			// Try to get cluster status
			if status, err := client.GetClusterStatus(); err == nil {
				fmt.Printf("\nCluster Context:\n")
				fmt.Printf("  Leader: %s\n", status.Leader)
				fmt.Printf("  Total Nodes: %d\n", len(status.Nodes))
			}
		}
	}
}
