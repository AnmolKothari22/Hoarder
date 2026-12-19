
package handler

import (
	"github.com/AnmolKothari22/Hoarder/internal/repository/postgres"
)

type UserHandler struct {
    repo *postgresrepo.UserRepositoryPostgres
}

func NewUserHandler(repo *postgresrepo.UserRepositoryPostgres) *UserHandler {
    return &UserHandler{
        repo: repo,
    }
}