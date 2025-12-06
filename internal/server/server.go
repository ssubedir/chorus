package server

import (
	"chorus/internal/config"
	consensuspkg "chorus/internal/consensus"
	"chorus/internal/storage"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hashicorp/raft"
)

// Server represents our API server with store and router
type Server struct {
	store       *storage.DistributedKVStore
	router      *gin.Engine
	raftNode    *raft.Raft
	raftWrapper *consensuspkg.RaftNode
	httpAddr    string
	raftAddr    string
	nodeID      string
	config      *config.Config
}

// NewServer creates a new server instance
func NewServer(nodeID, httpAddr, raftAddr string) *Server {
	s := &Server{
		router:   gin.Default(),
		httpAddr: httpAddr,
		raftAddr: raftAddr,
		nodeID:   nodeID,
	}

	s.setupRoutes()
	return s
}

// SetupRaft initializes the Raft node
func (s *Server) SetupRaft(raftNode *raft.Raft, raftWrapper *consensuspkg.RaftNode, cfg *config.Config) {
	s.raftNode = raftNode
	s.raftWrapper = raftWrapper
	s.store = storage.NewDistributedKVStore(raftNode, raftWrapper.GetFSMStore())
	s.config = cfg
}

// setupRoutes defines all API routes
func (s *Server) setupRoutes() {
	// KV API routes
	api := s.router.Group("/kv")
	{
		api.GET("/", s.getAllKV)
		api.GET("/:key", s.getKV)
		api.POST("/", s.setKV)
		api.DELETE("/:key", s.deleteKV)
	}

	// Cluster management routes
	cluster := s.router.Group("/cluster")
	{
		cluster.GET("/status", s.getClusterStatus)
		cluster.GET("/leader", s.getLeader)
		cluster.GET("/nodes", s.getNodes)
	}
}

// Start starts the server
func (s *Server) Start(addr string) error {
	return s.router.Run(addr)
}

// Stop stops the server
func (s *Server) Stop() {
	// Nothing to stop for now
}

// GetStore returns the distributed KV store
func (s *Server) GetStore() *storage.DistributedKVStore {
	return s.store
}

// GetRaft returns the Raft node
func (s *Server) GetRaft() *raft.Raft {
	return s.raftNode
}

// getClusterStatus handles GET /cluster/status
func (s *Server) getClusterStatus(c *gin.Context) {
	if s.raftNode == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Raft not initialized"})
		return
	}

	leaderAddr, leaderID := s.store.GetLeader()
	config := s.raftNode.GetConfiguration()

	var nodes []string
	for _, server := range config.Configuration().Servers {
		nodes = append(nodes, string(server.ID))
	}

	status := gin.H{
		"node_id":   s.nodeID,
		"state":     s.raftNode.State().String(),
		"leader":    leaderAddr,
		"leader_id": leaderID,
		"http_addr": s.httpAddr,
		"raft_addr": s.raftAddr,
		"nodes":     nodes,
		"is_leader": s.store.IsLeader(),
	}

	c.JSON(http.StatusOK, status)
}

// getLeader handles GET /cluster/leader
func (s *Server) getLeader(c *gin.Context) {
	if s.raftNode == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Raft not initialized"})
		return
	}

	leaderAddr, leaderID := s.store.GetLeader()

	c.JSON(http.StatusOK, gin.H{
		"leader":    leaderAddr,
		"leader_id": leaderID,
	})
}

// getNodes handles GET /cluster/nodes
func (s *Server) getNodes(c *gin.Context) {
	if s.raftNode == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Raft not initialized"})
		return
	}

	config := s.raftNode.GetConfiguration()
	var nodes []string
	for _, server := range config.Configuration().Servers {
		nodes = append(nodes, string(server.ID))
	}

	c.JSON(http.StatusOK, nodes)
}
