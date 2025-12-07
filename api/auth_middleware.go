package api

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/haniifac/moviesdiscovery/token"
)

const (
	authHeaderKey           = "authorization"
	authTypeBearer          = "bearer"
	authorizationPayloadKey = "authorization_payload"
)

func (server *Server) authMiddleware(tokenMaker token.Maker) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader(authHeaderKey)
		if len(authHeader) == 0 {
			err := errors.New("authorization header is not provided")
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, errResponse(err, statusCode(http.StatusUnauthorized), "Token not authorized"))
			return
		}

		fields := strings.Fields(authHeader)
		if len(fields) < 2 {
			err := errors.New("invalid authorization header format")
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, errResponse(err, statusCode(http.StatusUnauthorized), "Token not authorized"))
			return
		}

		authType := strings.ToLower(fields[0])
		if authType != authTypeBearer {
			err := fmt.Errorf("unsupported authorization type %s", authType)
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, errResponse(err, statusCode(http.StatusUnauthorized), "Token not authorized"))
			return
		}

		authToken := fields[1]
		payload, err := tokenMaker.VerifyToken(authToken)
		if err != nil {
			err := fmt.Errorf("verify token failed: %v", err)
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, errResponse(err, statusCode(http.StatusUnauthorized), "Token not authorized"))
		}

		ctx.Set(authorizationPayloadKey, payload)
		ctx.Next()
	}
}
