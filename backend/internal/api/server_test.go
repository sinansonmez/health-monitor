package api

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"health-monitor/backend/internal/config"
	"health-monitor/backend/internal/domain"
	"health-monitor/backend/internal/service"
)

func TestCORSMiddlewareAllowsDeletePreflight(t *testing.T) {
	handler := corsMiddleware("http://192.168.1.59:7000", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	request := httptest.NewRequest(http.MethodOptions, "/api/exercises/2", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusNoContent {
		t.Fatalf("response.Code = %d, want %d", response.Code, http.StatusNoContent)
	}

	allowedMethods := response.Header().Get("Access-Control-Allow-Methods")
	if !strings.Contains(allowedMethods, http.MethodDelete) {
		t.Fatalf("Access-Control-Allow-Methods = %q, want to contain DELETE", allowedMethods)
	}

	if got := response.Header().Get("Access-Control-Allow-Origin"); got != "http://192.168.1.59:7000" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want configured origin", got)
	}
}

func TestMonthlyReportEndpoint(t *testing.T) {
	handler := NewHandler(config.Config{}, service.NewHealthService(apiStore{
		intakeDays: []domain.IntakeDay{
			{Date: apiDate(2020, time.February, 2), BreakfastCalories: 400},
			{Date: apiDate(2020, time.April, 3), LunchCalories: 600},
		},
		exercises: []domain.ExerciseEntry{
			{Date: apiDate(2020, time.February, 2), CaloriesBurned: 180},
			{Date: apiDate(2020, time.April, 3), CaloriesBurned: 220},
		},
		weighIns: []domain.WeighIn{
			{Date: apiDate(2020, time.February, 1), WeightKg: 80.5},
			{Date: apiDate(2020, time.April, 20), WeightKg: 79.1},
		},
	}))

	request := httptest.NewRequest(http.MethodGet, "/api/reports/monthly?start=2020-04-18&months=3", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("response.Code = %d, want %d", response.Code, http.StatusOK)
	}

	var payload struct {
		StartDate string `json:"startDate"`
		EndDate   string `json:"endDate"`
		Months    []struct {
			Label        string   `json:"label"`
			DaysLogged   int      `json:"daysLogged"`
			WeighInCount int      `json:"weighInCount"`
			NetCalories  int      `json:"netCalories"`
			StartWeight  *float64 `json:"startWeightKg"`
			EndWeight    *float64 `json:"endWeightKg"`
		} `json:"months"`
		DailyTrend []struct {
			Date string `json:"date"`
		} `json:"dailyTrend"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}

	if payload.StartDate != "2020-02-01" {
		t.Fatalf("payload.StartDate = %q, want 2020-02-01", payload.StartDate)
	}
	if payload.EndDate != "2020-04-30" {
		t.Fatalf("payload.EndDate = %q, want 2020-04-30", payload.EndDate)
	}
	if got, want := len(payload.Months), 3; got != want {
		t.Fatalf("len(payload.Months) = %d, want %d", got, want)
	}
	if payload.Months[0].Label != "2020-02" {
		t.Fatalf("payload.Months[0].Label = %q, want 2020-02", payload.Months[0].Label)
	}
	if payload.Months[0].DaysLogged != 1 {
		t.Fatalf("payload.Months[0].DaysLogged = %d, want 1", payload.Months[0].DaysLogged)
	}
	if payload.Months[0].WeighInCount != 1 {
		t.Fatalf("payload.Months[0].WeighInCount = %d, want 1", payload.Months[0].WeighInCount)
	}
	if payload.Months[2].NetCalories != 380 {
		t.Fatalf("payload.Months[2].NetCalories = %d, want 380", payload.Months[2].NetCalories)
	}
	if got := len(payload.DailyTrend); got == 0 {
		t.Fatal("len(payload.DailyTrend) = 0, want non-zero")
	}
}

func TestMonthlyReportRejectsUnsupportedMonthCount(t *testing.T) {
	handler := NewHandler(config.Config{}, service.NewHealthService(apiStore{}))

	request := httptest.NewRequest(http.MethodGet, "/api/reports/monthly?start=2020-04-18&months=2", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("response.Code = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestExportCSVEndpoint(t *testing.T) {
	distance := 5.6
	handler := NewHandler(config.Config{}, service.NewHealthService(apiStore{
		profile: &domain.Profile{
			ID:               1,
			Age:              34,
			Sex:              domain.SexMale,
			HeightCm:         180,
			CurrentWeightKg:  78,
			BaselineActivity: domain.ActivityModeratelyActive,
			UpdatedAt:        time.Date(2026, time.April, 6, 8, 0, 0, 0, time.UTC),
		},
		intakeDays: []domain.IntakeDay{
			{Date: apiDate(2026, time.April, 6), BreakfastCalories: 300, LunchCalories: 600, DinnerCalories: 700, SnacksCalories: 200, Notes: "high, protein"},
		},
		exercises: []domain.ExerciseEntry{
			{ID: 7, Date: apiDate(2026, time.April, 6), ActivityType: domain.ExerciseRunning, DurationMinutes: 32, DistanceKm: &distance, CaloriesBurned: 410, Notes: "Tempo run"},
		},
		weighIns: []domain.WeighIn{
			{ID: 2, Date: apiDate(2026, time.April, 7), WeightKg: 77.8, Notes: "Morning"},
		},
	}))

	request := httptest.NewRequest(http.MethodGet, "/api/export.csv", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("response.Code = %d, want %d", response.Code, http.StatusOK)
	}
	if got := response.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/csv") {
		t.Fatalf("Content-Type = %q, want text/csv", got)
	}
	if got := response.Header().Get("Content-Disposition"); !strings.Contains(got, "health-monitor-export-") {
		t.Fatalf("Content-Disposition = %q, want export filename", got)
	}

	body := strings.TrimPrefix(response.Body.String(), string([]byte{0xEF, 0xBB, 0xBF}))
	records, err := csv.NewReader(strings.NewReader(body)).ReadAll()
	if err != nil {
		t.Fatalf("ReadAll() error = %v", err)
	}
	if got, want := len(records), 5; got != want {
		t.Fatalf("len(records) = %d, want %d", got, want)
	}
	for index, record := range records {
		if len(record) != len(records[0]) {
			t.Fatalf("len(records[%d]) = %d, want %d", index, len(record), len(records[0]))
		}
	}

	if records[0][0] != "record_type" || records[0][12] != "total_calories" || records[0][18] != "weight_kg" {
		t.Fatalf("unexpected csv header: %v", records[0])
	}

	rowsByType := make(map[string][]string)
	for _, record := range records[1:] {
		rowsByType[record[0]] = record
	}
	if rowsByType["profile"][3] != "34" || rowsByType["profile"][6] != "78" {
		t.Fatalf("profile row = %v", rowsByType["profile"])
	}
	if rowsByType["intake"][12] != "1800" || rowsByType["intake"][19] != "high, protein" {
		t.Fatalf("intake row = %v", rowsByType["intake"])
	}
	if rowsByType["exercise"][14] != "32" || rowsByType["exercise"][15] != "5.6" || rowsByType["exercise"][17] != "410" {
		t.Fatalf("exercise row = %v", rowsByType["exercise"])
	}
	if rowsByType["weigh_in"][18] != "77.8" {
		t.Fatalf("weigh_in row = %v", rowsByType["weigh_in"])
	}
}

func TestUpdateExerciseEndpoint(t *testing.T) {
	handler := NewHandler(config.Config{}, service.NewHealthService(apiStore{
		profile: &domain.Profile{
			Age:              34,
			Sex:              domain.SexMale,
			HeightCm:         180,
			CurrentWeightKg:  78,
			BaselineActivity: domain.ActivityModeratelyActive,
		},
		updateExerciseFn: func(_ context.Context, exercise domain.ExerciseEntry) (*domain.ExerciseEntry, error) {
			exercise.CreatedAt = time.Date(2026, time.April, 6, 7, 10, 0, 0, time.UTC)
			return &exercise, nil
		},
	}))

	requestBody := strings.NewReader(`{"date":"2026-04-06","activityType":"running","durationMinutes":32,"distanceKm":5.6,"stepCount":null,"notes":"Tempo run"}`)
	request := httptest.NewRequest(http.MethodPut, "/api/exercises/7", requestBody)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("response.Code = %d, want %d", response.Code, http.StatusOK)
	}

	var payload struct {
		ID             int64  `json:"id"`
		CaloriesBurned int    `json:"caloriesBurned"`
		CreatedAt      string `json:"createdAt"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	if payload.ID != 7 {
		t.Fatalf("payload.ID = %d, want 7", payload.ID)
	}
	if payload.CaloriesBurned != 459 {
		t.Fatalf("payload.CaloriesBurned = %d, want 459", payload.CaloriesBurned)
	}
	if payload.CreatedAt == "" {
		t.Fatal("payload.CreatedAt = empty, want timestamp")
	}
}

type apiStore struct {
	profile          *domain.Profile
	intakeDays       []domain.IntakeDay
	exercises        []domain.ExerciseEntry
	weighIns         []domain.WeighIn
	updateExerciseFn func(context.Context, domain.ExerciseEntry) (*domain.ExerciseEntry, error)
}

func (s apiStore) GetProfile(context.Context) (*domain.Profile, error) {
	return s.profile, nil
}

func (apiStore) UpsertProfile(context.Context, domain.Profile) (*domain.Profile, error) {
	panic("unexpected call to UpsertProfile")
}

func (apiStore) CreateExercise(context.Context, domain.ExerciseEntry) (*domain.ExerciseEntry, error) {
	panic("unexpected call to CreateExercise")
}

func (s apiStore) UpdateExercise(ctx context.Context, exercise domain.ExerciseEntry) (*domain.ExerciseEntry, error) {
	if s.updateExerciseFn != nil {
		return s.updateExerciseFn(ctx, exercise)
	}
	panic("unexpected call to UpdateExercise")
}

func (apiStore) DeleteExercise(context.Context, int64) (bool, error) {
	panic("unexpected call to DeleteExercise")
}

func (s apiStore) ListExercises(context.Context, time.Time, time.Time) ([]domain.ExerciseEntry, error) {
	return append([]domain.ExerciseEntry(nil), s.exercises...), nil
}

func (apiStore) GetIntakeDay(context.Context, time.Time) (*domain.IntakeDay, error) {
	panic("unexpected call to GetIntakeDay")
}

func (apiStore) UpsertIntakeDay(context.Context, domain.IntakeDay) (*domain.IntakeDay, error) {
	panic("unexpected call to UpsertIntakeDay")
}

func (s apiStore) ListIntakeDays(context.Context, time.Time, time.Time) ([]domain.IntakeDay, error) {
	return append([]domain.IntakeDay(nil), s.intakeDays...), nil
}

func (apiStore) UpsertWeighIn(context.Context, domain.WeighIn) (*domain.WeighIn, error) {
	panic("unexpected call to UpsertWeighIn")
}

func (s apiStore) ListWeighIns(context.Context, time.Time, time.Time) ([]domain.WeighIn, error) {
	return append([]domain.WeighIn(nil), s.weighIns...), nil
}

func (s apiStore) GetLatestWeighIn(_ context.Context, onOrBefore time.Time) (*domain.WeighIn, error) {
	var latest *domain.WeighIn
	for _, item := range s.weighIns {
		if item.Date.After(onOrBefore) {
			continue
		}
		candidate := item
		latest = &candidate
	}
	return latest, nil
}

func apiDate(year int, month time.Month, day int) time.Time {
	return domain.NormalizeDate(time.Date(year, month, day, 0, 0, 0, 0, time.UTC))
}
