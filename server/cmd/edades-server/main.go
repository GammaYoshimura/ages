package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"runtime"

	"edades/server/internal/config"
	"edades/server/internal/httpapi"
	"edades/server/internal/version"
)

func main() {
	configuration, err := config.Load(os.Args[1:], os.LookupEnv)
	if err != nil {
		log.Fatal(err)
	}
	if configuration.ShowVersion {
		fmt.Println(version.String())
		return
	}
	runtime.GOMAXPROCS(configuration.MaxProcs)
	handler, closeHandler, err := httpapi.NewHandler()
	if err != nil {
		log.Fatal(err)
	}
	if err := http.ListenAndServe(configuration.Address, handler); err != nil {
		closeHandler()
		log.Fatal(err)
	}
}
