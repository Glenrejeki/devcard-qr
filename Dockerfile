# ==========================================
# Stage 1: Build React + Vite Frontend
# ==========================================
FROM node:22-alpine AS frontend-builder

WORKDIR /app/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci

COPY frontend/ ./
RUN npm run build

# ==========================================
# Stage 2: Build Go Backend Binary (Pure-Go SQLite)
# ==========================================
FROM golang:1.26-alpine AS backend-builder

WORKDIR /app/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download

COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/devcard-server ./cmd/server

# ==========================================
# Stage 3: Minimal Production Runtime
# ==========================================
FROM alpine:3.21

RUN apk add --no-cache ca-certificates \
    && addgroup -S appgroup \
    && adduser -S appuser -G appgroup

WORKDIR /app

COPY --from=backend-builder /out/devcard-server /app/devcard-server
COPY --from=frontend-builder /app/frontend/dist /app/static

RUN mkdir -p /app/data \
    && chown -R appuser:appgroup /app \
    && chmod 755 /app/data

ENV PORT=8080 \
    STATIC_DIR=/app/static \
    DB_PATH=/app/data/devcard.db \
    APP_VERSION=1.0.0

VOLUME ["/app/data"]

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8080/api/health || exit 1

USER appuser
ENTRYPOINT ["/app/devcard-server"]
