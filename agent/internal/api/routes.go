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

import "net/http"

func (s *Server) registerRoutes(mux *http.ServeMux) {

	mux.HandleFunc("GET /api/v1", s.handleRoot)

	mux.HandleFunc(
		"GET /api/v1/health",
		s.handleHealth,
	)

	mux.HandleFunc(
		"GET /api/v1/agent",
		s.handleAgent,
	)

	mux.HandleFunc(
		"GET /api/v1/metrics",
		s.handleMetrics,
	)

	mux.HandleFunc(
		"GET /api/v1/metrics/{name}",
		s.handleMetric,
	)

	mux.HandleFunc(
		"GET /api/v1/operating_systems",
		s.handleOperatingSystems,
	)

	mux.HandleFunc(
		"GET /api/v1/postgresql_versions",
		s.handlePostgreSQLVersions,
	)

	mux.HandleFunc(
		"GET /api/v1/metrics_names",
		s.handleMetricsNames,
	)

}
