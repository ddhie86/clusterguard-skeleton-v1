// Copyright (c) 2026 ClusterGuard Contributors
// Licensed under the Apache License, Version 2.0.

package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"clusterguard/internal/modules/auth"
	"clusterguard/internal/modules/cctv"
	"clusterguard/internal/modules/community"
	"clusterguard/internal/modules/household"
	"clusterguard/internal/modules/iot"
	"clusterguard/internal/modules/rbac"
	"clusterguard/internal/platform/config"
	"clusterguard/internal/platform/edgeclient"
	"clusterguard/internal/platform/httpx"
	mw "clusterguard/internal/platform/middleware"
	"clusterguard/internal/platform/sse"
	"clusterguard/internal/platform/storage"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	c := config.Load()
	if len(c.Secret) < 32 {
		log.Fatal("JWT_SECRET must contain at least 32 characters")
	}
	db, err := pgxpool.New(context.Background(), c.DSN)
	if err != nil {
		log.Fatal(err)
	}
	broker := sse.New()
	edge := edgeclient.Client{URL: c.EdgeURL, Token: c.EdgeToken}
	mediaKey := []byte("media:" + c.Secret)
	go iot.Scheduler(db, edge)
	// Retention removes old files, so it is enabled only when configured.
	if days, _ := strconv.Atoi(os.Getenv("RETENTION_DAYS")); days > 0 {
		go storage.Retention(db, c.MediaDir, days)
	}
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.Logger, middleware.Recoverer)
	r.With(middleware.Throttle(5)).Post("/api/v1/auth/login", auth.Login(db, []byte(c.Secret)))
	r.With(mw.Internal(c.EdgeToken)).Post("/internal/v1/media/manifest", cctv.Manifest(db))
	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/media/recordings/{id}", cctv.Stream(db, mediaKey, c.MediaDir))
		r.Group(func(r chi.Router) {
			r.Use(mw.Auth(db, []byte(c.Secret)))
			r.Get("/events", broker.ServeHTTP)
			r.Get("/me", func(w http.ResponseWriter, req *http.Request) { httpx.JSON(w, 200, mw.Current(req)) })
			r.With(mw.Require("cctv:view")).Get("/recordings/{id}/url", cctv.StreamURL(mediaKey))
			r.Route("/cctv", func(r chi.Router) { cctv.Routes(r, db, c.MediaDir) })
			r.Route("/iot", func(r chi.Router) { iot.Routes(r, db, edge, broker) })
			r.Route("/rbac", func(r chi.Router) { rbac.Routes(r, db) })
			r.Route("/household", func(r chi.Router) { household.Routes(r, db) })
			r.Route("/community", func(r chi.Router) { community.Routes(r, db) })
		})
	})
	s := &http.Server{Addr: ":8080", Handler: r, ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(s.ListenAndServe())
}
