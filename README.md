# Copyright (c) 2026 ClusterGuard Contributors
# Licensed under the Apache License, Version 2.0.

# ClusterGuard Architecture Skeleton (Revision 1.1)

ClusterGuard is a React and Go skeleton for the ClusterGuard resident portal. It includes PostgreSQL-backed modules for authentication, RBAC, households, CCTV, IoT, and community features.

## Architecture Status

The project follows the revision 1.1 skeleton for modular Go services and a React SPA:

- Go API with Chi routers, JWT authentication, feature permissions, and the planned modular layered structure.
- React 18, TypeScript, Vite, TanStack Query, Zustand, and permission-driven UI components.
- PostgreSQL 16 for users, roles, households, CCTV metadata, IoT audit logs, and community data.
- Local CCTV media serving and range streaming with HTTP range support.
- CCTV and IoT background workers.
- Nginx reverse-proxy configuration.

The following items from the architecture document remain outstanding:

- Database migration tooling and a dedicated `internal/platform/database/postgres.go` setup layer.
- Refresh-token session rotation and invite-only account provisioning.
- SQLC generated repositories and monthly database partitioning.
- A full EventSource/SSE provider and end-to-end real-time UI.
- A complete screenshot/video modal and video player.
- Full street-light scheduling UI, WiFi, community, and administration features.
- Edge synchronization, face matching, production TLS, and automated tests.

## Prerequisites

- Go 1.22 or newer
- Node.js 20 or newer
- Docker with Docker Compose
- PostgreSQL 16, if running without Docker

## Quick Start

```bash
docker compose up -d

cd clusterguard-backend
go mod tidy
JWT_SECRET=$(openssl rand -hex 32) \
DATABASE_URL=postgres://cg:cg_dev@localhost:5432/clusterguard \
go run ./cmd/api

cd ../clusterguard-web
npm install
npm run dev
```

Development login:

- Email: `admin@cluster.local`
- Password: `admin123`

The gate command requires `EDGE_URL` and `EDGE_TOKEN`.

Set `RETENTION_DAYS` to enable cleanup of old media. If the database schema changed, reset the old database volume with `docker compose down -v`.

## License

This project is licensed under the Apache License, Version 2.0. See [LICENSE](./LICENSE).
