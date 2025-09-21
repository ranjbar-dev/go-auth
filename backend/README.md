### Quick start 

- create new file in config directory with name config.json from config.example.json

- creaet sqlite.db file in root directory

- run `go run sql/schemas/migration.go` to create schemas in database 

- for development, run `go run cmd/main.go`

- for production, run `docker run --name go-auth-container -d --restart unless-stopped -v sqlite.db:sqlite.db -p 8080:8080 .`