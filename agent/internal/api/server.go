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

package api

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"pgdbagent/internal/config"
	"pgdbagent/internal/models"
)

type Server struct {
	httpServer *http.Server
	metrics    *[]models.Metrics
	instances  *[]config.InstanceConfig
	apiKeys    *[]config.APIKeyConfig
}

func NewServer(
	host string,
	port int,
	metrics *[]models.Metrics,
	instances *[]config.InstanceConfig,
	apiKeys *[]config.APIKeyConfig,
) *Server {

	server := &Server{
		metrics:   metrics,
		instances: instances,
		apiKeys:   apiKeys,
	}

	mux := http.NewServeMux()

	server.registerRoutes(mux)

	server.httpServer = &http.Server{
		Addr:              fmt.Sprintf("%s:%d", host, port),
		Handler:           server.authMiddleware(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	return server
}

func (s *Server) Start() error {

	log.Printf(
		"Starting API server on %s",
		s.httpServer.Addr,
	)

	err := s.httpServer.ListenAndServe()

	if err != nil && err != http.ErrServerClosed {
		return err
	}

	return nil
}

func (s *Server) Stop(ctx context.Context) error {
	fmt.Println("Stopping http server...")
	return s.httpServer.Shutdown(ctx)
}
