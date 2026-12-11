
package handler

import (
	"github.com/AnmolKothari22/Hoarder/internal/repository/postgres"
)

type UserHandler struct {
    repo *repository.PostgressRepository
}

func NewUserHandler(repo *repository.PostgressRepository) *UserHandler {
    return &UserHandler{
        repo: repo,
    }
}