package api

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type RenewAccessTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type RenewAccessTokenResponse struct {
	AccessToken string `json:"access_token"`
}

func (server *Server) renewAccessToken(ctx *gin.Context) {
	var req RenewAccessTokenRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errResponse(err, statusCode(http.StatusBadRequest), "Invalid request parameter"))
		return
	}

	payload, err := server.token.VerifyToken(req.RefreshToken)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, errResponse(err, statusCode(http.StatusUnauthorized), "Token not authorized"))
		return
	}

	// fmt.Println("RenewAccessToken payload:", payload.ID)

	session, err := server.store.GetSession(ctx, payload.ID)

	fmt.Printf("session: %+v\n", session)

	fmt.Printf("payload: %+v\n", payload)

	if err != nil {
		switch err {
		case sql.ErrNoRows:
			ctx.JSON(http.StatusNotFound, errResponse(err, statusCode(http.StatusNotFound), "Session not available or expired"))
		default:
			ctx.JSON(http.StatusInternalServerError, errResponse(err, statusCode(http.StatusInternalServerError), "Internal server error"))
		}
		return
	}

	if session.IsBlocked {
		err = errors.New("session is blocked")
		ctx.JSON(http.StatusUnauthorized, errResponse(err, statusCode(http.StatusUnauthorized), "Token renewal failed"))
		return
	}

	if session.Email != payload.Email {
		err = errors.New("session email does not match payload email")
		ctx.JSON(http.StatusUnauthorized, errResponse(err, statusCode(http.StatusUnauthorized), "Token renewal failed"))
		return
	}

	newAccessToken, _, err := server.token.CreateToken(payload.Email, server.config.AccessTokenDuration)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errResponse(err, statusCode(http.StatusInternalServerError), "Token renewal failed"))
		return
	}

	res := RenewAccessTokenResponse{
		AccessToken: newAccessToken,
	}

	ctx.JSON(http.StatusOK, successResponse(res, "Token renewal success"))
}
