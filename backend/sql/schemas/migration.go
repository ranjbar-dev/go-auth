package main

import (
	"go-auth/config"
	"go-auth/internal/sqlite"

	_ "embed"
)

//go:embed 2024_01_01_000000_users.sql
var userSchema string

func main() {

	sqlite.NewConnection(config.Config.Sqlite.Dsn).Exec(userSchema)
}
