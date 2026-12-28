# syntax=docker/dockerfile:1

# --- Frontend: standalone esbuild + Tailwind CSS v4 (no npm / package.json) ---
FROM debian:bookworm-slim AS frontend
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl make tar \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /src
COPY Makefile ./
COPY frontend ./frontend
RUN make frontend

# --- Go server ---
FROM golang:1.22-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /src/frontend/dist ./frontend/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=0.1.0" -o /out/amm-server ./cmd/server

# --- Runtime ---
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/amm-server /app/amm-server
ENV PORT=8780
ENV SQLITE_PATH=/data/amm.db
ENV DB_DRIVER=sqlite
EXPOSE 8780
USER nonroot
ENTRYPOINT ["/app/amm-server"]
