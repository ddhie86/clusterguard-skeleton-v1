// Copyright (c) 2026 ClusterGuard Contributors
// Licensed under the Apache License, Version 2.0.

package community

import (
	"encoding/json"
	"net/http"

	"clusterguard/internal/platform/httpx"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Routes(r chi.Router, db *pgxpool.Pool) {
	list := func(query string) http.HandlerFunc {
		return func(w http.ResponseWriter, req *http.Request) {
			var out json.RawMessage
			if db.QueryRow(req.Context(), query).Scan(&out) != nil {
				http.Error(w, "server error", 500)
				return
			}
			httpx.JSON(w, 200, out)
		}
	}
	r.Get("/wifi", list(`SELECT COALESCE(json_agg(t),'[]') FROM (SELECT ssid, is_active FROM wifi_access_configs) t`))
	r.Get("/announcements", list(`SELECT COALESCE(json_agg(t),'[]') FROM (SELECT title, published_at FROM announcements WHERE published_at<=now() ORDER BY published_at DESC LIMIT 20) t`))
}
