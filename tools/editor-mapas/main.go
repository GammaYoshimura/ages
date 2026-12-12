package main

import (
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	directory := flag.String("directorio", filepath.Join("data", "mapas"), "directorio de mapas del proyecto")
	address := flag.String("addr", "127.0.0.1:8091", "dirección local del editor")
	flag.Parse()
	if err := run(*directory, *address); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(directory, address string) error {
	if err := validateLocalAddress(address); err != nil {
		return err
	}
	handler, err := newMapHandler(directory)
	if err != nil {
		return err
	}
	return http.ListenAndServe(address, handler)
}

func validateLocalAddress(address string) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("dirección del editor no válida: %w", err)
	}
	if strings.EqualFold(host, "localhost") {
		return nil
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return fmt.Errorf("el editor solo puede escuchar en una dirección loopback")
	}
	return nil
}
