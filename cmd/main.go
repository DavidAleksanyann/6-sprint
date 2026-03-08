package main

import (
	"log"
	"net/http"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	srv := server.New()

	log.Println("Запускаем сервер на :8080")
	switch err := srv.ListenAndServe(); {
	case err != http.ErrServerClosed && err != nil:
		log.Fatalf("Ошибка при запуске сервера: %v", err)
	}
}
