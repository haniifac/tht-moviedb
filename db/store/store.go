package db

import (
	"database/sql"

	sqlc "github.com/haniifac/moviesdiscovery/db/sqlc"
)

type Store interface {
	sqlc.Querier
	Ping() error
}

type SQLStore struct {
	db *sql.DB
	*sqlc.Queries
}

func NewStore(db *sql.DB) Store {
	return &SQLStore{
		db:      db,
		Queries: sqlc.New(db),
	}
}

func (s *SQLStore) Ping() error {
	return s.db.Ping()
}
