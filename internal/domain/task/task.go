package task

type Task struct {
	ID          string
	UserID      string
	Title       string
	Description string
	Status      TaskStatus
	DueDate     string
	CreatedAt   string
	UpdatedAt   string
}

type TaskStatus string

const (
	Pending   TaskStatus = "PENDING"
	Completed TaskStatus = "COMPLETED"
)

func NewTaskStatus(status string) TaskStatus {
	switch status {
	case "PENDING":
		return Pending
	case "COMPLETED":
		return Completed
	default:
		return Pending
	}
}

type A struct {
	Name string
}

type B struct {
	Name string
}
