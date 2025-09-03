package sqlc_sqlite_user_repository

import (
	"context"

	"github.com/jinzhu/copier"
	"github.com/tuanemuy/gin-task/internal/adapters/sqlc_sqlite"
	"github.com/tuanemuy/gin-task/internal/domain/account"
	"github.com/tuanemuy/gin-task/internal/domain/account/port/user_repository"
)

type SqlcSqliteUserRepository struct {
	Queries *sqlc_sqlite.Queries
}

func (repository *SqlcSqliteUserRepository) GetUserByID(context context.Context, id string) (*account.User, error) {
	u, err := repository.Queries.GetUserByID(context, id)

	if err != nil {
		return nil, err
	}

	user := account.User{}
	err = copier.Copy(&user, &u)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (repository *SqlcSqliteUserRepository) CreateUser(context context.Context, input *user_repository.CreateUserParams) (*account.User, error) {
	params := sqlc_sqlite.CreateUserParams{}
	err := copier.Copy(&params, &input)

	if err != nil {
		return nil, err
	}

	u, err := repository.Queries.CreateUser(context, params)

	if err != nil {
		return nil, err
	}

	user := account.User{}
	err = copier.Copy(&user, &u)

	if err != nil {
		return nil, err
	}

	return &user, nil
}
