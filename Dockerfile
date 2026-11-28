# Stage 1: Build React SPA static bundle
FROM node:20-alpine AS frontend-builder
WORKDIR /app/frontend
COPY anidar-frontend/package*.json ./
RUN npm ci
COPY anidar-frontend/ ./
RUN npm run build

# Stage 2: Build Go single binary
FROM golang:1.22-alpine AS backend-builder
WORKDIR /app/backend
COPY anidar-backend/go.mod anidar-backend/go.sum ./
RUN go mod download
COPY anidar-backend/ ./
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o /app/anidar-api ./cmd/api

# Stage 3: Minimal production runtime (no Node.js required)
FROM alpine:3.20
RUN adduser -D -g '' appuser
WORKDIR /app
COPY --from=backend-builder /app/anidar-api /app/anidar-api
COPY --from=backend-builder /app/backend/db /app/db
COPY --from=frontend-builder /app/frontend/dist /app/frontend
RUN chown -R appuser:appuser /app
USER appuser

EXPOSE 8080
ENV SERVER_PORT=8080
ENV FRONTEND_DIST_DIR=/app/frontend

CMD ["/app/anidar-api"]
