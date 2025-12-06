# Chorus Documentation

Welcome to the documentation for Chorus, a distributed key-value store built with Go and Raft consensus.

## Table of Contents

### Getting Started
- [Project Overview](../README.md) - Introduction and quick start guide
- [Architecture](architecture.md) - System architecture and components
- [Diagrams](diagrams.md) - Visual architecture representations

### Core Concepts
- [Raft Consensus](raft.md) - Detailed explanation of Raft implementation
- [Storage Layer](architecture.md#storage-layer) - How the distributed database works

## System Overview

Chorus is a distributed key-value store that provides:

- **Strong Consistency**: All operations are coordinated through Raft consensus
- **High Availability**: Cluster can tolerate node failures while maintaining service
- **Simple API**: RESTful HTTP interface for easy integration
- **Horizontal Scaling**: Add nodes to increase throughput and availability
- **Fault Tolerance**: Automatic leader election and failover

## Quick Reference

```mermaid
graph LR
    A[Chorus] --> B[Raft Consensus]
    A --> C[HTTP API]
    A --> D[Distributed KV Store]
    
    B --> E[Leader Election]
    B --> F[Log Replication]
    B --> G[Safety Guarantees]
    
    C --> H[Key-Value Operations]
    C --> I[Cluster Management]
    
    D --> J[Strong Consistency]
    D --> K[High Availability]
    D --> L[Fault Tolerance]