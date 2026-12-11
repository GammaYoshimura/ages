package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"edades/core/data"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, output, warnings io.Writer) int {
	flags := flag.NewFlagSet("validador-datos", flag.ContinueOnError)
	flags.SetOutput(warnings)
	directory := flags.String("directorio", "data", "ruta a los catálogos y su subdirectorio schemas")
	release := flags.Bool("release", false, "exigir que todos los catálogos estén completos")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		flags.Usage()
		return 2
	}

	load := data.Load
	if *release {
		load = data.LoadRelease
	}
	definitions, err := load(os.DirFS(*directory))
	if err != nil {
		_, _ = fmt.Fprintln(warnings, err)
		return 1
	}
	mapCount, err := data.ValidateMaps(os.DirFS(*directory), definitions)
	if err != nil {
		_, _ = fmt.Fprintln(warnings, err)
		return 1
	}
	for _, path := range definitions.Pending {
		if _, err := fmt.Fprintf(warnings, "Dato pendiente en %s\n", path); err != nil {
			return 1
		}
	}
	if _, err := fmt.Fprintf(output, "%d catálogos validados, %d mapas validados, %d avisos.\n", len(definitions.Complete), mapCount, len(definitions.Pending)); err != nil {
		return 1
	}
	return 0
}
