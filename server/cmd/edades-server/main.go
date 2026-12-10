package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"

	"edades/server/internal/httpapi"
	"edades/server/internal/version"
)

func main() {
	showVersion := flag.Bool("version", false, "mostrar la versión")
	flag.Parse()
	if *showVersion {
		fmt.Println(version.String())
		return
	}
	log.Fatal(http.ListenAndServe(":8080", httpapi.Handler()))
}
