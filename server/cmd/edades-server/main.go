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
	log.Fatal(http.ListenAndServe(configuration.Address, httpapi.Handler()))
}
