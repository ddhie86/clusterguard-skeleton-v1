// Copyright (c) 2026 ClusterGuard Contributors
// Licensed under the Apache License, Version 2.0.

package auth

import (
	"encoding/json"
	"net/http"
	"time"

	"clusterguard/internal/platform/httpx"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Login(db *pgxpool.Pool, secret []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Email, Password string }
		var id string
		var perms []string
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in) != nil ||
			db.QueryRow(r.Context(), `SELECT u.id::text, array_remove(array_agg(p.code),NULL) FROM users u
				LEFT JOIN role_permissions p ON p.role_id=u.role_id
				WHERE u.email=$1 AND u.password_hash=crypt($2,u.password_hash) GROUP BY u.id`, in.Email, in.Password).Scan(&id, &perms) != nil {
			http.Error(w, "email atau kata sandi salah", 401)
			return
		}
		t, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{Subject: id, ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute))}).SignedString(secret)
		if err != nil {
			http.Error(w, "server error", 500)
			return
		}
		httpx.JSON(w, 200, map[string]any{"token": t, "permissions": perms})
	}
}
