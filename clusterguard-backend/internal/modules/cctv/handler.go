// Copyright (c) 2026 ClusterGuard Contributors
// Licensed under the Apache License, Version 2.0.

package cctv

import (
	"net/http"
	"strconv"

	"clusterguard/internal/platform/httpx"
	"clusterguard/internal/platform/middleware"
	"clusterguard/internal/platform/storage"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Routes(r chi.Router, db *pgxpool.Pool, media string) {
	s := Service{Repository{db}}
	r.Use(middleware.Require("cctv:view"))
	r.Get("/activities", func(w http.ResponseWriter, req *http.Request) {
		list, err := s.List(req.Context(), middleware.Current(req))
		if err != nil {
			http.Error(w, "server error", 500)
			return
		}
		httpx.JSON(w, 200, list)
	})
	r.Get("/activities/{id}/screenshot", func(w http.ResponseWriter, req *http.Request) {
		id, err := strconv.ParseInt(chi.URLParam(req, "id"), 10, 64)
		if err != nil {
			http.NotFound(w, req)
			return
		}
		rel, err := s.Repo.ImagePath(req.Context(), id)
		path, perr := storage.Resolve(media, rel)
		if err != nil || perr != nil {
			http.NotFound(w, req)
			return
		}
		http.ServeFile(w, req, path)
	})
}
