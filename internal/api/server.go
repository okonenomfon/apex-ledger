package api

import (
	"github.com/gin-gonic/gin"
	"github.com/okonenomfon/apex-ledger/internal/db"
)

// Serve HTTP requests.
type Server struct {
	store  *db.Store
	router *gin.Engine
}

// Create new HTTP server and set up routing.
func NewServer(store *db.Store) *Server {
	server := &Server{store: store}
	router := gin.Default()

	// Register Routes
	router.POST("/accounts", server.createAccount)
	router.POST("/transfers", server.createTransfer)

	server.router = router
	return server
}

// Run the server on specific address.
func (server *Server) Start(address string) error {
	return server.router.Run(address)
}

// Helper to format error messages
func errorResponse(err error) gin.H {
	return gin.H{"error": err.Error()}
}