package api

import (
	"github.com/gin-gonic/gin"
	"github.com/haniifac/util"
)

type Server struct {
	config util.Config
	router *gin.Engine
}

func NewServer(config util.Config) (*Server, error) {
	server := &Server{
		config: config,
	}

	server.setRouter()
	return server, nil
}

func (server *Server) setRouter() {
	router := gin.Default()

	// router
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "available"})
	})

	server.router = router
}

func (server *Server) Start(address string) error {
	err := server.router.Run(address)
	return err
}

func errResponse(err error) gin.H {
	return gin.H{
		"error": err.Error(),
	}
}
