package api

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	db "github.com/haniifac/db/sqlc"
)

type ListMoviesRequest struct {
	Country string `form:"country" binding:"required,len=2"`  // ISO-3166-1 alpha-2
	GenreID int64  `form:"genre_id" binding:"required,min=1"` // genre id
	// Page     int32  `form:"page" binding:"min=1"`              // default = 1
	// PageSize int32  `form:"page_size" binding:"min=1,max=100"` // default = 20
	Page     int32 `form:"page"`                        // default = 1
	PageSize int32 `form:"page_size" binding:"max=100"` // default = 20
	// Sort     string `form:"sort" binding:"oneof=year -year"`   // default = -year
	Sort string `form:"sort"` // default = -year
}

type ListFavoriteMoviesRequest struct {
	Country  string `form:"country" binding:"required,len=2"`
	UserID   int64  `form:"user_id" binding:"required"`
	Page     int32  `form:"page"`                        // default = 1
	PageSize int32  `form:"page_size" binding:"max=100"` // default = 20
	Sort     string `form:"sort"`                        // default = -date_added
}

type ListFavoriteMoviesResponse struct {
	MovieID string `json:"id"`
	Title   string `json:"title"`
	Year    int32  `json:"year"`
}

func (server *Server) ListMovies(ctx *gin.Context) {
	var req ListMoviesRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errResponse(err))
		return
	}

	// Apply defaults
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}
	if req.Sort == "" {
		req.Sort = "-year"
	}

	// validate sort value to have only "-year" or "year"
	sortDir := "DESC"
	if req.Sort == "year" {
		sortDir = "ASC"
	}

	arg := db.ListMoviesParams{
		CountryCode: req.Country,
		GenreID:     req.GenreID,
		Limit:       req.PageSize,
		Offset:      req.PageSize * (req.Page - 1),
		Sort:        sortDir,
	}

	movies, err := server.store.ListMovies(ctx, arg)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errResponse(err))
		return
	}

	ctx.JSON(http.StatusOK, movies)
}

func (server *Server) ListFavoriteMovies(ctx *gin.Context) {
	var req ListFavoriteMoviesRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errResponse(err))
		return
	}

	// Defaults
	page := req.Page
	if page <= 0 {
		page = 1
	}

	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}

	// Normalize sort
	sort := strings.ToLower(req.Sort)
	if sort != "date_added" && sort != "-date_added" {
		sort = "-date_added"
	}

	if sort == "date_added" {
		server.favoriteMoviesAscending(ctx, req)
	} else {
		server.favoriteMoviesDescending(ctx, req)
	}
}

func (server *Server) favoriteMoviesAscending(ctx *gin.Context, req ListFavoriteMoviesRequest) {
	arg := db.ListUserSavedMoviesAscParams{
		UserID:      req.UserID,
		CountryCode: req.Country,
		Limit:       req.PageSize,
		Offset:      req.PageSize * (req.Page - 1),
	}

	res, err := server.store.ListUserSavedMoviesAsc(ctx, arg)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errResponse(err))
	}

	ctx.JSON(http.StatusOK, res)
}

func (server *Server) favoriteMoviesDescending(ctx *gin.Context, req ListFavoriteMoviesRequest) {
	arg := db.ListUserSavedMoviesDescParams{
		UserID:      req.UserID,
		CountryCode: req.Country,
		Limit:       req.PageSize,
		Offset:      req.PageSize * (req.Page - 1),
	}

	res, err := server.store.ListUserSavedMoviesDesc(ctx, arg)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errResponse(err))
	}

	ctx.JSON(http.StatusOK, res)
}
