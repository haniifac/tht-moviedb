package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	db "github.com/haniifac/db/sqlc"
)

type ListMoviesRequest struct {
	Country string `form:"country" binding:"required,len=2"` // ISO-3166-1 alpha-2
	GenreID int64  `form:"genre" binding:"required,min=1"`   // genre id
	// Page     int32  `form:"page" binding:"min=1"`              // default = 1
	// PageSize int32  `form:"page_size" binding:"min=1,max=100"` // default = 20
	Page     int32 `form:"page"`                        // default = 1
	PageSize int32 `form:"page_size" binding:"max=100"` // default = 20
	// Sort     string `form:"sort" binding:"oneof=year -year"`   // default = -year
	Sort string `form:"sort"` // default = -year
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

	// Convert sort into SQL direction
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
