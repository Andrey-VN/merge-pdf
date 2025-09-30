package tasks

import (
	"github.com/Andrey-VN/merge-pdf/pkg/db"
	"gorm.io/gorm/clause"
)

// type TasksRepositoryDeps struct { //это ичключительно для бд
// 	DataBase *db.Db
// }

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

func (repository *TasksRepository) GetById(id string) (*Task, error) {
	var task Task
	// result := repo.DataBase.DB.First(&task, id)
	if res := repository.DataBase.DB.First(&task, "id = ?", id); res.Error != nil {
		// if res := repository.DataBase.DB.Table("tasks", "id = ?", id); res.Error != nil { hz
		return nil, res.Error
	}

	return &task, nil
}

func (repository *TasksRepository) Update(task *Task) (*Task, error) {
	// .Clauses(clause.Returning{}) возвращает значения, измененные в БД
	if res := repository.DataBase.DB.Clauses(clause.Returning{}).Updates(task); res.Error != nil {
		return nil, res.Error
	}

	return task, nil
}

func (repository *TasksRepository) Delete(id uint) error {
	if res := repository.DataBase.DB.Delete(&Task{}, id); res.Error != nil {
		return res.Error
	}

	return nil
}

func (repository *TasksRepository) GetTaskAll(limit, offset uint) []Task {
	var tasks []Task
	repository.DataBase.
		Table("tasks").
		Where("deleted_at is null").
		Order("id asc").
		Limit(int(limit)).
		Offset(int(offset)).
		Scan(&tasks)
	return tasks
}

func (repository *TasksRepository) Count() int64 {
	var count int64
	repository.DataBase.
		Table("tasks").
		Where("deleted_at is null").
		Count(&count)

	return count
}
