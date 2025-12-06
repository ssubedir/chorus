package server

import (
	"net/http"

	"chorus/internal/storage"

	"github.com/gin-gonic/gin"
)

// getAllKV handles GET /kv - returns all key-value pairs
func (s *Server) getAllKV(c *gin.Context) {
	if s.store == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Store not initialized"})
		return
	}

	// Check if node can serve reads
	if !s.store.CanRead() {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Node is in candidate state and cannot serve reads",
		})
		return
	}

	allData := s.store.GetAll()
	c.JSON(http.StatusOK, allData)
}

// getKV handles GET /kv/:key - returns a specific key-value pair
func (s *Server) getKV(c *gin.Context) {
	if s.store == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Store not initialized"})
		return
	}

	key := c.Param("key")

	// Check if node can serve reads
	if !s.store.CanRead() {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Node is in candidate state and cannot serve reads",
		})
		return
	}

	value, exists := s.store.Get(key)
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "Key not found"})
		return
	}

	c.JSON(http.StatusOK, value)
}

// setKV handles POST /kv - sets a key-value pair
func (s *Server) setKV(c *gin.Context) {
	if s.store == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Store not initialized"})
		return
	}

	var req storage.SetRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if this node is the leader for write operations
	if !s.store.IsLeader() {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error":         "This node is not the leader. Write operations must go to the leader.",
			"current_state": s.raftNode.State().String(),
			"leader": func() string {
				leaderAddr, _ := s.store.GetLeader()
				return leaderAddr
			}(),
		})
		return
	}

	// Apply operation through Raft consensus
	if err := s.store.SetWithConsensus(req.Key, req.Value); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Key-value pair set successfully",
		"key":     req.Key,
		"value":   req.Value,
	})
}

// deleteKV handles DELETE /kv/:key - deletes a key-value pair
func (s *Server) deleteKV(c *gin.Context) {
	if s.store == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Store not initialized"})
		return
	}

	key := c.Param("key")

	// Check if this node is the leader for write operations
	if !s.store.IsLeader() {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error":         "This node is not the leader. Write operations must go to the leader.",
			"current_state": s.raftNode.State().String(),
			"leader": func() string {
				leaderAddr, _ := s.store.GetLeader()
				return leaderAddr
			}(),
		})
		return
	}

	// Check if key exists
	_, exists := s.store.Get(key)
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "Key not found"})
		return
	}

	// Apply operation through Raft consensus
	if err := s.store.DeleteWithConsensus(key); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Key-value pair deleted successfully",
		"key":     key,
	})
}
