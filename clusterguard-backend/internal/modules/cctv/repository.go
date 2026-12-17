// Copyright (c) 2026 ClusterGuard Contributors
// Licensed under the Apache License, Version 2.0.

package cctv

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Activity struct {
	ID          int64     `json:"id"`
	Spot        string    `json:"spot"`
	HouseholdID string    `json:"-"`
	Label       string    `json:"label"`
	RecordedAt  time.Time `json:"recordedAt"`
}

type Repository struct{ DB *pgxpool.Pool }

func (r Repository) List(ctx context.Context) ([]Activity, error) {
	rows, err := r.DB.Query(ctx, `SELECT a.id, s.name, COALESCE(a.recognition_meta->>'household_id',''),
		COALESCE(a.recognition_meta->>'label',''), a.recorded_at
		FROM cctv_activities a JOIN cctv_spots s ON s.id=a.cctv_spot_id
		WHERE NOT a.is_purged ORDER BY a.recorded_at DESC LIMIT 30`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Activity])
}

func (r Repository) ImagePath(ctx context.Context, id int64) (p string, err error) {
	err = r.DB.QueryRow(ctx, `SELECT relative_image_path FROM cctv_activities WHERE id=$1 AND NOT is_purged`, id).Scan(&p)
	return
}
