package client

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"
)

// newClusterCommand creates a new cluster command
func newClusterCommand(cfg *ClientConfig) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "cluster",
		Short: "Cluster management commands",
		Long:  "Commands for managing and inspecting the distributed key-value store cluster",
	}

	// Add subcommands
	cmd.AddCommand(newClusterStatusCommand(cfg))
	cmd.AddCommand(newClusterLeaderCommand(cfg))
	cmd.AddCommand(newClusterNodesCommand(cfg))
	cmd.AddCommand(newClusterHealthCommand(cfg))

	return cmd
}

// newClusterStatusCommand creates a new cluster status command
func newClusterStatusCommand(cfg *ClientConfig) *cobra.Command {
	var showDetails bool

	cmd := &cobra.Command{
		Use:   "status",
		Short: "Get cluster status",
		Long:  "Get detailed status information about the cluster including leader, nodes, and state",
		RunE: func(cmd *cobra.Command, args []string) error {
			client := createClient(cmd, cfg)
			status, err := client.GetClusterStatus()
			if err != nil {
				return handleError(err)
			}

			format := getOutputFormat(cmd)
			PrintClusterStatus(status, format)

			if showDetails {
				PrintInfo(fmt.Sprintf("Cluster has %d nodes", len(status.Nodes)))
				if status.IsLeader {
					PrintSuccess("This node is the cluster leader")
				} else {
					PrintInfo(fmt.Sprintf("This node follows leader: %s", status.Leader))
				}
			}

			return nil
		},
	}

	cmd.Flags().BoolVar(&showDetails, "details", false, "Show additional details")

	return cmd
}

// newClusterLeaderCommand creates a new cluster leader command
func newClusterLeaderCommand(cfg *ClientConfig) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "leader",
		Short: "Get current leader information",
		Long:  "Get information about the current cluster leader",
		RunE: func(cmd *cobra.Command, args []string) error {
			client := createClient(cmd, cfg)
			leader, err := client.GetLeader()
			if err != nil {
				return handleError(err)
			}

			format := getOutputFormat(cmd)
			PrintLeader(leader, format)

			if leader.Leader == "" {
				PrintWarning("No leader elected - cluster may be starting or unavailable")
			} else {
				PrintSuccess(fmt.Sprintf("Current leader: %s (ID: %s)", leader.Leader, leader.LeaderID))
			}

			return nil
		},
	}

	return cmd
}

// newClusterNodesCommand creates a new cluster nodes command
func newClusterNodesCommand(cfg *ClientConfig) *cobra.Command {
	var countOnly bool

	cmd := &cobra.Command{
		Use:   "nodes",
		Short: "List all nodes in the cluster",
		Long:  "Get a list of all nodes participating in the cluster",
		RunE: func(cmd *cobra.Command, args []string) error {
			client := createClient(cmd, cfg)
			nodes, err := client.GetNodes()
			if err != nil {
				return handleError(err)
			}

			if countOnly {
				fmt.Printf("%d\n", len(nodes))
				return nil
			}

			format := getOutputFormat(cmd)
			PrintNodes(nodes, format)

			PrintInfo(fmt.Sprintf("Total nodes: %d", len(nodes)))

			return nil
		},
	}

	cmd.Flags().BoolVar(&countOnly, "count", false, "Only show the count of nodes")

	return cmd
}

// newClusterHealthCommand creates a new cluster health command
func newClusterHealthCommand(cfg *ClientConfig) *cobra.Command {
	var timeout time.Duration

	cmd := &cobra.Command{
		Use:   "health",
		Short: "Check cluster health",
		Long:  "Check the health and connectivity of the cluster",
		RunE: func(cmd *cobra.Command, args []string) error {
			client := createClient(cmd, cfg)

			// Override timeout for health check if specified
			if cmd.Flags().Changed("timeout") {
				client.timeout = timeout
			}

			// Try to get cluster status
			status, err := client.GetClusterStatus()
			if err != nil {
				PrintError(fmt.Sprintf("Cluster health check failed: %v", err))
				return err
			}

			// Check if we have a leader
			leader, err := client.GetLeader()
			if err != nil {
				PrintError(fmt.Sprintf("Failed to get leader: %v", err))
				return err
			}

			// Print health status
			isHealthy := true
			reasons := []string{}

			if leader.Leader == "" {
				isHealthy = false
				reasons = append(reasons, "No leader elected")
			}

			if len(status.Nodes) < 2 {
				PrintWarning("Cluster has fewer than 2 nodes - may not be fault tolerant")
			}

			if isHealthy {
				PrintSuccess("Cluster is healthy")
				fmt.Printf("  - Leader: %s\n", leader.Leader)
				fmt.Printf("  - Nodes: %d\n", len(status.Nodes))
				fmt.Printf("  - State: %s\n", status.State)
			} else {
				PrintError("Cluster is unhealthy")
				for _, reason := range reasons {
					fmt.Printf("  - %s\n", reason)
				}
				return fmt.Errorf("cluster unhealthy")
			}

			return nil
		},
	}

	cmd.Flags().DurationVar(&timeout, "timeout", 10*time.Second, "Health check timeout")

	return cmd
}
