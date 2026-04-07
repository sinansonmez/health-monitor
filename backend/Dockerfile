FROM node:20-alpine AS frontend-builder
WORKDIR /src/frontend
COPY frontend/package.json ./
RUN npm install
COPY frontend/ ./
RUN npm run build

FROM golang:1.22-alpine AS backend-builder
WORKDIR /src/backend
COPY backend/go.mod ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /health-monitor ./cmd/server

FROM alpine:3.20
WORKDIR /app
ENV PORT=7001
ENV STATIC_DIR=/app/frontend-dist
COPY --from=backend-builder /health-monitor /app/health-monitor
COPY --from=frontend-builder /src/frontend/dist /app/frontend-dist
EXPOSE 7001
CMD ["/app/health-monitor"]
