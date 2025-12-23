package api

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	db "github.com/haniifac/moviesdiscovery/db/store"
	"github.com/haniifac/moviesdiscovery/token"
	"github.com/haniifac/moviesdiscovery/util"
)

type Server struct {
	config util.Config
	router *gin.Engine
	store  db.Store
	token  token.Maker
	server *http.Server
}

func NewServer(config util.Config, store db.Store) (*Server, error) {
	tokenMaker, err := token.NewJWTMaker(config.TokenSymmetricKey)
	if err != nil {
		return nil, fmt.Errorf("cannot create token maker: %w", err)
	}

	server := &Server{
		config: config,
		store:  store,
		token:  tokenMaker,
	}

	server.setRouter()
	return server, nil
}

func (server *Server) setRouter() {
	router := gin.Default()

	// health check
	router.GET("/health", func(c *gin.Context) {
		if err := server.store.Ping(); err != nil {
			c.JSON(503, gin.H{"status": "unavailable", "database": "down"})
			return
		}
		c.JSON(200, gin.H{"status": "available", "database": "up"})
	})

	// public routes
	router.POST("/users", server.CreateUser)
	router.POST("/login", server.loginUser)
	router.POST("/refresh", server.renewAccessToken)
	router.GET("/movies/:id", server.GetMovieDetails)

	// private routes
	authRoutes := router.Group("/", server.authMiddleware(server.token))
	authRoutes.GET("/genres", server.ListGenres)
	authRoutes.GET("/movies", server.ListMovies)
	authRoutes.GET("/movies/favorite", server.ListFavoriteMovies)
	authRoutes.POST("/movies/favorite", server.AddFavoriteMovie)
	authRoutes.DELETE("/movies/favorite", server.RemoveFavoriteMovie)
	authRoutes.GET("/movies/suggestion", server.GetMovieSuggestion)

	server.router = router

	server.server = &http.Server{
		Handler: router,
	}
}

func (server *Server) Start(address string) error {
	server.server.Addr = address
	return server.server.ListenAndServe()
}

func (server *Server) Shutdown(ctx context.Context) error {
	return server.server.Shutdown(ctx)
}

func errResponse(err error, code string, msg string) gin.H {
	return gin.H{
		"error": gin.H{
			"code":    code,
			"message": msg,
			"details": err.Error(),
		},
	}
}

func successResponse(data any, msg string) gin.H {
	return gin.H{
		"message": msg,
		"data":    data,
	}
}

func listResponse(data any, page int, size int, total int) gin.H {
	return gin.H{
		"data":       data,
		"page":       page,
		"page_size":  size,
		"total":      total,
		"total_page": math.Ceil(float64(total) / float64(size)),
	}
}

func statusCode(status int) string {
	txt := http.StatusText(status)

	var sb strings.Builder
	words := strings.Fields(strings.ToUpper(txt))

	for i, word := range words {
		if i > 0 {
			sb.WriteByte('_')
		}
		sb.WriteString(word)
	}

	return sb.String()
}
