CREATE TABLE IF NOT EXISTS profile (
    id BIGINT PRIMARY KEY,
    age INTEGER NOT NULL,
    sex TEXT NOT NULL,
    height_cm INTEGER NOT NULL,
    current_weight_kg NUMERIC(6,2) NOT NULL,
    baseline_activity TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS intake_days (
    log_date DATE PRIMARY KEY,
    breakfast_calories INTEGER NOT NULL DEFAULT 0,
    lunch_calories INTEGER NOT NULL DEFAULT 0,
    dinner_calories INTEGER NOT NULL DEFAULT 0,
    snacks_calories INTEGER NOT NULL DEFAULT 0,
    notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS exercise_entries (
    id BIGSERIAL PRIMARY KEY,
    log_date DATE NOT NULL,
    activity_type TEXT NOT NULL,
    duration_minutes INTEGER NOT NULL,
    distance_km NUMERIC(7,2),
    notes TEXT NOT NULL DEFAULT '',
    calories_burned INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS exercise_entries_log_date_idx ON exercise_entries (log_date);

CREATE TABLE IF NOT EXISTS weigh_ins (
    id BIGSERIAL PRIMARY KEY,
    weighed_on DATE NOT NULL UNIQUE,
    weight_kg NUMERIC(6,2) NOT NULL,
    notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS weigh_ins_weighed_on_idx ON weigh_ins (weighed_on);
