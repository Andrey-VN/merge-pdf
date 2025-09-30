package tasks

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"
)

type TasksHandlerDeps struct { //это ичключительно для бд
	TasksRepository *TasksRepository
}

type TasksHandler struct {
	TasksRepository *TasksRepository
}

func NewTasksHandler(router *http.ServeMux, deps *TasksHandlerDeps) {
	handler := &TasksHandler{
		TasksRepository: deps.TasksRepository,
	}

	router.HandleFunc("POST /tasks", handler.Create())
	router.HandleFunc("GET /tasks", handler.GetAll())
	router.HandleFunc("GET /tasks/{id}", handler.GetTask())
	router.HandleFunc("PATCH /tasks/{id}", handler.Update())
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
		// taskMigr, err := NewTaskReposirory(handler.Config.Db.Dsn).Create(task)
		taskMigr, err := handler.TasksRepository.Create(task)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(taskMigr)
	}
}

func (handler *TasksHandler) GetTask() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		task, err := handler.TasksRepository.GetById(id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(task)
	}
}

func (handler *TasksHandler) GetAll() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit, err := strconv.Atoi(r.URL.Query().Get("limit"))
		if err != nil {
			http.Error(w, "Invalid Limit", http.StatusBadRequest)
			return
		}

		offset, err := strconv.Atoi(r.URL.Query().Get("offset"))
		if err != nil {
			http.Error(w, "Invalid Offset", http.StatusBadRequest)
			return
		}

		tasks := handler.TasksRepository.GetTaskAll(uint(limit), uint(offset))
		count := handler.TasksRepository.Count()

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(&GetAllTasksResponse{
			Tasks: tasks,
			Count: count,
		})
	}
}

func (handler *TasksHandler) Update() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body TasksUpdateRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if err := validator.New().Struct(body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		idString := r.PathValue("id")
		id, err := strconv.ParseUint(idString, 10, 32)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		task, err := handler.TasksRepository.Update(&Task{
			Model:  &gorm.Model{ID: uint(id)},
			Title:  body.Title,
			Status: body.Status,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(task)
	}
}

func (handler *TasksHandler) Delete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idString := r.PathValue("id")
		id, err := strconv.ParseUint(idString, 10, 32)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
		}

		if _, err := handler.TasksRepository.GetById(idString); err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		if err := handler.TasksRepository.Delete(uint(id)); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
	}
}
