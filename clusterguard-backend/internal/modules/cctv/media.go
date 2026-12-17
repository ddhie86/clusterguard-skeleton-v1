// Copyright (c) 2026 ClusterGuard Contributors
// Licensed under the Apache License, Version 2.0.

package cctv

import (
	"encoding/json"
	"net/http"
	"os"
	"time"

	"clusterguard/internal/platform/httpx"
	"clusterguard/internal/platform/storage"
	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// StreamURL provides a five-minute URL because the HTML video element cannot send an Authorization header.
func StreamURL(key []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		t, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{Subject: id, ExpiresAt: jwt.NewNumericDate(time.Now().Add(5 * time.Minute))}).SignedString(key)
		if err != nil {
			http.Error(w, "server error", 500)
			return
		}
		httpx.JSON(w, 200, map[string]string{"url": "/api/v1/media/recordings/" + id + "?token=" + t})
	}
}

func Stream(db *pgxpool.Pool, key []byte, media string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var c jwt.RegisteredClaims
		_, err := jwt.ParseWithClaims(r.URL.Query().Get("token"), &c, func(*jwt.Token) (any, error) { return key, nil },
			jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
		if err != nil || c.Subject != chi.URLParam(r, "id") {
			http.Error(w, "unauthorized", 401)
			return
		}
		var rel string
		err = db.QueryRow(r.Context(), `SELECT relative_video_path FROM cctv_recordings WHERE id=$1 AND NOT is_purged`, c.Subject).Scan(&rel)
		path, perr := storage.Resolve(media, rel)
		if err != nil || perr != nil {
			http.NotFound(w, r)
			return
		}
		f, err := os.Open(path)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		http.ServeContent(w, r, "video.mp4", time.Time{}, f)
	}
}

type manifest struct {
	SpotID               int
	ImagePath, VideoPath string
	Plate                string
	RecordedAt           time.Time
	StartAt, EndAt       time.Time
}

// Manifest: Edge submits a video (VideoPath) or screenshot (ImagePath) after file replication completes.
func Manifest(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var m manifest
		err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&m)
		rel := m.ImagePath
		if rel == "" {
			rel = m.VideoPath
		}
		if _, perr := storage.Resolve(".", rel); err != nil || perr != nil {
			http.Error(w, "invalid manifest", 400)
			return
		}
		if m.VideoPath != "" {
			_, err = db.Exec(r.Context(), `INSERT INTO cctv_recordings(cctv_spot_id,relative_video_path,start_at,end_at)
				VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING`, m.SpotID, m.VideoPath, m.StartAt, m.EndAt)
		} else {
			_, err = db.Exec(r.Context(), `INSERT INTO cctv_activities(cctv_spot_id,relative_image_path,recorded_at,recognition_meta,recording_id)
				VALUES($1,$2,$3,
				COALESCE((SELECT jsonb_build_object('household_id',household_id,'label',plate_number) FROM household_vehicles WHERE plate_number=upper(replace($4,' ',''))),'{}'),
				(SELECT id FROM cctv_recordings WHERE cctv_spot_id=$1 AND $3 BETWEEN start_at AND end_at LIMIT 1))
				ON CONFLICT DO NOTHING`, m.SpotID, m.ImagePath, m.RecordedAt, m.Plate)
		}
		if err != nil {
			http.Error(w, "gagal menyimpan", 500)
			return
		}
		w.WriteHeader(204)
	}
}
