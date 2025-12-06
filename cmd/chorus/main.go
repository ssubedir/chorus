package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"chorus/internal/config"
	"chorus/internal/consensus"
	"chorus/internal/server"
)

func main() {
	// Parse command line flags
	var (
		configPath = flag.String("config", "", "Path to configuration file")
		nodeID     = flag.String("node-id", "", "Node ID (overrides config)")
		httpAddr   = flag.String("http-addr", "", "HTTP address (overrides config)")
		raftAddr   = flag.String("raft-addr", "", "Raft address (overrides config)")
		joinAddr   = flag.String("join", "", "Address of existing node to join")
	)
	flag.Parse()

	// Load configuration
	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Override config with CLI flags
	if *nodeID != "" {
		cfg.NodeID = *nodeID
	}
	if *httpAddr != "" {
		cfg.HTTPAddr = *httpAddr
	}
	if *raftAddr != "" {
		cfg.RaftAddr = *raftAddr
	}
	if *joinAddr != "" {
		cfg.JoinAddr = *joinAddr
	}

	// Validate configuration
	if err := config.ValidateConfig(cfg); err != nil {
		log.Fatalf("Invalid configuration: %v", err)
	}

	// Create and initialize Raft node
	raftNode, err := consensus.NewRaftNode(cfg.NodeID, cfg.RaftAddr, cfg)
	if err != nil {
		log.Fatalf("Failed to create Raft node: %v", err)
	}

	// Create server
	srv := server.NewServer(cfg.NodeID, cfg.HTTPAddr, cfg.RaftAddr)
	srv.SetupRaft(raftNode.GetRaft(), raftNode, cfg)

	// Join cluster or bootstrap
	if err := raftNode.JoinCluster(cfg.Peers); err != nil {
		log.Fatalf("Failed to join cluster: %v", err)
	}

	// Start server
	go func() {
		log.Printf("Starting HTTP server on %s", cfg.HTTPAddr)
		if err := srv.Start(cfg.HTTPAddr); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server failed: %v", err)
		}
	}()

	// Wait for interrupt signal
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	log.Println("Shutting down...")

	// Shutdown Raft and server
	srv.Stop()
	if err := raftNode.Shutdown(); err != nil {
		log.Printf("Error shutting down Raft: %v", err)
	}

	log.Println("Shutdown complete")
}
