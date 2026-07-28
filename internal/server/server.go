package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type Serv struct {
	Lgr log.Logger
	Srvr http.Server
}

func CreateServ(lgr *log.Logger) *http.Server {
	mux := http.NewServeMux()

	mux.HandleFunc("/", handlers.HTMLHandle)
	mux.HandleFunc("/upload", handlers.UploadHandle)

	myServ := http.Server{
		Addr: ":8080",
		Handler: mux,
		ErrorLog: lgr,
		ReadTimeout: 5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout: 15 * time.Second,
	}

	return &myServ
}