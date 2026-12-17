// Copyright (c) 2026 ClusterGuard Contributors
// Licensed under the Apache License, Version 2.0.

package rbac

import (
	"encoding/json"
	"net/http"

	"clusterguard/internal/platform/httpx"
	"clusterguard/internal/platform/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Routes(r chi.Router, db *pgxpool.Pool) {
	r.Use(middleware.Require("rbac:manage"))
	r.Get("/roles", func(w http.ResponseWriter, req *http.Request) {
		var out json.RawMessage
		if db.QueryRow(req.Context(), `SELECT COALESCE(json_agg(t),'[]') FROM (SELECT r.id, r.name, array_remove(array_agg(p.code),NULL) AS permissions
			FROM roles r LEFT JOIN role_permissions p ON p.role_id=r.id GROUP BY r.id ORDER BY r.id) t`).Scan(&out) != nil {
			http.Error(w, "server error", 500)
			return
		}
		httpx.JSON(w, 200, out)
	})
	r.Post("/roles", func(w http.ResponseWriter, req *http.Request) {
		var in struct {
			Name        string
			Permissions []string
		}
		if json.NewDecoder(http.MaxBytesReader(w, req.Body, 4096)).Decode(&in) != nil || in.Name == "" {
			http.Error(w, "invalid data", 400)
			return
		}
		// Use one statement to keep the update atomic.
		if _, err := db.Exec(req.Context(), `WITH n AS (INSERT INTO roles(name) VALUES($1) RETURNING id)
			INSERT INTO role_permissions SELECT n.id, c FROM n, unnest($2::text[]) c`, in.Name, in.Permissions); err != nil {
			http.Error(w, "gagal membuat role", 409)
			return
		}
		w.WriteHeader(201)
	})
}
