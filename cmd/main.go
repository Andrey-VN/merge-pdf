package main

import (
	"fmt"
	"net/http"

	"github.com/Andrey-VN/merge-pdf/internal/pdf"
)

func main() {
	router := http.NewServeMux()

	//handler
	router.HandleFunc("/hello", hello)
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
