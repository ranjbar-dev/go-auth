package sqlite

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

func NewConnection(dsn string) *sql.DB {

	// connect
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		log.Fatal(err)
	}

	return db
}
