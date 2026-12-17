// Copyright (c) 2026 ClusterGuard Contributors
// Licensed under the Apache License, Version 2.0.

package iot

import (
	"encoding/json"
	"net/http"

	"clusterguard/internal/platform/edgeclient"
	"clusterguard/internal/platform/httpx"
	"clusterguard/internal/platform/middleware"
	"clusterguard/internal/platform/sse"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Routes(r chi.Router, db *pgxpool.Pool, edge edgeclient.Client, b *sse.Broker) {
	r.Use(middleware.Require("iot:control"))
	r.Put("/devices/{id}/schedule", func(w http.ResponseWriter, req *http.Request) {
		var in struct{ On, Off string }
		if json.NewDecoder(http.MaxBytesReader(w, req.Body, 1024)).Decode(&in) != nil {
			http.Error(w, "bad request", 400)
			return
		}
		tag, err := db.Exec(req.Context(), `INSERT INTO iot_schedules(iot_device_id,on_time,off_time)
			SELECT id,$2::time,$3::time FROM iot_devices WHERE id=$1 AND category='STREET_LIGHT'
			ON CONFLICT (iot_device_id) DO UPDATE SET on_time=EXCLUDED.on_time, off_time=EXCLUDED.off_time`, chi.URLParam(req, "id"), in.On, in.Off)
		if err != nil || tag.RowsAffected() == 0 {
			http.Error(w, "invalid schedule", 400)
			return
		}
		w.WriteHeader(204)
	})
	r.Post("/devices/{id}/command", func(w http.ResponseWriter, req *http.Request) {
		var in struct{ Command string }
		id := chi.URLParam(req, "id")
		if json.NewDecoder(http.MaxBytesReader(w, req.Body, 1024)).Decode(&in) != nil || (in.Command != "OPEN" && in.Command != "CLOSE") {
			http.Error(w, "bad request", 400)
			return
		}
		var logID int64
		// Record the attempt before forwarding it so every attempt is audited.
		if db.QueryRow(req.Context(), `INSERT INTO iot_command_logs(iot_device_id,user_id,command)
			SELECT id,$2,$3 FROM iot_devices WHERE id=$1 AND category='GATE' RETURNING id`, id, middleware.Current(req).ID, in.Command).Scan(&logID) != nil {
			http.Error(w, "gagal mencatat perintah", 400)
			return
		}
		status, code := "SUCCESS", 200
		if edge.Send(req.Context(), id, in.Command) != nil {
			status, code = "FAILED", 502
		}
		if _, err := db.Exec(req.Context(), `UPDATE iot_command_logs SET status=$2 WHERE id=$1`, logID, status); err != nil {
			http.Error(w, "server error", 500)
			return
		}
		if code == 200 {
			b.Publish(in.Command)
		}
		httpx.JSON(w, code, map[string]string{"status": status})
	})
}
