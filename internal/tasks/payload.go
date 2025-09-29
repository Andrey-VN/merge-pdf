package tasks

type TasksCreateRequest struct {
	Title  string `json:"title" validate:"required"`
	Status string `json:"status" validate:"required,oneof=new pending in_progress done"`
}

type Status string

const (
	StatusNew        Status = "new"
	StatusPending    Status = "pending"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

func (s Status) IsValid() bool {
	switch s {
	case StatusNew, StatusPending, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}
