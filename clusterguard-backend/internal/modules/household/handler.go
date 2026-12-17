// Copyright (c) 2026 ClusterGuard Contributors
// Licensed under the Apache License, Version 2.0.

package household

import (
	"encoding/json"
	"net/http"
	"strings"

	"clusterguard/internal/platform/httpx"
	"clusterguard/internal/platform/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// All operations are limited to the household owned by the authenticated user.
func Routes(r chi.Router, db *pgxpool.Pool) {
	r.Use(middleware.Require("household:self_manage"))
	for path, q := range map[string][2]string{
		"/members": {"household_members", "full_name"},
		"/vehicles": {"household_vehicles", "plate_number"},
	} {
		table, col := q[0], q[1] // Constants are allowlisted and safe to embed in SQL.
		r.Get(path, func(w http.ResponseWriter, req *http.Request) {
			var out json.RawMessage
			err := db.QueryRow(req.Context(), "SELECT COALESCE(json_agg(json_build_object('id',id,'name',"+col+")),'[]') FROM "+table+" WHERE household_id::text=$1", middleware.Current(req).Household).Scan(&out)
			if err != nil {
				http.Error(w, "server error", 500)
				return
			}
			httpx.JSON(w, 200, out)
		})
		r.Post(path, func(w http.ResponseWriter, req *http.Request) {
			var in struct{ Name string }
			hh := middleware.Current(req).Household
			err := json.NewDecoder(http.MaxBytesReader(w, req.Body, 1024)).Decode(&in)
			name := strings.TrimSpace(in.Name)
			if table == "household_vehicles" {
				name = strings.ToUpper(strings.ReplaceAll(name, " ", ""))
			}
			if err != nil || name == "" || hh == "" {
				http.Error(w, "invalid data", 400)
				return
			}
			if _, err := db.Exec(req.Context(), "INSERT INTO "+table+"(household_id,"+col+") VALUES($1,$2)", hh, name); err != nil {
				http.Error(w, "gagal menyimpan (mungkin sudah terdaftar)", 409)
				return
			}
			httpx.JSON(w, 201, map[string]string{"name": name})
		})
	}
}
