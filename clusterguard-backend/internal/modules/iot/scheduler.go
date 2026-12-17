// Copyright (c) 2026 ClusterGuard Contributors
// Licensed under the Apache License, Version 2.0.

package iot

import (
	"context"
	"log"
	"time"

	"clusterguard/internal/platform/edgeclient"
	"clusterguard/internal/platform/storage"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Scheduler sends street-light ON/OFF commands according to the WIB schedule and checks it every minute.
func Scheduler(db *pgxpool.Pool, edge edgeclient.Client) {
	for {
		time.Sleep(time.Until(time.Now().Truncate(time.Minute).Add(time.Minute)))
		ctx := context.Background()
		rows, err := db.Query(ctx, `SELECT s.iot_device_id, CASE WHEN to_char(s.on_time,'HH24:MI')=$1 THEN 'ON' ELSE 'OFF' END
			FROM iot_schedules s JOIN iot_devices d ON d.id=s.iot_device_id
			WHERE d.category='STREET_LIGHT' AND $1 IN (to_char(s.on_time,'HH24:MI'), to_char(s.off_time,'HH24:MI'))`, time.Now().In(storage.WIB).Format("15:04"))
		if err != nil {
			log.Print(err)
			continue
		}
		type job struct{ ID, Cmd string }
		jobs, err := pgx.CollectRows(rows, pgx.RowToStructByPos[job])
		if err != nil {
			log.Print(err)
			continue
		}
		for _, j := range jobs {
			status := "SUCCESS"
			if edge.Send(ctx, j.ID, j.Cmd) != nil {
				status = "FAILED"
			}
			if _, err := db.Exec(ctx, `INSERT INTO iot_command_logs(iot_device_id,command,status) VALUES($1,$2,$3)`, j.ID, j.Cmd, status); err != nil {
				log.Print(err)
			}
		}
	}
}
