package main

import (
	"flag"
	"fmt"

	"edades/server/internal/version"
)

func main() {
	showVersion := flag.Bool("version", false, "mostrar la versión")
	flag.Parse()
	if *showVersion {
		fmt.Println(version.String())
	}
}
