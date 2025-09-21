package repository

import (
	"database/sql"
	"go-auth/config"
	"go-auth/internal/sqlite"
)

type Repository struct {
	db *sql.DB
}

func NewRepository() *Repository {

	return &Repository{db: sqlite.NewConnection(config.Config.Sqlite.Dsn)}
}
