package client

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

// newKVCommand creates a new key-value command
func newKVCommand(cfg *ClientConfig) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "kv",
		Short: "Key-value operations",
		Long:  "Commands for managing key-value pairs in the distributed store",
	}

	// Add subcommands
	cmd.AddCommand(newKVGetCommand(cfg))
	cmd.AddCommand(newKVSetCommand(cfg))
	cmd.AddCommand(newKVDeleteCommand(cfg))
	cmd.AddCommand(newKVListCommand(cfg))

	return cmd
}

// newKVGetCommand creates a new get command
func newKVGetCommand(cfg *ClientConfig) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <key>",
		Short: "Get a value by key",
		Long:  "Retrieve the value associated with the specified key from the distributed store",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := args[0]
			client := createClient(cmd, cfg)

			value, err := client.Get(key)
			if err != nil {
				return handleError(err)
			}

			format := getOutputFormat(cmd)
			PrintKVValue(key, value, format)

			return nil
		},
	}

	return cmd
}

// newKVSetCommand creates a new set command
func newKVSetCommand(cfg *ClientConfig) *cobra.Command {
	var (
		parseJSON bool
		quiet     bool
	)

	cmd := &cobra.Command{
		Use:   "set <key> <value>",
		Short: "Set a key-value pair",
		Long:  "Store a key-value pair in the distributed store. The operation will be replicated across the cluster via Raft consensus",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := args[0]
			valueStr := args[1]

			var value interface{} = valueStr

			// Parse JSON if requested
			if parseJSON {
				// Try to parse as number first
				if intVal, err := strconv.Atoi(valueStr); err == nil {
					value = intVal
				} else if floatVal, err := strconv.ParseFloat(valueStr, 64); err == nil {
					value = floatVal
				} else if boolVal, err := strconv.ParseBool(valueStr); err == nil {
					value = boolVal
				} else if valueStr == "null" {
					value = nil
				} else {
					value = valueStr
				}
			}

			client := createClient(cmd, cfg)
			err := client.Set(key, value)
			if err != nil {
				return handleError(err)
			}

			if !quiet {
				PrintSuccess(fmt.Sprintf("Key '%s' set successfully", key))
			}

			return nil
		},
	}

	cmd.Flags().BoolVar(&parseJSON, "parse", false, "Parse value as JSON (number, boolean, null)")
	cmd.Flags().BoolVarP(&quiet, "quiet", "q", false, "Suppress success message")

	return cmd
}

// newKVDeleteCommand creates a new delete command
func newKVDeleteCommand(cfg *ClientConfig) *cobra.Command {
	var (
		force bool
		quiet bool
	)

	cmd := &cobra.Command{
		Use:   "delete <key>",
		Short: "Delete a key",
		Long:  "Remove a key-value pair from the distributed store. The operation will be replicated across the cluster via Raft consensus",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := args[0]

			// Check if key exists (unless force is set)
			if !force {
				client := createClient(cmd, cfg)
				_, err := client.Get(key)
				if err != nil {
					return handleError(err)
				}
			}

			client := createClient(cmd, cfg)
			err := client.Delete(key)
			if err != nil {
				return handleError(err)
			}

			if !quiet {
				PrintSuccess(fmt.Sprintf("Key '%s' deleted successfully", key))
			}

			return nil
		},
	}

	cmd.Flags().BoolVarP(&force, "force", "f", false, "Force deletion without checking if key exists")
	cmd.Flags().BoolVarP(&quiet, "quiet", "q", false, "Suppress success message")

	return cmd
}

// newKVListCommand creates a new list command
func newKVListCommand(cfg *ClientConfig) *cobra.Command {
	var (
		countOnly bool
		prefix    string
	)

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all key-value pairs",
		Long:  "Retrieve and display all key-value pairs stored in the distributed store",
		RunE: func(cmd *cobra.Command, args []string) error {
			client := createClient(cmd, cfg)

			kvs, err := client.ListAll()
			if err != nil {
				return handleError(err)
			}

			// Filter by prefix if specified
			if prefix != "" {
				filtered := []KVPair{}
				for _, kv := range kvs {
					if len(kv.Key) >= len(prefix) && kv.Key[:len(prefix)] == prefix {
						filtered = append(filtered, kv)
					}
				}
				kvs = filtered
			}

			if countOnly {
				fmt.Printf("%d\n", len(kvs))
				return nil
			}

			if len(kvs) == 0 {
				if prefix != "" {
					PrintInfo(fmt.Sprintf("No keys found with prefix '%s'", prefix))
				} else {
					PrintInfo("No keys found in store")
				}
				return nil
			}

			format := getOutputFormat(cmd)
			PrintKVList(kvs, format)

			PrintInfo(fmt.Sprintf("Total keys: %d", len(kvs)))

			return nil
		},
	}

	cmd.Flags().BoolVar(&countOnly, "count", false, "Only show the count of keys")
	cmd.Flags().StringVarP(&prefix, "prefix", "p", "", "Filter keys by prefix")

	return cmd
}
