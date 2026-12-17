// Copyright (c) 2026 ClusterGuard Contributors
// Licensed under the Apache License, Version 2.0.

package storage

import (
	"context"
	"errors"
	"io/fs"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var WIB = time.FixedZone("WIB", 7*3600)

// Retention runs every day at 02:00 WIB.
func Retention(db *pgxpool.Pool, media string, days int) {
	for {
		now := time.Now().In(WIB)
		next := time.Date(now.Year(), now.Month(), now.Day(), 2, 0, 0, 0, WIB)
		if !next.After(now) {
			next = next.AddDate(0, 0, 1)
		}
		time.Sleep(time.Until(next))
		for _, t := range [][3]string{{"cctv_activities", "relative_image_path", "recorded_at"}, {"cctv_recordings", "relative_video_path", "end_at"}} {
			ctx := context.Background()
			rows, err := db.Query(ctx, "SELECT id,"+t[1]+" FROM "+t[0]+" WHERE NOT is_purged AND "+t[2]+" < now() - make_interval(days => $1)", days)
			if err != nil {
				log.Print(err)
				continue
			}
			var ids []int64
			for rows.Next() {
				var id int64
				var rel string
				if rows.Scan(&id, &rel) != nil {
					continue
				}
				if p, err := Resolve(media, rel); err == nil {
					if err := os.Remove(p); err == nil || errors.Is(err, fs.ErrNotExist) {
						ids = append(ids, id)
					}
				}
			}
			rows.Close()
			if _, err := db.Exec(ctx, "UPDATE "+t[0]+" SET is_purged=true WHERE id=ANY($1)", ids); err != nil {
				log.Print(err)
			}
		}
	}
}
