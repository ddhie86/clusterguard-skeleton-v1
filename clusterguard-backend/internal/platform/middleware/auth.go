// Copyright (c) 2026 ClusterGuard Contributors
// Licensed under the Apache License, Version 2.0.

package middleware

import (
	"context"
	"crypto/subtle"
	"net/http"
	"slices"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type User struct {
	ID, Household string
	Perms         []string
}

func (u User) Can(p string) bool { return slices.Contains(u.Perms, p) }

type key struct{}

func Current(r *http.Request) User { u, _ := r.Context().Value(key{}).(User); return u }

func Auth(db *pgxpool.Pool, secret []byte) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var c jwt.RegisteredClaims
			_, err := jwt.ParseWithClaims(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "), &c,
				func(*jwt.Token) (any, error) { return secret, nil },
				jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
			u := User{ID: c.Subject}
			if err == nil {
				err = db.QueryRow(r.Context(), `SELECT COALESCE(u.household_id::text,''), array_remove(array_agg(p.code),NULL)
					FROM users u LEFT JOIN role_permissions p ON p.role_id=u.role_id WHERE u.id=$1 GROUP BY u.id`, u.ID).Scan(&u.Household, &u.Perms)
			}
			if err != nil {
				http.Error(w, "unauthorized", 401)
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), key{}, u)))
		})
	}
}

func Require(perm string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !Current(r).Can(perm) {
				http.Error(w, "forbidden", 403)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// Internal protects the Edge manifest endpoint. An empty token is always rejected.
func Internal(token string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if token == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Edge-Token")), []byte(token)) != 1 {
				http.Error(w, "unauthorized", 401)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
