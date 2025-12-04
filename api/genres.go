package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	db "github.com/haniifac/db/sqlc"
)

type ListGenresRequest struct {
	Page     int32 `form:"page"`
	PageSize int32 `form:"page_size" binding:"max=100"`
}

func (server *Server) ListGenres(ctx *gin.Context) {
	var req ListGenresRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errResponse(err, statusCode(http.StatusBadRequest), "Invalid request parameter"))
		return
	}

	var page int32 = 1      // default page
	var pageSize int32 = 20 // default page size

	if req.Page > 1 {
		page = req.Page
	}

	if req.PageSize > 1 {
		pageSize = req.PageSize
	}

	arg := db.ListGenresParams{
		Limit:  pageSize,
		Offset: pageSize * (page - 1),
	}

	total, err := server.store.CountGenres(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errResponse(err, statusCode(http.StatusInternalServerError), "Internal server error"))
		return
	}

	genres, err := server.store.ListGenres(ctx, arg)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errResponse(err, statusCode(http.StatusInternalServerError), "Internal server error"))
		return
	}

	ctx.JSON(http.StatusOK, listResponse(genres, int(page), int(pageSize), int(total)))
}
