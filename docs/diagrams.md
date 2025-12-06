# Chorus Architecture Diagrams

This document provides visual representations of the Chorus system architecture, data flows, and operational processes.

## System Architecture Overview

```mermaid
graph TB
    subgraph "Client Layer"
        Client1[Client Application]
        Client2[Web Application]
        Client3[Mobile App]
    end
    
    subgraph "Load Balancer"
        LB[Load Balancer]
    end
    
    subgraph "Chorus Cluster"
        subgraph "Node 1"
            HTTP1[HTTP API :8080]
            Raft1[Raft :8081]
            KV1[KV Store]
        end
        
        subgraph "Node 2"
            HTTP2[HTTP API :8082]
            Raft2[Raft :8083]
            KV2[KV Store]
        end
        
        subgraph "Node 3"
            HTTP3[HTTP API :8084]
            Raft3[Raft :8085]
            KV3[KV Store]
        end
        
        Raft1 <--> Raft2
        Raft2 <--> Raft3
        Raft3 <--> Raft1
    end
    
    Client1 --> LB
    Client2 --> LB
    Client3 --> LB
    
    LB --> HTTP1
    LB --> HTTP2
    LB --> HTTP3
```

## Component Interaction Flow

```mermaid
sequenceDiagram
    participant Client
    participant HTTPServer
    participant RaftLayer
    participant FSM
    participant KVStore
    participant Transport
    
    Client->>HTTPServer: HTTP Request
    HTTPServer->>RaftLayer: Operation Request
    RaftLayer->>Transport: Send to Cluster
    Transport-->>RaftLayer: Majority Ack
    RaftLayer->>FSM: Apply Command
    FSM->>KVStore: Update State
    FSM-->>RaftLayer: Apply Result
    RaftLayer-->>HTTPServer: Operation Result
    HTTPServer-->>Client: HTTP Response
```

## Write Operation Flow

```mermaid
sequenceDiagram
    participant Client
    participant Leader
    participant Follower1
    participant Follower2
    participant Follower3
    
    Client->>Leader: Write Request
    Leader->>Leader: Validate Request
    Leader->>Leader: Append to Log
    Leader->>Follower1: AppendEntries RPC
    Leader->>Follower2: AppendEntries RPC
    Leader->>Follower3: AppendEntries RPC
    
    Follower1->>Leader: Success Response
    Follower2->>Leader: Success Response
    Follower3->>Leader: Success Response
    
    Leader->>Leader: Majority Reached
    Leader->>Leader: Commit Entry
    Leader->>Leader: Apply to FSM
    
    Leader->>Client: Success Response
    
    Leader->>Follower1: Commit Notification
    Leader->>Follower2: Commit Notification
    Leader->>Follower3: Commit Notification
    
    Follower1->>Follower1: Apply to FSM
    Follower2->>Follower2: Apply to FSM
    Follower3->>Follower3: Apply to FSM
```

## Read Operation Flow

```mermaid
sequenceDiagram
    participant Client
    participant Node
    
    alt Node is Leader
        Client->>Node: Read Request
        Node->>Node: Check Committed State
        Node->>Client: Latest Data
    else Node is Follower
        Client->>Node: Read Request
        Node->>Node: Check if Can Read
        Node->>Client: Possibly Stale Data
    else Node is Candidate
        Client->>Node: Read Request
        Node->>Client: Service Unavailable
    end
```

## Leader Election Process

```mermaid
sequenceDiagram
    participant F1 as Follower 1
    participant F2 as Follower 2
    participant F3 as Follower 3
    
    note over F1,F3: Normal operation with leader
    
    F1->>F1: Leader timeout detected
    F1->>F1: Become candidate
    F1->>F2: RequestVote RPC
    F1->>F3: RequestVote RPC
    
    F2->>F2: Vote for candidate
    F3->>F3: Vote for candidate
    
    F2->>F1: Vote granted
    F3->>F1: Vote granted
    
    F1->>F1: Majority votes received
    F1->>F1: Become leader
    
    F1->>F2: AppendEntries (heartbeat)
    F1->>F3: AppendEntries (heartbeat)
    
    note over F1,F3: New leader established
```

