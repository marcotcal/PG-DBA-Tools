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
	"encoding/json"
	"net/http"
)

func (s *Server) handleRoot(
	w http.ResponseWriter,
	r *http.Request,
) {

	response := map[string]string{
		"name":    "pgdbagent",
		"version": "0.1.0",
		"api":     "v1",
	}

	writeJSON(w, http.StatusOK, response)
}

func (s *Server) handleHealth(
	w http.ResponseWriter,
	r *http.Request,
) {

	response := map[string]string{
		"status": "ok",
	}

	writeJSON(w, http.StatusOK, response)
}

func (s *Server) handleAgent(
	w http.ResponseWriter,
	r *http.Request,
) {

	response := map[string]string{
		"name":    "pgdbagent",
		"version": "0.1.0",
	}

	writeJSON(w, http.StatusOK, response)
}

func (s *Server) handleMetrics(
	w http.ResponseWriter,
	r *http.Request,
) {

	writeJSON(w, http.StatusOK, s.metrics)
}

func (s *Server) handleMetricsNames(w http.ResponseWriter, r *http.Request) {
	response := MetricsNames{
		Queries:  []QueryInfo{},
		Commands: []CommandInfo{},
	}

	for _, metric := range *s.metrics {

		for _, query := range metric.Queries {
			response.Queries = append(response.Queries, QueryInfo{
				Name:        query.Name,
				Description: query.Description,
			})
		}

		for _, command := range metric.Commands {
			response.Commands = append(response.Commands, CommandInfo{
				Name:            command.Name,
				Description:     command.Description,
				OperatingSystem: command.OperatingSystem,
			})
		}
	}

	writeJSON(w, http.StatusOK, response)
}

func (s *Server) handleOperatingSystems(w http.ResponseWriter, r *http.Request) {
	response := OperatingSystems{
		OSNames: []string{},
	}

	osNames := make(map[string]struct{})

	for _, metric := range *s.metrics {

		for _, command := range metric.Commands {

			osName := command.OperatingSystem

			if _, exists := osNames[osName]; exists {
				continue
			}

			osNames[osName] = struct{}{}

			response.OSNames = append(response.OSNames, osName)
		}
	}

	writeJSON(w, http.StatusOK, response)
}

func (s *Server) handlePostgreSQLVersions(w http.ResponseWriter, r *http.Request) {
	response := PostgreSQLVersions{
		VersionsActive:   []int{},
		VersionsInactive: []int{},
	}

	versions_active := make(map[int]struct{})
	versions_inactive := make(map[int]struct{})

	for _, instance := range *s.instances {

		if instance.Active {

			var version = instance.Version

			if _, exists := versions_active[version]; exists {
				continue
			}

			versions_active[version] = struct{}{}

			response.VersionsActive = append(response.VersionsActive, version)

		} else {

			var version = instance.Version

			if _, exists := versions_inactive[version]; exists {
				continue
			}

			versions_inactive[version] = struct{}{}

			response.VersionsInactive = append(response.VersionsInactive, version)

		}
	}
	writeJSON(w, http.StatusOK, response)
}

func (s *Server) handleMetric(
	w http.ResponseWriter,
	r *http.Request,
) {

	name := r.PathValue("name")

	for _, group := range *s.metrics {

		for _, query := range group.Queries {
			if query.Name == name {
				writeJSON(w, http.StatusOK, query)
				return
			}
		}

		for _, command := range group.Commands {

			if command.Name == name {
				writeJSON(w, http.StatusOK, command)
				return
			}
		}
	}

	http.NotFound(w, r)
}

func writeJSON(
	w http.ResponseWriter,
	status int,
	data interface{},
) {

	w.Header().Set(
		"Content-Type",
		"application/json; charset=utf-8",
	)

	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		return
	}
}
