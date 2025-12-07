package api

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
	db "github.com/haniifac/moviesdiscovery/db/sqlc"
	c "github.com/haniifac/moviesdiscovery/error"
	"github.com/lib/pq"
)

type ListMoviesRequest struct {
	Country  string `form:"country" binding:"required,len=2"`              // ISO-3166-1 alpha-2 country code
	GenreID  int64  `form:"genre_id" binding:"required,min=1"`             // genre id
	Page     int32  `form:"page,default=1" binding:"min=1"`                // default = 1
	PageSize int32  `form:"page_size,default=20" binding:"min=1,max=100"`  // default = 20
	Sort     string `form:"sort,default=-year" binding:"oneof=year -year"` // default = -year
}

type ListFavoriteMoviesRequest struct {
	Country  string `form:"country" binding:"required,len=2"`
	UserID   int64  `form:"user_id" binding:"required"`
	Page     int32  `form:"page,default=1" binding:"min=1"`               // default = 1
	PageSize int32  `form:"page_size,default=20" binding:"min=1,max=100"` // default = 20
	Sort     string `form:"sort" binding:"oneof=date_added -date_added"`  // default = -date_added
}

type ListFavoriteMoviesResponse struct {
	MovieID string `json:"id"`
	Title   string `json:"title"`
	Year    int32  `json:"year"`
}

type AddFavoriteMovieRequest struct {
	Country string `json:"country"`
	UserID  int64  `json:"user_id"`
	MovieID int64  `json:"movie_id"`
}

type RemoveFavoriteMovieRequest struct {
	UserID  int64 `json:"user_id"`
	MovieID int64 `json:"movie_id"`
}

func (server *Server) ListMovies(ctx *gin.Context) {
	var req ListMoviesRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errResponse(err, statusCode(http.StatusBadRequest), "Invalid request parameter"))
		return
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

	total, err := server.store.CountMovies(ctx, db.CountMoviesParams{
		CountryCode: req.Country,
		GenreID:     req.GenreID,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errResponse(err, statusCode(http.StatusInternalServerError), "Internal server error"))
		return
	}

	movies, err := server.store.ListMovies(ctx, arg)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errResponse(err, statusCode(http.StatusInternalServerError), "Internal server error"))
		return
	}

	ctx.JSON(http.StatusOK, listResponse(movies, int(req.Page), int(req.PageSize), int(total)))
}

func (server *Server) ListFavoriteMovies(ctx *gin.Context) {
	var req ListFavoriteMoviesRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errResponse(err, statusCode(http.StatusBadRequest), "Invalid request parameter"))
		return
	}

	sort := strings.ToLower(req.Sort)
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

	total, err := server.store.CountUserSavedMovies(ctx, db.CountUserSavedMoviesParams{
		UserID:      req.UserID,
		CountryCode: req.Country,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errResponse(err, statusCode(http.StatusInternalServerError), "Internal server error"))
	}

	res, err := server.store.ListUserSavedMoviesAsc(ctx, arg)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errResponse(err, statusCode(http.StatusInternalServerError), "Internal server error"))
	}

	ctx.JSON(http.StatusOK, listResponse(res, int(req.Page), int(req.PageSize), int(total)))
}

func (server *Server) favoriteMoviesDescending(ctx *gin.Context, req ListFavoriteMoviesRequest) {
	arg := db.ListUserSavedMoviesDescParams{
		UserID:      req.UserID,
		CountryCode: req.Country,
		Limit:       req.PageSize,
		Offset:      req.PageSize * (req.Page - 1),
	}

	total, err := server.store.CountUserSavedMovies(ctx, db.CountUserSavedMoviesParams{
		UserID:      req.UserID,
		CountryCode: req.Country,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errResponse(err, statusCode(http.StatusInternalServerError), "Internal server error"))
	}

	res, err := server.store.ListUserSavedMoviesDesc(ctx, arg)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errResponse(err, statusCode(http.StatusInternalServerError), "Internal server error"))
	}

	ctx.JSON(http.StatusOK, listResponse(res, int(req.Page), int(req.PageSize), int(total)))
}

func (server *Server) AddFavoriteMovie(ctx *gin.Context) {
	var req AddFavoriteMovieRequest
	err := ctx.ShouldBindJSON(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errResponse(err, statusCode(http.StatusBadRequest), "Invalid request parameter"))
	}

	ma, err := server.store.ListMovieAvailability(ctx, req.MovieID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, errResponse(err, statusCode(http.StatusNotFound), "Movie unavailable"))
	}

	if !slices.ContainsFunc(ma, func(c db.Country) bool {
		return c.Code == req.Country
	}) {
		errMsg := fmt.Errorf("movie is banned in country with code %s", req.Country)
		ctx.JSON(http.StatusUnprocessableEntity, errResponse(errors.New("movie banned"), c.UNAVAILABLE_IN_COUNTRY.String(), errMsg.Error()))
		return
	}

	arg := db.SaveUserMovieParams{
		UserID:  req.UserID,
		MovieID: req.MovieID,
	}

	err = server.store.SaveUserMovie(ctx, arg)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			switch pqErr.Code.Name() {
			case "unique_violation", "foreign_key_violation":
				errMsg := fmt.Errorf("this movie already exist in user saved movies")
				ctx.JSON(http.StatusConflict, errResponse(err, c.DUPLICATED_SAVE.String(), errMsg.Error()))
				return
			}
		}

		ctx.JSON(http.StatusInternalServerError, errResponse(err, statusCode(http.StatusInternalServerError), "Internal server error"))
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Movie saved to favorite."})
}

func (server *Server) RemoveFavoriteMovie(ctx *gin.Context) {
	var req RemoveFavoriteMovieRequest
	err := ctx.ShouldBindJSON(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errResponse(err, statusCode(http.StatusBadRequest), "Invalid request parameter"))
		return
	}

	_, err = server.store.GetUserSavedMovie(ctx, db.GetUserSavedMovieParams{
		UserID:  req.UserID,
		MovieID: req.MovieID,
	})

	if err != nil {
		if err == sql.ErrNoRows {
			ctx.JSON(http.StatusNotFound, errResponse(err, statusCode(http.StatusNotFound), "Movie not available in user favorite"))
			return
		}

		ctx.JSON(http.StatusInternalServerError, errResponse(err, statusCode(http.StatusInternalServerError), "Internal server error"))
		return
	}

	err = server.store.RemoveUserMovie(ctx, db.RemoveUserMovieParams{
		UserID:  req.UserID,
		MovieID: req.MovieID,
	})

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errResponse(err, statusCode(http.StatusInternalServerError), "Internal server error"))
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Favorite movie deleted successfully.",
	})
}
