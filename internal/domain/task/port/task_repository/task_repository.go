package task_repository

import (
	"github.com/tuanemuy/gin-task/internal/domain/task"
)

type CreateTaskParams struct {
	UserID      string
	Title       string
	Description string
	TaskStatus  task.TaskStatus
	DueDate     string
}

type UpdateTaskParams struct {
	Title       *string
	Description *string
	TaskStatus  *task.TaskStatus
	DueDate     *string
}

type ListTasksByUserIDParams struct {
	UserID     string
	TaskStatus *task.TaskStatus
	PageOffset int
	PageLimit  int
}

type TaskRepository interface {
	CreateTask(input *CreateTaskParams) (*task.Task, error)
	GetTaskByID(id string) (*task.Task, error)
	ListTasksByUserID(input *ListTasksByUserIDParams) ([]*task.Task, error)
	UpdateTask(id string, input *UpdateTaskParams) (*task.Task, error)
	DeleteTask(id string) error
}
