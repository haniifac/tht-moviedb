package api

import (
	"github.com/gin-gonic/gin"
	db "github.com/haniifac/db/store"
	"github.com/haniifac/util"
)

type Server struct {
	config util.Config
	router *gin.Engine
	store  db.Store
}

func NewServer(config util.Config, store db.Store) (*Server, error) {
	server := &Server{
		config: config,
		store:  store,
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
	router.POST("/users", server.CreateUser)
	// router.POST("/login", server.loginUser)

	router.GET("/genres", server.ListGenres)
	// router.GET("/movies", server.ListMovies)

	// router.GET("/movies/favorite", server.ListFavoriteMovie)
	// router.POST("/movies/favorite", server.AddFavoriteMovie)
	// router.DELETE("/movies/favorite", server.RemoveFavoriteMovie)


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
