// Copyright (c) 2026 ClusterGuard Contributors
// Licensed under the Apache License, Version 2.0.

package config

import "os"

type Config struct{ DSN, Secret, MediaDir, EdgeURL, EdgeToken string }

func Load() Config {
	c := Config{os.Getenv("DATABASE_URL"), os.Getenv("JWT_SECRET"), os.Getenv("MEDIA_ROOT_DIR"), os.Getenv("EDGE_URL"), os.Getenv("EDGE_TOKEN")}
	if c.MediaDir == "" {
		c.MediaDir = "./media"
	}
	return c
}
