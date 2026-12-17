// Copyright (c) 2026 ClusterGuard Contributors
// Licensed under the Apache License, Version 2.0.

package cctv

import (
	"context"

	"clusterguard/internal/platform/middleware"
)

type Service struct{ Repo Repository }

// List hides other households unless the caller has household:manage permission.
func (s Service) List(ctx context.Context, u middleware.User) ([]Activity, error) {
	list, err := s.Repo.List(ctx)
	for i := range list {
		a := &list[i]
		if a.HouseholdID == "" {
			a.Label = "Tidak Dikenal"
		} else if a.HouseholdID != u.Household && !u.Can("household:manage") {
			a.Label = "Warga terdaftar"
		}
	}
	return list, err
}
