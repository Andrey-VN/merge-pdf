package tasks

import (
	"encoding/json"
	"net/http"

	"github.com/Andrey-VN/merge-pdf/pkg/db"
	"github.com/go-playground/validator/v10"
)

type TasksHandler struct {
	Db *db.Db
}

type TasksHandlerDeps struct {
	Db *db.Db
}

func NewTasksHandler(router *http.ServeMux, deps *TasksHandlerDeps) {
	handler := &TasksHandler{
		Db: deps.Db,
	}

	router.HandleFunc("POST /tasks", handler.Create())
	router.HandleFunc("GET /tasks", handler.GetTask())
	router.HandleFunc("GET /tasks/{id}", handler.GetTasks())
	router.HandleFunc("PUT /tasks/{id}", handler.Delete())
	router.HandleFunc("DELETE /tasks/{id}", handler.Delete())
}

func (handler *TasksHandler) Create() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body TasksCreateRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if err := validator.New().Struct(body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		task := NewTask(body.Title, body.Status)
		taskMigr, err := NewTaskReposirory(handler.Db).Create(task)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(taskMigr)
	}
}

func (handler *TasksHandler) GetTask() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

	}
}

func (handler *TasksHandler) GetTasks() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

	}
}

func (handler *TasksHandler) Update() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

	}
}

func (handler *TasksHandler) Delete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

	}
}
