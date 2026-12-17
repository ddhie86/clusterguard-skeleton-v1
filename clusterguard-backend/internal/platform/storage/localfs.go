// Copyright (c) 2026 ClusterGuard Contributors
// Licensed under the Apache License, Version 2.0.

package storage

import (
	"errors"
	"path/filepath"
)

func Resolve(base, rel string) (string, error) {
	if !filepath.IsLocal(rel) {
		return "", errors.New("invalid path")
	}
	return filepath.Join(base, rel), nil
}
