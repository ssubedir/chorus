package client

import (
	"os"
	"testing"
	"time"

	"github.com/spf13/cobra"
)

// TestNewRootCommand verifies root command is properly initialized with expected properties and subcommands
func TestNewRootCommand(t *testing.T) {
	rootCmd := NewRootCommand()
	if rootCmd == nil {
		t.Fatal("NewRootCommand returned nil")
	}

	// Test basic command properties
	if rootCmd.Command == nil {
		t.Error("Root command Command field is nil")
	}

	if rootCmd.Use != "chorus-cli" {
		t.Errorf("Expected command name 'chorus-cli', got '%s'", rootCmd.Use)
	}

	if rootCmd.Short != "Command line interface for distributed key-value store" {
		t.Errorf("Expected short description 'Command line interface for distributed key-value store', got '%s'", rootCmd.Short)
	}

	if rootCmd.Version != "1.0.0" {
		t.Errorf("Expected version '1.0.0', got '%s'", rootCmd.Version)
	}

	// Test that persistent flags are set
	flags := rootCmd.PersistentFlags()
	if flags == nil {
		t.Error("Persistent flags not set")
	}

	// Check for expected flags
	expectedFlags := []string{"server", "output", "timeout"}
	for _, flag := range expectedFlags {
		if f := flags.Lookup(flag); f == nil {
			t.Errorf("Expected flag '%s' not found", flag)
		}
	}

	// Test that subcommands are added
	expectedCommands := []string{"cluster", "kv", "node"}
	for _, cmdName := range expectedCommands {
		cmd, _, err := rootCmd.Command.Find([]string{cmdName})
		if err != nil {
			t.Errorf("Expected subcommand '%s' not found: %v", cmdName, err)
		}
		if cmd == nil {
			t.Errorf("Expected subcommand '%s' is nil", cmdName)
		}
	}
}

// TestGetEnvOrDefault verifies environment variable lookup with fallback to default values
func TestGetEnvOrDefault(t *testing.T) {
	// Save original environment
	orgEnv := os.Getenv("TEST_ENV_VAR")
	defer func() {
		if orgEnv != "" {
			os.Setenv("TEST_ENV_VAR", orgEnv)
		} else {
			os.Unsetenv("TEST_ENV_VAR")
		}
	}()

	tests := []struct {
		name          string
		envVar        string
		envValue      string
		defaultValue  string
		expectedValue string
	}{
		{
			name:          "Environment variable set",
			envVar:        "TEST_ENV_VAR",
			envValue:      "test-value",
			defaultValue:  "default-value",
			expectedValue: "test-value",
		},
		{
			name:          "Environment variable not set",
			envVar:        "NON_EXISTENT_VAR",
			defaultValue:  "default-value",
			expectedValue: "default-value",
		},
		{
			name:          "Environment variable empty",
			envVar:        "TEST_ENV_VAR",
			envValue:      "",
			defaultValue:  "default-value",
			expectedValue: "default-value",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set up environment
			if tt.envVar != "" {
				if tt.envValue != "" {
					os.Setenv(tt.envVar, tt.envValue)
				} else {
					os.Unsetenv(tt.envVar)
				}
			}

			// Test function
			result := getEnvOrDefault(tt.envVar, tt.defaultValue)
			if result != tt.expectedValue {
				t.Errorf("getEnvOrDefault(%s, %s) = %s, expected %s",
					tt.envVar, tt.defaultValue, result, tt.expectedValue)
			}
		})
	}
}

// TestGetDurationEnvOrDefault verifies duration parsing from environment variables with fallback handling
func TestGetDurationEnvOrDefault(t *testing.T) {
	// Save original environment
	orgEnv := os.Getenv("TEST_DURATION_VAR")
	defer func() {
		if orgEnv != "" {
			os.Setenv("TEST_DURATION_VAR", orgEnv)
		} else {
			os.Unsetenv("TEST_DURATION_VAR")
		}
	}()

	tests := []struct {
		name          string
		envVar        string
		envValue      string
		defaultValue  time.Duration
		expectedValue time.Duration
	}{
		{
			name:          "Valid duration in environment",
			envVar:        "TEST_DURATION_VAR",
			envValue:      "30s",
			defaultValue:  5 * time.Second,
			expectedValue: 30 * time.Second,
		},
		{
			name:          "Environment variable not set",
			envVar:        "NON_EXISTENT_VAR",
			defaultValue:  5 * time.Second,
			expectedValue: 5 * time.Second,
		},
		{
			name:          "Invalid duration in environment",
			envVar:        "TEST_DURATION_VAR",
			envValue:      "invalid-duration",
			defaultValue:  5 * time.Second,
			expectedValue: 5 * time.Second,
		},
		{
			name:          "Empty duration in environment",
			envVar:        "TEST_DURATION_VAR",
			envValue:      "",
			defaultValue:  5 * time.Second,
			expectedValue: 5 * time.Second,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set up environment
			if tt.envVar != "" {
				if tt.envValue != "" {
					os.Setenv(tt.envVar, tt.envValue)
				} else {
					os.Unsetenv(tt.envVar)
				}
			}

			// Test function
			result := getDurationEnvOrDefault(tt.envVar, tt.defaultValue)
			if result != tt.expectedValue {
				t.Errorf("getDurationEnvOrDefault(%s, %v) = %v, expected %v",
					tt.envVar, tt.defaultValue, result, tt.expectedValue)
			}
		})
	}
}

// TestValidateOutputFormat verifies output format validation accepts valid formats and rejects invalid ones
func TestValidateOutputFormat(t *testing.T) {
	tests := []struct {
		name    string
		format  string
		wantErr bool
	}{
		{
			name:    "Valid format: json",
			format:  "json",
			wantErr: false,
		},
		{
			name:    "Valid format: table",
			format:  "table",
			wantErr: false,
		},
		{
			name:    "Valid format: raw",
			format:  "raw",
			wantErr: false,
		},
		{
			name:    "Valid format: JSON",
			format:  "JSON",
			wantErr: false,
		},
		{
			name:    "Valid format: RAW",
			format:  "RAW",
			wantErr: false,
		},
		{
			name:    "Invalid format: xml",
			format:  "xml",
			wantErr: true,
		},
		{
			name:    "Invalid format: yaml",
			format:  "yaml",
			wantErr: true,
		},
		{
			name:    "Empty format",
			format:  "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateOutputFormat(tt.format)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateOutputFormat(%s) error = %v, wantErr %v", tt.format, err, tt.wantErr)
			}
		})
	}
}

// TestGetOutputFormat verifies output format is correctly parsed from command flags
func TestGetOutputFormat(t *testing.T) {
	tests := []struct {
		name        string
		flagValue   string
		expected    OutputFormat
		expectError bool
	}{
		{
			name:      "JSON format",
			flagValue: "json",
			expected:  JSON,
		},
		{
			name:      "Table format",
			flagValue: "table",
			expected:  Table,
		},
		{
			name:      "Raw format",
			flagValue: "raw",
			expected:  Raw,
		},
		{
			name:      "Invalid format defaults to table",
			flagValue: "invalid",
			expected:  Table,
		},
		{
			name:      "Empty format defaults to table",
			flagValue: "",
			expected:  Table,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a minimal command with the output flag
			cmd := &cobra.Command{}
			cmd.Flags().StringP("output", "o", "table", "Output format [json|table|raw]")

			// Set the flag value
			cmd.Flags().Set("output", tt.flagValue)

			// Test the function
			result := getOutputFormat(cmd)

			if result != tt.expected {
				t.Errorf("getOutputFormat() with flag value '%s' = %v, expected %v",
					tt.flagValue, result, tt.expected)
			}
		})
	}
}

// TestHandleError verifies error handling function propagates errors correctly
func TestHandleError(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		expectError bool
	}{
		{
			name:        "Nil error",
			err:         nil,
			expectError: false,
		},
		{
			name:        "Non-nil error",
			err:         &testError{"test error"},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := handleError(tt.err)

			if tt.expectError {
				if result == nil {
					t.Error("Expected error to be returned, got nil")
				}
				if result != tt.err {
					t.Errorf("Expected returned error to be the same as input error")
				}
			} else {
				if result != nil {
					t.Errorf("Expected nil error, got %v", result)
				}
			}
		})
	}
}

// TestRootCommandConfiguration verifies command configuration respects environment variables and flag overrides
func TestRootCommandConfiguration(t *testing.T) {
	// Save original environment variables
	origServer := os.Getenv("CHORUS_SERVER")
	origTimeout := os.Getenv("CHORUS_TIMEOUT")
	origOutput := os.Getenv("CHORUS_OUTPUT")

	defer func() {
		if origServer != "" {
			os.Setenv("CHORUS_SERVER", origServer)
		} else {
			os.Unsetenv("CHORUS_SERVER")
		}
		if origTimeout != "" {
			os.Setenv("CHORUS_TIMEOUT", origTimeout)
		} else {
			os.Unsetenv("CHORUS_TIMEOUT")
		}
		if origOutput != "" {
			os.Setenv("CHORUS_OUTPUT", origOutput)
		} else {
			os.Unsetenv("CHORUS_OUTPUT")
		}
	}()

	// Test with environment variables set
	os.Setenv("CHORUS_SERVER", "http://test-server:9090")
	os.Setenv("CHORUS_TIMEOUT", "10s")
	os.Setenv("CHORUS_OUTPUT", "json")

	rootCmd := NewRootCommand()

	// Check that environment variables are used for defaults
	if rootCmd.cfg.ServerURL != "http://test-server:9090" {
		t.Errorf("Expected ServerURL from env 'http://test-server:9090', got '%s'", rootCmd.cfg.ServerURL)
	}

	if rootCmd.cfg.Timeout != 10*time.Second {
		t.Errorf("Expected Timeout from env '10s', got '%v'", rootCmd.cfg.Timeout)
	}

	// Test flag parsing
	args := []string{"--server", "http://override:8080", "--output", "raw", "--timeout", "15s"}
	rootCmd.Command.SetArgs(args)

	err := rootCmd.Command.ParseFlags(args)
	if err != nil {
		t.Fatalf("Failed to parse flags: %v", err)
	}

	// Check that flags were parsed correctly
	server, _ := rootCmd.Command.Flags().GetString("server")
	if server != "http://override:8080" {
		t.Errorf("Expected server flag 'http://override:8080', got '%s'", server)
	}

	output, _ := rootCmd.Command.Flags().GetString("output")
	if output != "raw" {
		t.Errorf("Expected output flag 'raw', got '%s'", output)
	}

	timeout, _ := rootCmd.Command.Flags().GetDuration("timeout")
	if timeout != 15*time.Second {
		t.Errorf("Expected timeout flag '15s', got '%v'", timeout)
	}
}

// testError is a simple error implementation for testing
type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}
