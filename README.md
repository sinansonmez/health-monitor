# Health Monitor

Health Monitor is a local calorie, activity, and weight tracking app built with Go, PostgreSQL, React, Tailwind, and Vite. It is designed for one user and focuses on a simple workflow: save a profile, log intake and activity, record weigh-ins, and compare expected weight trend against actual measurements.

Current release: `0.2.0` (2026-04-07)

## Features

- Single-user profile with maintenance calorie estimation
- Daily intake logging by meal
- Daily intake editing directly from the daily `Daily Intake` card
- Exercise logging with calorie estimation
- Exercise editing and deletion directly from the daily `Exercises` card
- Step-based `daily_walking` activity support
- Morning weigh-in editing directly from the `Morning Weigh-In` card
- Expected vs actual weight trend chart
- Weekly report table with CSV export
- Full CSV export for profile, intake, exercise, and weigh-in data
- Monthly trends report with 3-month and 6-month views

## How the app calculates things

- `Maintenance calories` are estimated from your profile using BMR multiplied by your baseline activity level.
- `Burn` in the report is `maintenance + logged exercise`.
- `Status` is shown as `Deficit ... kcal` or `Surplus ... kcal`.
- `Expected` weight is a rolling trend derived from calorie balance.
- `Actual` weight is the weigh-in you logged for that date.

Important:

- If you log daily walking separately, use a lower baseline activity level to avoid double-counting your normal activity.
- If you weigh in every day, `Expected` and `Actual` are now kept separate so drift remains visible.

## Stack

- Backend: Go 1.22, pgx, PostgreSQL
- Frontend: React 18, TypeScript, Vite, Tailwind CSS 4
- Local orchestration: Docker Compose

## Project layout

```text
backend/
  cmd/server/              Go entrypoint
  internal/api/            HTTP handlers and JSON contracts
  internal/config/         Environment-based config loading
  internal/database/       SQL migrations and migration runner
  internal/domain/         Shared domain models
  internal/service/        Calorie, trend, and validation logic
  internal/store/          PostgreSQL persistence layer
frontend/
  src/                     React app
  public/                  Static assets
  dist/                    Production build output
docker-compose.yml         Local dev stack
```

## Local development

### With Docker Compose

Start the full stack:

```bash
docker compose up
```

Default endpoints:

- Frontend: `http://localhost:7000`
- Backend API: `http://localhost:7001`
- PostgreSQL: `localhost:5432`

If you want to expose the app on another host or LAN IP, set `APP_HOST` before starting Compose.
If the frontend is loaded from a non-default origin such as `http://192.168.1.59:7000`, also set `CORS_ORIGIN` to that exact frontend origin so browser requests to the backend are allowed.

### Without Docker

Start PostgreSQL separately, then run the backend:

```bash
cd backend
go mod download
go run ./cmd/server
```

In a second shell, run the frontend:

```bash
cd frontend
npm install
npm run dev
```

Default local URLs without Docker:

- Frontend: `http://localhost:7000`
- Backend: `http://localhost:7001`

## Configuration

Backend environment variables:

- `PORT`: backend port, default `7001`
- `DATABASE_URL`: PostgreSQL connection string
- `STATIC_DIR`: built frontend directory, default `../frontend/dist`
- `CORS_ORIGIN`: allowed frontend origin, default `http://localhost:7000`

Example for a LAN frontend:

```bash
export CORS_ORIGIN=http://192.168.1.59:7000
```

Docker Compose defaults:

- Database name: `health_monitor`
- Database user: `app`
- Database password: `change_me_for_real_use`

These defaults are for local development only. Override them before deploying anywhere shared.

## Frontend commands

```bash
cd frontend
npm run dev
npm run build
npm run preview
npm test
```

## Backend commands

```bash
cd backend
go test ./...
go run ./cmd/server
```

## Weekly report export

The Weekly Report card includes an `Export CSV` button. It exports the visible report range with these columns:

- `Date`
- `Intake`
- `Burn`
- `Status`
- `Expected`
- `Actual`

The header includes an `Export all CSV` button for a complete backup-style export. That file uses one CSV with a `record_type` column and rows for:

- `profile`
- `intake`
- `exercise`
- `weigh_in`

## Supported activity types

- `running`
- `road_biking`
- `walking`
- `daily_walking`
- `kettlebell`
- `other_cardio`

`daily_walking` accepts step count and estimates duration and distance from your saved profile height before calculating calories.

## API overview

- `GET /api/health`
- `GET /api/profile`
- `PUT /api/profile`
- `GET /api/exercises`
- `POST /api/exercises`
- `PUT /api/exercises/{id}`
- `DELETE /api/exercises/{id}`
- `GET /api/intake-days`
- `POST /api/intake-days`
- `GET /api/weigh-ins`
- `POST /api/weigh-ins`
- `GET /api/dashboard?date=YYYY-MM-DD`
- `GET /api/export.csv`
- `GET /api/reports/weekly?start=YYYY-MM-DD`
- `GET /api/reports/monthly?start=YYYY-MM-DD&months=3|6`

## Production image

Build the production image that serves the frontend from the Go container:

```bash
docker build -f backend/Dockerfile -t health-monitor .
docker run --rm -p 7001:7001 \
  -e DATABASE_URL=postgres://app:change_me_for_real_use@host.docker.internal:5432/health_monitor?sslmode=disable \
  health-monitor
```

## Notes

- Migrations run automatically when the backend starts.
- The app assumes a single profile record.
- `frontend/node_modules` and `frontend/dist` are intentionally ignored by the repo's existing `.gitignore`.
