package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	myLog := log.New(os.Stdout, "LOGS:", log.LstdFlags)

	serv := server.CreateServ(myLog)

	err := serv.ListenAndServe()
	if err != nil {
		myLog.Fatal(err)
	}
}
