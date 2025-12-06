package main

import (
	"chorus/internal/client"
	"os"
)

func main() {
	rootCmd := client.NewRootCommand()
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
