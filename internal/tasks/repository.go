package tasks

import "github.com/Andrey-VN/merge-pdf/pkg/db"

type TasksRepository struct {
	DataBase *db.Db
}

func NewTaskReposirory(db *db.Db) *TasksRepository {
	return &TasksRepository{DataBase: db}
}

func (repository *TasksRepository) Create(task *Task) (*Task, error) {
	if res := repository.DataBase.DB.Create(task); res.Error != nil {
		return nil, res.Error
	}

	return task, nil
}
