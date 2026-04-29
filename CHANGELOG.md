# Changelog

All notable changes to this project should be documented in this file.

The format is based on Keep a Changelog, with a simple unreleased-first structure.

## [Unreleased]

### Added

- Monthly trends report with 3-month and 6-month views, month-over-month comparisons, and a daily net-calorie plus weight chart
- Exercise editing from the daily card, with calorie recalculation when old entries are updated
- Daily intake and morning weigh-in edit modes from the dashboard cards
- Full CSV export for profile, intake, exercise, and weigh-in records

### Changed

- Frontend dashboard now loads monthly analytics alongside the existing weekly report

### Fixed

- Frontend API requests now default to relative `/api` paths so LAN access does not fall back to `localhost`
- Vite development server now proxies `/api` requests to the configured backend target

## [0.2.1] - 2026-04-08

### Changed

- Expected and actual trend lines now render with smoother curves instead of straight segment joins

## [0.2.0] - 2026-04-07

### Added

- Step-based `daily_walking` exercise type with `stepCount` support
- Weekly report `Export CSV` action in the frontend
- Numeric labels on the expected vs actual trend chart
- Exercise deletion from the `Exercises` card
- Dedicated `CHANGELOG.md`

### Changed

- Weekly report status wording now uses explicit `Deficit` and `Surplus` text
- Expected weight trend now continues from the initial anchor instead of resetting to each new actual weigh-in
- Daily walking step input now accepts any whole-number value
- Trend chart now plots rounded one-decimal weight values so labels and point positions stay aligned
- README expanded with setup, usage, configuration, and feature documentation

### Fixed

- Running backend now accepts the `stepCount` field for daily walking submissions after restart
- Expected and actual weights no longer collapse to the same value on every weigh-in day
- Mobile trend and exercises cards no longer force horizontal scrolling
- CORS preflight for `DELETE /api/exercises/{id}` now advertises `DELETE` correctly

## [0.1.0]

### Added

- Single-user health dashboard with profile, intake, exercise, and weigh-in tracking
- Maintenance calorie estimation based on profile data
- Weekly reports and trend visualization
- Go backend with PostgreSQL storage and SQL migrations
- React frontend built with Vite and Tailwind CSS
