package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	db "github.com/haniifac/db/sqlc"
	"github.com/lib/pq"
)

type CreateUserRequest struct {
	Name      string `json:"name"`
	Birthdate string `json:"birthdate"`
}

func (server *Server) CreateUser(ctx *gin.Context) {
	var req CreateUserRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errResponse(err))
		return
	}

	birthDate, err := time.Parse("2006-01-02", req.Birthdate)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errResponse(err))
		return
	}

	arg := db.CreateUserParams{
		Name:        req.Name,
		DateOfBirth: birthDate,
	}

	user, err := server.store.CreateUser(ctx, arg)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			switch pqErr.Code.Name() {
			case "unique_violation", "foreign_key_violation":
				ctx.JSON(http.StatusForbidden, errResponse(err))
				return
			}
		}

		ctx.JSON(http.StatusInternalServerError, errResponse(err))
		return
	}

	ctx.JSON(http.StatusOK, user)
}
