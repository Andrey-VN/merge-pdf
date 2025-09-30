package main

import (
	"fmt"
	"net/http"

	"github.com/Andrey-VN/merge-pdf/configs"
	"github.com/Andrey-VN/merge-pdf/internal/pdf"
	"github.com/Andrey-VN/merge-pdf/internal/tasks"
	"github.com/Andrey-VN/merge-pdf/pkg/db"
)

func main() {
	config := configs.LoadConfig()
	db := db.NewDb(config)
	router := http.NewServeMux()

	//repository
	taskRepo := tasks.NewTaskReposirory(db)

	//handler
	router.HandleFunc("/hello", hello)
	tasks.NewTasksHandler(router, &tasks.TasksHandlerDeps{
		TasksRepository: taskRepo,
	})
	pdf.NewPdfHandler(router)

	server := http.Server{
		Addr:    ":8082",
		Handler: router,
	}
	server.ListenAndServe()
}

func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Println("hello")
}
