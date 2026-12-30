/***************************************************************************
 *  PGDBATOOLS AGENT
 *
 *  START  : 2026-08-06
 *  AUTHOR : Marco Túlio Castro
 ***************************************************************************/
/***************************************************************************
 *                                                                         *
 *   This program is free software; you can redistribute it and/or modify  *
 *   it under the terms of the GNU General Public License as published by  *
 *   the Free Software Foundation; either version 3 of the License, or     *
 *   (at your option) any later version.                                   *
 *                                                                         *
 ***************************************************************************/

package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"pgdbagent/internal/api"
	"pgdbagent/internal/config"
	"pgdbagent/internal/db"
	"pgdbagent/internal/loader"
	"pgdbagent/internal/scheduler"
	"syscall"
	"time"
)

func main() {

	configPath := flag.String("config", "config.yaml", "Configuration File")
	flag.Parse()

	ctx := context.Background()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatal(err)
	}

	if err := cfg.Validate(); err != nil {
		log.Fatal(err)
	}

	if cfg.Agent.LogFile != "" {
		logFile, err := os.OpenFile(cfg.Agent.LogFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0640)
		if err != nil {
			log.Fatalf("Erro ao abrir ficheiro de log: %v", err)
		}
		defer logFile.Close()

		// Redireciona todos os log.Printf / log.Println do programa (incluindo do middleware) para o ficheiro
		log.SetOutput(logFile)
	}

	databases, err := db.Connect(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}

	for _, database := range databases.Databases {
		fmt.Printf("Opening database: %s \n", database.Config.Name)
	}

	metrics, err := loader.Load(cfg)
	if err != nil {
		log.Fatal(err)
	}

	// Operating system signal cancellable context
	ctx, stop := signal.NotifyContext(
		ctx,
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// Create server API
	apiServer := api.NewServer(
		"127.0.0.1",
		19287,
		metrics,
		&cfg.Instances,
		&cfg.Server.APIKeys,
	)

	// Start scheduler
	go scheduler.Start(ctx, cfg)

	// Wait for terminate request
	go func() {
		<-ctx.Done()
		log.Println("Shutdown requested...")

		// Finish API with 10 seconds timeout
		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := apiServer.Stop(shutdownCtx); err != nil {
			log.Printf("API shutdown error: %v", err)
		}
	}()

	// Start API (blocking)
	if err := apiServer.Start(); err != nil {
		log.Fatal(err)
	}

	log.Println("Agent stopped.")
}
