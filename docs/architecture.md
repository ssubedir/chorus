# Chorus Architecture

## System Overview

Chorus is a distributed key-value store that implements the Raft consensus algorithm to provide strong consistency and high availability. The system is designed to tolerate node failures while maintaining data integrity across the cluster.

## Core Components

### 1. Raft Consensus Layer

The Raft consensus layer is the foundation of Chorus, responsible for:

- **Leader Election**: Automatically elects a leader from among the cluster nodes
- **Log Replication**: Ensures all committed entries are replicated to follower nodes
- **Safety Guarantees**: Maintains consistency guarantees across the cluster

### 2. HTTP API Server

The HTTP API server provides a RESTful interface for client interactions:

- **Key-Value Operations**: GET, POST, DELETE operations for key-value pairs
- **Cluster Management**: Endpoints for cluster status, leader information, and node lists
- **Request Routing**: Directs write operations to the leader, allows reads from followers

### 3. Finite State Machine (FSM)

The FSM is responsible for applying committed log entries to the local state:

- **Command Application**: Applies SET and DELETE operations to the local store
- **Snapshot Creation**: Periodically creates snapshots of the current state
- **State Restoration**: Restores state from snapshots during recovery

### 4. Storage Layer

The storage layer consists of two main components:

#### In-Memory KV Store
- Thread-safe key-value storage using Go's sync.Map
- Provides fast read and write operations
- Automatically replicated through Raft consensus

#### Distributed Store Wrapper
- Extends the local KV store with Raft consensus support
- Handles write operations through Raft for consistency
- Provides read operations with configurable consistency levels

### 5. Transport Layer

The transport layer handles inter-node communication:

- **TCP Transport**: Uses TCP for reliable message delivery between nodes
- **Connection Pooling**: Maintains connection pools for efficient communication
- **Message Serialization**: Handles serialization of Raft messages

## Data Flow

### Write Operations

```mermaid
sequenceDiagram
    participant Client
    participant Leader
    participant Followers
    
    Client->>Leader: HTTP POST/DELETE request
    Leader->>Leader: Validate operation
    Leader->>Leader: Append to log
    Leader->>Followers: Replicate entry
    Followers->>Leader: Acknowledge replication
    Leader->>Leader: Commit entry (majority reached)
    Leader->>Leader: Apply to FSM
    Leader->>Client: Success response
    Leader->>Followers: Commit notification
    Followers->>Followers: Apply to FSM
```

### Read Operations

```mermaid
sequenceDiagram
    participant Client
    participant Node
    
    Client->>Node: HTTP GET request
    Node->>Node: Check if can read (not candidate)
    Node->>Node: Read from local store
    Node->>Client: Return value
```

## Node Roles and States

### Leader
- Handles all write operations
- Replications log entries to followers
- Sends periodic heartbeats to maintain leadership
- Coordinates cluster operations

### Follower
- Receives and replicates log entries from leader
- Responds to read requests (if not in candidate state)
- Redirects write operations to leader
- Monitors leader heartbeat

### Candidate
- Node that is attempting to become leader
- Requests votes from other nodes
- Transitions to leader if receives majority votes
- Transitions back to follower if election fails

## Consistency Model

Chorus provides **strong consistency** for write operations through Raft consensus:

- **Linearizable Writes**: All write operations are applied in the same order across all nodes
- **Sequential Consistency**: Reads can be served by any follower (except candidates) but may return slightly stale data
- **Eventual Consistency**: Once a write is committed, it will eventually be applied to all nodes

## Fault Tolerance

The system can tolerate failures while maintaining availability:

- **Node Failure**: Can tolerate up to (N-1)/2 node failures in an N-node cluster
- **Network Partition**: Maintains consistency by ensuring only majority partitions can make progress
- **Leader Failure**: Automatic leader election ensures continued operation
- **Slow Nodes**: Slow nodes don't block the cluster as long as majority is responsive

## Snapshot Management

To maintain performance and limit log growth:

- **Periodic Snapshots**: Created at configurable intervals
- **Log Compaction**: Old log entries are discarded after snapshotting
- **Efficient Recovery**: New nodes can bootstrap from latest snapshot
- **Storage Optimization**: Reduces disk usage and recovery time

## Configuration Management

Each node can be configured through:

- **JSON Configuration Files**: Primary configuration method
- **YAML Configuration Files**: Alternative configuration format
- **Command Line Flags**: Runtime configuration options
- **Default Values**: Sensible defaults for easy deployment

## Monitoring and Observability

The system provides several monitoring endpoints:

- **Cluster Status**: Overall cluster health and state
- **Node Information**: Individual node status and role
- **Leader Information**: Current cluster leader details
- **Node List**: Complete list of cluster members
