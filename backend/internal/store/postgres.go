package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"health-monitor/backend/internal/domain"
)

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db}
}

func (s *PostgresStore) GetProfile(ctx context.Context) (*domain.Profile, error) {
	const query = `
		SELECT id, age, sex, height_cm, current_weight_kg, baseline_activity, created_at, updated_at
		FROM profile
		WHERE id = 1
	`

	var profile domain.Profile
	err := s.db.QueryRowContext(ctx, query).Scan(
		&profile.ID,
		&profile.Age,
		&profile.Sex,
		&profile.HeightCm,
		&profile.CurrentWeightKg,
		&profile.BaselineActivity,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get profile: %w", err)
	}
	return &profile, nil
}

func (s *PostgresStore) UpsertProfile(ctx context.Context, profile domain.Profile) (*domain.Profile, error) {
	const query = `
		INSERT INTO profile (id, age, sex, height_cm, current_weight_kg, baseline_activity)
		VALUES (1, $1, $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE SET
			age = EXCLUDED.age,
			sex = EXCLUDED.sex,
			height_cm = EXCLUDED.height_cm,
			current_weight_kg = EXCLUDED.current_weight_kg,
			baseline_activity = EXCLUDED.baseline_activity,
			updated_at = NOW()
		RETURNING id, age, sex, height_cm, current_weight_kg, baseline_activity, created_at, updated_at
	`

	var saved domain.Profile
	err := s.db.QueryRowContext(
		ctx,
		query,
		profile.Age,
		profile.Sex,
		profile.HeightCm,
		profile.CurrentWeightKg,
		profile.BaselineActivity,
	).Scan(
		&saved.ID,
		&saved.Age,
		&saved.Sex,
		&saved.HeightCm,
		&saved.CurrentWeightKg,
		&saved.BaselineActivity,
		&saved.CreatedAt,
		&saved.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("upsert profile: %w", err)
	}
	return &saved, nil
}

func (s *PostgresStore) CreateExercise(ctx context.Context, exercise domain.ExerciseEntry) (*domain.ExerciseEntry, error) {
	const query = `
		INSERT INTO exercise_entries (log_date, activity_type, duration_minutes, distance_km, step_count, notes, calories_burned)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, log_date, activity_type, duration_minutes, distance_km, step_count, COALESCE(notes, ''), calories_burned, created_at
	`

	var saved domain.ExerciseEntry
	var distance sql.NullFloat64
	var stepCount sql.NullInt64
	err := s.db.QueryRowContext(
		ctx,
		query,
		domain.NormalizeDate(exercise.Date),
		exercise.ActivityType,
		exercise.DurationMinutes,
		exercise.DistanceKm,
		exercise.StepCount,
		exercise.Notes,
		exercise.CaloriesBurned,
	).Scan(
		&saved.ID,
		&saved.Date,
		&saved.ActivityType,
		&saved.DurationMinutes,
		&distance,
		&stepCount,
		&saved.Notes,
		&saved.CaloriesBurned,
		&saved.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create exercise: %w", err)
	}
	if distance.Valid {
		value := distance.Float64
		saved.DistanceKm = &value
	}
	if stepCount.Valid {
		value := int(stepCount.Int64)
		saved.StepCount = &value
	}
	saved.Date = domain.NormalizeDate(saved.Date)
	return &saved, nil
}

func (s *PostgresStore) UpdateExercise(ctx context.Context, exercise domain.ExerciseEntry) (*domain.ExerciseEntry, error) {
	const query = `
		UPDATE exercise_entries
		SET log_date = $2, activity_type = $3, duration_minutes = $4, distance_km = $5, step_count = $6, notes = $7, calories_burned = $8
		WHERE id = $1
		RETURNING id, log_date, activity_type, duration_minutes, distance_km, step_count, COALESCE(notes, ''), calories_burned, created_at
	`

	var saved domain.ExerciseEntry
	var distance sql.NullFloat64
	var stepCount sql.NullInt64
	err := s.db.QueryRowContext(
		ctx,
		query,
		exercise.ID,
		domain.NormalizeDate(exercise.Date),
		exercise.ActivityType,
		exercise.DurationMinutes,
		exercise.DistanceKm,
		exercise.StepCount,
		exercise.Notes,
		exercise.CaloriesBurned,
	).Scan(
		&saved.ID,
		&saved.Date,
		&saved.ActivityType,
		&saved.DurationMinutes,
		&distance,
		&stepCount,
		&saved.Notes,
		&saved.CaloriesBurned,
		&saved.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("update exercise: %w", err)
	}
	if distance.Valid {
		value := distance.Float64
		saved.DistanceKm = &value
	}
	if stepCount.Valid {
		value := int(stepCount.Int64)
		saved.StepCount = &value
	}
	saved.Date = domain.NormalizeDate(saved.Date)
	return &saved, nil
}

func (s *PostgresStore) DeleteExercise(ctx context.Context, id int64) (bool, error) {
	const query = `
		DELETE FROM exercise_entries
		WHERE id = $1
	`

	result, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return false, fmt.Errorf("delete exercise: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("delete exercise rows affected: %w", err)
	}

	return rowsAffected > 0, nil
}

func (s *PostgresStore) ListExercises(ctx context.Context, start, end time.Time) ([]domain.ExerciseEntry, error) {
	const query = `
		SELECT id, log_date, activity_type, duration_minutes, distance_km, step_count, COALESCE(notes, ''), calories_burned, created_at
		FROM exercise_entries
		WHERE log_date BETWEEN $1 AND $2
		ORDER BY log_date ASC, created_at ASC, id ASC
	`

	rows, err := s.db.QueryContext(ctx, query, domain.NormalizeDate(start), domain.NormalizeDate(end))
	if err != nil {
		return nil, fmt.Errorf("list exercises: %w", err)
	}
	defer rows.Close()

	var items []domain.ExerciseEntry
	for rows.Next() {
		var item domain.ExerciseEntry
		var distance sql.NullFloat64
		var stepCount sql.NullInt64
		if err := rows.Scan(
			&item.ID,
			&item.Date,
			&item.ActivityType,
			&item.DurationMinutes,
			&distance,
			&stepCount,
			&item.Notes,
			&item.CaloriesBurned,
			&item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan exercise: %w", err)
		}
		item.Date = domain.NormalizeDate(item.Date)
		if distance.Valid {
			value := distance.Float64
			item.DistanceKm = &value
		}
		if stepCount.Valid {
			value := int(stepCount.Int64)
			item.StepCount = &value
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate exercises: %w", err)
	}
	return items, nil
}

func (s *PostgresStore) GetIntakeDay(ctx context.Context, day time.Time) (*domain.IntakeDay, error) {
	const query = `
		SELECT log_date, breakfast_calories, lunch_calories, dinner_calories, snacks_calories, COALESCE(notes, ''), created_at, updated_at
		FROM intake_days
		WHERE log_date = $1
	`

	var intake domain.IntakeDay
	err := s.db.QueryRowContext(ctx, query, domain.NormalizeDate(day)).Scan(
		&intake.Date,
		&intake.BreakfastCalories,
		&intake.LunchCalories,
		&intake.DinnerCalories,
		&intake.SnacksCalories,
		&intake.Notes,
		&intake.CreatedAt,
		&intake.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get intake day: %w", err)
	}
	intake.Date = domain.NormalizeDate(intake.Date)
	return &intake, nil
}

func (s *PostgresStore) UpsertIntakeDay(ctx context.Context, intake domain.IntakeDay) (*domain.IntakeDay, error) {
	const query = `
		INSERT INTO intake_days (log_date, breakfast_calories, lunch_calories, dinner_calories, snacks_calories, notes)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (log_date) DO UPDATE SET
			breakfast_calories = EXCLUDED.breakfast_calories,
			lunch_calories = EXCLUDED.lunch_calories,
			dinner_calories = EXCLUDED.dinner_calories,
			snacks_calories = EXCLUDED.snacks_calories,
			notes = EXCLUDED.notes,
			updated_at = NOW()
		RETURNING log_date, breakfast_calories, lunch_calories, dinner_calories, snacks_calories, COALESCE(notes, ''), created_at, updated_at
	`

	var saved domain.IntakeDay
	err := s.db.QueryRowContext(
		ctx,
		query,
		domain.NormalizeDate(intake.Date),
		intake.BreakfastCalories,
		intake.LunchCalories,
		intake.DinnerCalories,
		intake.SnacksCalories,
		intake.Notes,
	).Scan(
		&saved.Date,
		&saved.BreakfastCalories,
		&saved.LunchCalories,
		&saved.DinnerCalories,
		&saved.SnacksCalories,
		&saved.Notes,
		&saved.CreatedAt,
		&saved.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("upsert intake day: %w", err)
	}
	saved.Date = domain.NormalizeDate(saved.Date)
	return &saved, nil
}

func (s *PostgresStore) ListIntakeDays(ctx context.Context, start, end time.Time) ([]domain.IntakeDay, error) {
	const query = `
		SELECT log_date, breakfast_calories, lunch_calories, dinner_calories, snacks_calories, COALESCE(notes, ''), created_at, updated_at
		FROM intake_days
		WHERE log_date BETWEEN $1 AND $2
		ORDER BY log_date ASC
	`

	rows, err := s.db.QueryContext(ctx, query, domain.NormalizeDate(start), domain.NormalizeDate(end))
	if err != nil {
		return nil, fmt.Errorf("list intake days: %w", err)
	}
	defer rows.Close()

	var items []domain.IntakeDay
	for rows.Next() {
		var item domain.IntakeDay
		if err := rows.Scan(
			&item.Date,
			&item.BreakfastCalories,
			&item.LunchCalories,
			&item.DinnerCalories,
			&item.SnacksCalories,
			&item.Notes,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan intake day: %w", err)
		}
		item.Date = domain.NormalizeDate(item.Date)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate intake days: %w", err)
	}
	return items, nil
}

func (s *PostgresStore) UpsertWeighIn(ctx context.Context, weighIn domain.WeighIn) (*domain.WeighIn, error) {
	const query = `
		INSERT INTO weigh_ins (weighed_on, weight_kg, notes)
		VALUES ($1, $2, $3)
		ON CONFLICT (weighed_on) DO UPDATE SET
			weight_kg = EXCLUDED.weight_kg,
			notes = EXCLUDED.notes
		RETURNING id, weighed_on, weight_kg, COALESCE(notes, ''), created_at
	`

	var saved domain.WeighIn
	err := s.db.QueryRowContext(
		ctx,
		query,
		domain.NormalizeDate(weighIn.Date),
		weighIn.WeightKg,
		weighIn.Notes,
	).Scan(
		&saved.ID,
		&saved.Date,
		&saved.WeightKg,
		&saved.Notes,
		&saved.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("upsert weigh in: %w", err)
	}
	saved.Date = domain.NormalizeDate(saved.Date)
	return &saved, nil
}

func (s *PostgresStore) ListWeighIns(ctx context.Context, start, end time.Time) ([]domain.WeighIn, error) {
	const query = `
		SELECT id, weighed_on, weight_kg, COALESCE(notes, ''), created_at
		FROM weigh_ins
		WHERE weighed_on BETWEEN $1 AND $2
		ORDER BY weighed_on ASC
	`

	rows, err := s.db.QueryContext(ctx, query, domain.NormalizeDate(start), domain.NormalizeDate(end))
	if err != nil {
		return nil, fmt.Errorf("list weigh ins: %w", err)
	}
	defer rows.Close()

	var items []domain.WeighIn
	for rows.Next() {
		var item domain.WeighIn
		if err := rows.Scan(&item.ID, &item.Date, &item.WeightKg, &item.Notes, &item.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan weigh in: %w", err)
		}
		item.Date = domain.NormalizeDate(item.Date)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate weigh ins: %w", err)
	}
	return items, nil
}

func (s *PostgresStore) GetLatestWeighIn(ctx context.Context, onOrBefore time.Time) (*domain.WeighIn, error) {
	const query = `
		SELECT id, weighed_on, weight_kg, COALESCE(notes, ''), created_at
		FROM weigh_ins
		WHERE weighed_on <= $1
		ORDER BY weighed_on DESC
		LIMIT 1
	`

	var weighIn domain.WeighIn
	err := s.db.QueryRowContext(ctx, query, domain.NormalizeDate(onOrBefore)).Scan(
		&weighIn.ID,
		&weighIn.Date,
		&weighIn.WeightKg,
		&weighIn.Notes,
		&weighIn.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get latest weigh in: %w", err)
	}
	weighIn.Date = domain.NormalizeDate(weighIn.Date)
	return &weighIn, nil
}
