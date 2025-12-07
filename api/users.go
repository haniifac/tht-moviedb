package api

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	db "github.com/haniifac/moviesdiscovery/db/sqlc"
	"github.com/haniifac/moviesdiscovery/util"
	"github.com/lib/pq"
)

type CreateUserRequest struct {
	Email     string `json:"email" binding:"required,email"`
	Password  string `json:"password" binding:"required,min=5"`
	Name      string `json:"name"`
	Birthdate string `json:"birthdate"`
}

type loginUserRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=5"`
}

type loginUserResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func (server *Server) CreateUser(ctx *gin.Context) {
	var req CreateUserRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errResponse(err, statusCode(http.StatusBadRequest), "Invalid request parameter"))
		return
	}

	birthDate, err := time.Parse("2006-01-02", req.Birthdate)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errResponse(err, statusCode(http.StatusBadRequest), "Invalid request parameter"))
		return
	}

	hashPassword, err := util.HashPassword(req.Password)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errResponse(err, statusCode(http.StatusInternalServerError), "Internal server error"))
		return
	}

	arg := db.CreateUserParams{
		Email:          req.Email,
		Name:           req.Name,
		DateOfBirth:    birthDate,
		HashedPassword: hashPassword,
	}

	user, err := server.store.CreateUser(ctx, arg)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			switch pqErr.Code.Name() {
			case "unique_violation", "foreign_key_violation":
				ctx.JSON(http.StatusForbidden, errResponse(err, statusCode(http.StatusForbidden), "User already available"))
				return
			}
		}

		ctx.JSON(http.StatusInternalServerError, errResponse(err, statusCode(http.StatusInternalServerError), "Internal server error"))
		return
	}

	ctx.JSON(http.StatusOK, successResponse(user, "User successfully created"))
}

func (server *Server) loginUser(ctx *gin.Context) {
	var req loginUserRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errResponse(err, statusCode(http.StatusBadRequest), "Invalid request parameter"))
		return
	}

	user, err := server.store.GetUserByEmail(ctx, req.Email)
	if err != nil {
		switch err {
		case sql.ErrNoRows:
			ctx.JSON(http.StatusNotFound, errResponse(err, statusCode(http.StatusNotFound), "Email or password is wrong"))
		default:
			ctx.JSON(http.StatusInternalServerError, errResponse(err, statusCode(http.StatusInternalServerError), "Internal server error"))
		}
		return
	}

	err = util.CheckPassword(req.Password, user.HashedPassword)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, errResponse(err, statusCode(http.StatusUnauthorized), "Email or password is wrong"))
		return
	}

	accessToken, _, err := server.token.CreateToken(
		user.Email,
		server.config.AccessTokenDuration,
	)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errResponse(err, statusCode(http.StatusInternalServerError), "Internal server error"))
		return
	}

	refreshToken, refreshPayload, err := server.token.CreateToken(
		user.Email,
		server.config.RefreshTokenDuration,
	)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errResponse(err, statusCode(http.StatusInternalServerError), "Internal server error"))
		return
	}

	args := db.CreateSessionParams{
		ID:           refreshPayload.ID,
		Email:        user.Email,
		RefreshToken: refreshToken,
		IpAddress:    ctx.ClientIP(),
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(server.config.RefreshTokenDuration),
		IsBlocked:    false,
	}

	_, err = server.store.CreateSession(ctx, args)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errResponse(err, statusCode(http.StatusInternalServerError), "Internal server error"))
		return
	}

	res := loginUserResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}

	ctx.JSON(http.StatusOK, res)
}
