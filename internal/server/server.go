package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

func New() *http.Server {
	rout := http.NewServeMux()
	rout.HandleFunc("/", handlers.RootHandler)
	rout.HandleFunc("/upload", handlers.UploadHandler)

	return &http.Server{
		Addr:         ":8080",
		Handler:      rout,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
		ErrorLog:     log.Default(),
	}
}
