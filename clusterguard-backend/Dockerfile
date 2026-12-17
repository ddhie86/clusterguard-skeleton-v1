# Copyright (c) 2026 ClusterGuard Contributors
# Licensed under the Apache License, Version 2.0.

FROM golang:1.22 AS build
WORKDIR /src
COPY . .
RUN go mod tidy && CGO_ENABLED=0 go build -o /api ./cmd/api
FROM gcr.io/distroless/static
COPY --from=build /api /api
ENTRYPOINT ["/api"]
