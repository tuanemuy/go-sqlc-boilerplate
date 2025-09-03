package user_repository

import (
	"github.com/tuanemuy/gin-task/internal/domain/account"
)

type CreateUserParams struct {
	ID   string
	Name string
}

type UserRepository interface {
	GetUserByID(id string) (*account.User, error)
	CreateUser(input *CreateUserParams) (*account.User, error)
}
