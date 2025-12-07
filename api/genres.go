package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	db "github.com/haniifac/moviesdiscovery/db/sqlc"
)

type ListGenresRequest struct {
	Page     int32 `form:"page,default=1" binding:"min=1"`
	PageSize int32 `form:"page_size,default=20" binding:"min=1,max=100"`
}

func (server *Server) ListGenres(ctx *gin.Context) {
	var req ListGenresRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errResponse(err, statusCode(http.StatusBadRequest), "Invalid request parameter"))
		return
	}

	total, err := server.store.CountGenres(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errResponse(err, statusCode(http.StatusInternalServerError), "Internal server error"))
		return
	}

	genres, err := server.store.ListGenres(ctx, db.ListGenresParams{
		Limit:  req.PageSize,
		Offset: req.PageSize * (req.Page - 1),
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errResponse(err, statusCode(http.StatusInternalServerError), "Internal server error"))
		return
	}

	ctx.JSON(http.StatusOK, listResponse(genres, int(req.Page), int(req.PageSize), int(total)))
}
