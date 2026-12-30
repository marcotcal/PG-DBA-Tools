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
	"crypto/subtle"
	"log"
	"net/http"
	"strings"
)

func (s *Server) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Corrigido para bater certo com registerRoutes (/api/v1/health)
		if r.URL.Path == "/api/v1/health" {
			next.ServeHTTP(w, r)
			return
		}

		// Se nenhuma API key estiver configurada no YAML, bloqueia por segurança
		if s.apiKeys == nil || len(*s.apiKeys) == 0 {
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "API keys not configured",
			})
			return
		}

		authHeader := r.Header.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			w.Header().Set("WWW-Authenticate", `Bearer realm="pgdbagent"`)
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "Unauthorized",
			})
			return
		}

		providedToken := strings.TrimPrefix(authHeader, "Bearer ")

		clientName, valid := s.validateAPIKey(providedToken)
		if !valid {
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "Invalid token",
			})
			return
		}

		// Log útil para auditar quem acedeu (prometheus, pgdbatools ou patroni)
		log.Printf("[%s] %s %s", clientName, r.Method, r.URL.Path)

		next.ServeHTTP(w, r)
	})
}

func (s *Server) validateAPIKey(providedToken string) (string, bool) {
	for _, apiKey := range *s.apiKeys {
		if apiKey.Key != "" && subtle.ConstantTimeCompare([]byte(providedToken), []byte(apiKey.Key)) == 1 {
			return apiKey.Name, true
		}
	}
	return "", false
}
