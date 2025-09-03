package sqlc_sqlite_task_repository

import (
	"context"

	"github.com/jinzhu/copier"
	"github.com/tuanemuy/gin-task/internal/adapters/sqlc_sqlite"
	"github.com/tuanemuy/gin-task/internal/domain/task"
	"github.com/tuanemuy/gin-task/internal/domain/task/port/task_repository"
)

type SqlcSqliteTaskRepository struct {
	Queries *sqlc_sqlite.Queries
}

func (repository *SqlcSqliteTaskRepository) CreateTask(context context.Context, input *task_repository.CreateTaskParams) (*task.Task, error) {
	params := sqlc_sqlite.CreateTaskParams{}
	err := copier.Copy(&params, &input)

	if err != nil {
		return nil, err
	}

	t, err := repository.Queries.CreateTask(context, params)

	if err != nil {
		return nil, err
	}

	newTask := task.Task{}
	err = copier.Copy(&newTask, &t)

	if err != nil {
		return nil, err
	}

	return &newTask, nil
}

func (repository *SqlcSqliteTaskRepository) GetTaskByID(context context.Context, id string) (*task.Task, error) {
	t, err := repository.Queries.GetTaskByID(context, id)

	if err != nil {
		return nil, err
	}

	task := task.Task{}
	err = copier.Copy(&task, &t)

	if err != nil {
		return nil, err
	}

	return &task, nil
}

func (repository *SqlcSqliteTaskRepository) ListTasksByUserID(context context.Context, input *task_repository.ListTasksByUserIDParams) ([]*task.Task, error) {
	params := sqlc_sqlite.ListTasksByUserIDParams{}
	err := copier.Copy(&params, &input)

	if err != nil {
		return nil, err
	}

	tasks, err := repository.Queries.ListTasksByUserID(context, params)

	if err != nil {
		return nil, err
	}

	var result []*task.Task
	err = copier.Copy(&result, &tasks)

	if err != nil {
		return nil, err
	}

	return result, nil
}

func (repository *SqlcSqliteTaskRepository) UpdateTask(context context.Context, id string, input *task_repository.UpdateTaskParams) (*task.Task, error) {
	params := sqlc_sqlite.UpdateTaskParams{
		ID: id,
	}
	err := copier.Copy(&params, &input)

	if err != nil {
		return nil, err
	}

	t, err := repository.Queries.UpdateTask(context, params)

	if err != nil {
		return nil, err
	}

	task := task.Task{}
	err = copier.Copy(&task, &t)

	if err != nil {
		return nil, err
	}

	return &task, nil
}

func (repository *SqlcSqliteTaskRepository) DeleteTask(context context.Context, id string) error {
	return repository.Queries.DeleteTask(context, id)
}
