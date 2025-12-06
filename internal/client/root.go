package client

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

const (
	defaultServer  = "http://localhost:8080"
	defaultTimeout = 5 * time.Second
	defaultOutput  = "table"
	cliName        = "chorus-cli"
	cliDescription = "Command line interface for distributed key-value store"
	cliVersion     = "1.0.0"
)

// RootCommand represents the base command when called without any subcommands
type RootCommand struct {
	*cobra.Command
	cfg ClientConfig
}

// NewRootCommand creates a new root command
func NewRootCommand() *RootCommand {
	root := &RootCommand{
		Command: &cobra.Command{
			Use:     cliName,
			Short:   cliDescription,
			Long:    cliDescription + "\n\nA command-line tool for interacting with the distributed key-value store cluster.",
			Version: cliVersion,
		},
		cfg: ClientConfig{
			ServerURL: getEnvOrDefault("CHORUS_SERVER", defaultServer),
			Timeout:   getDurationEnvOrDefault("CHORUS_TIMEOUT", defaultTimeout),
		},
	}

	root.Command.PersistentFlags().StringVarP(&root.cfg.ServerURL, "server", "s", root.cfg.ServerURL, "Server address")
	root.Command.PersistentFlags().StringP("output", "o", getEnvOrDefault("CHORUS_OUTPUT", defaultOutput), "Output format [json|table|raw]")
	root.Command.PersistentFlags().DurationVar(&root.cfg.Timeout, "timeout", root.cfg.Timeout, "Request timeout")

	// Add subcommands
	root.Command.AddCommand(newClusterCommand(&root.cfg))
	root.Command.AddCommand(newKVCommand(&root.cfg))
	root.Command.AddCommand(newNodeCommand(&root.cfg))

	// Add version flag
	root.Command.Flags().BoolP("version", "v", false, "Show version information")

	return root
}

// Execute adds all child commands to the root command and sets flags appropriately
func (r *RootCommand) Execute() error {
	return r.Command.Execute()
}

// getEnvOrDefault returns the value of an environment variable or a default value
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getDurationEnvOrDefault returns the duration value of an environment variable or a default value
func getDurationEnvOrDefault(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}

// validateOutputFormat validates the output format
func validateOutputFormat(format string) error {
	switch strings.ToLower(format) {
	case "json", "table", "raw":
		return nil
	default:
		return fmt.Errorf("invalid output format: %s (must be json, table, or raw)", format)
	}
}

// getOutputFormat returns the output format from the command
func getOutputFormat(cmd *cobra.Command) OutputFormat {
	format, _ := cmd.Flags().GetString("output")
	return ParseOutputFormat(strings.ToLower(format))
}

// createClient creates a new HTTP client with the configuration from the command
func createClient(cmd *cobra.Command, cfg *ClientConfig) *Client {
	serverURL, _ := cmd.Flags().GetString("server")
	timeout, _ := cmd.Flags().GetDuration("timeout")

	if serverURL != "" {
		cfg.ServerURL = serverURL
	}

	return NewClient(cfg.ServerURL, timeout)
}

// handleError handles command errors
func handleError(err error) error {
	if err != nil {
		PrintError(err.Error())
	}
	return err
}
