package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/wyw14/cry-133/internal/api"
	"github.com/wyw14/cry-133/internal/service"
)

func main() {
	address := flag.String("addr", "127.0.0.1:21233", "listen address")
	dataDir := flag.String("data", "runtime", "runtime data directory")
	flag.Parse()
	if err := run(*address, *dataDir); err != nil {
		log.Fatal(err)
	}
}

func run(address, dataDir string) error {
	if address == "" || dataDir == "" {
		return fmt.Errorf("address and data directory are required")
	}
	runtime, err := service.New(service.DefaultConfig(dataDir))
	if err != nil {
		return err
	}
	serverAPI, err := api.NewServer(runtime)
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	server := &http.Server{
		Handler:           serverAPI.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	serveError := make(chan error, 1)
	go func() {
		err := server.Serve(listener)
		if err == http.ErrServerClosed {
			err = nil
		}
		serveError <- err
	}()
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	select {
	case err := <-serveError:
		return err
	case <-signals:
	}
	shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownContext); err != nil {
		return err
	}
	return runtime.Shutdown(shutdownContext)
}
