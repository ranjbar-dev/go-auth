package repository

import (
	"context"
	sql_gen "go-auth/sql/gen"
)

func (r *Repository) CreateUser(id int64, name string, username string, createdAt int64) error {

	_, err := sql_gen.New(r.db).InsertUser(context.Background(), sql_gen.InsertUserParams{
		ID:        id,
		Name:      name,
		Username:  username,
		CreatedAt: createdAt,
	})

	return err
}

func (r *Repository) FindUser(id int64) (sql_gen.User, error) {

	return sql_gen.New(r.db).FindUser(context.Background(), id)
}
