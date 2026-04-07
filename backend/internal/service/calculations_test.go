package service

import (
	"context"
	"testing"
	"time"

	"health-monitor/backend/internal/domain"
)

func TestEstimateBMR(t *testing.T) {
	profile := domain.Profile{
		Age:              34,
		Sex:              domain.SexMale,
		HeightCm:         180,
		CurrentWeightKg:  78,
		BaselineActivity: domain.ActivityModeratelyActive,
	}

	got := EstimateBMR(profile)
	if got < 1700 || got > 1800 {
		t.Fatalf("EstimateBMR() = %.2f, want within expected range", got)
	}
}

func TestEstimateExerciseCaloriesRunning(t *testing.T) {
	distance := 4.0
	calories, err := EstimateExerciseCalories(domain.ExerciseRunning, 78, 40, &distance)
	if err != nil {
		t.Fatalf("EstimateExerciseCalories() error = %v", err)
	}
	if calories != 453 {
		t.Fatalf("EstimateExerciseCalories() = %d, want 453", calories)
	}
}

func TestEstimateExerciseCaloriesRoadBike(t *testing.T) {
	distance := 80.0
	calories, err := EstimateExerciseCalories(domain.ExerciseRoadBike, 78, 180, &distance)
	if err != nil {
		t.Fatalf("EstimateExerciseCalories() error = %v", err)
	}
	if calories != 2948 {
		t.Fatalf("EstimateExerciseCalories() = %d, want 2948", calories)
	}
}

func TestPrepareExerciseForLoggingDailyWalking(t *testing.T) {
	profile := domain.Profile{
		Age:              34,
		Sex:              domain.SexMale,
		HeightCm:         180,
		CurrentWeightKg:  78,
		BaselineActivity: domain.ActivityModeratelyActive,
	}

	exercise, err := prepareExerciseForLogging(profile, domain.ExerciseEntry{
		ActivityType: domain.ExerciseDailyWalk,
		StepCount:    intPointer(6000),
	})
	if err != nil {
		t.Fatalf("prepareExerciseForLogging() error = %v", err)
	}
	if exercise.DurationMinutes != 60 {
		t.Fatalf("prepareExerciseForLogging() duration = %d, want 60", exercise.DurationMinutes)
	}
	if exercise.DistanceKm == nil {
		t.Fatal("prepareExerciseForLogging() distance = nil, want value")
	}
	if mathAbs(*exercise.DistanceKm-4.482) > 0.001 {
		t.Fatalf("prepareExerciseForLogging() distance = %.3f, want 4.482", *exercise.DistanceKm)
	}

	calories, err := EstimateExerciseCalories(exercise.ActivityType, profile.CurrentWeightKg, exercise.DurationMinutes, exercise.DistanceKm)
	if err != nil {
		t.Fatalf("EstimateExerciseCalories() error = %v", err)
	}
	if calories != 287 {
		t.Fatalf("EstimateExerciseCalories() = %d, want 287", calories)
	}
}

func TestEstimateExerciseCaloriesKettlebell(t *testing.T) {
	calories, err := EstimateExerciseCalories(domain.ExerciseKettlebell, 78, 30, nil)
	if err != nil {
		t.Fatalf("EstimateExerciseCalories() error = %v", err)
	}
	if calories != 328 {
		t.Fatalf("EstimateExerciseCalories() = %d, want 328", calories)
	}
}

func TestEstimateMaintenanceCalories(t *testing.T) {
	profile := domain.Profile{
		Age:              34,
		Sex:              domain.SexMale,
		HeightCm:         180,
		CurrentWeightKg:  78,
		BaselineActivity: domain.ActivityModeratelyActive,
	}

	got := EstimateMaintenanceCalories(profile)
	if got != 2697 {
		t.Fatalf("EstimateMaintenanceCalories() = %d, want 2697", got)
	}
}

func TestApplyExpectedWeights(t *testing.T) {
	summaries := []domain.DailySummary{
		{DeficitCalories: 500},
		{DeficitCalories: 700},
		{DeficitCalories: -200},
	}

	applyExpectedWeights(summaries, 0, 80)

	if summaries[0].ExpectedWeightKg == nil || *summaries[0].ExpectedWeightKg != 80 {
		t.Fatalf("day 1 expected weight = %v, want 80", summaries[0].ExpectedWeightKg)
	}

	wantDay2 := 80 - 500.0/domain.KcalPerKilogram
	if summaries[1].ExpectedWeightKg == nil || *summaries[1].ExpectedWeightKg != wantDay2 {
		t.Fatalf("day 2 expected weight = %v, want %f", summaries[1].ExpectedWeightKg, wantDay2)
	}
}

func TestApplyExpectedWeightsDoesNotResetOnLaterWeighIns(t *testing.T) {
	summaries := []domain.DailySummary{
		{DeficitCalories: 500, ActualWeightKg: floatPointer(80)},
		{DeficitCalories: 700, ActualWeightKg: floatPointer(79.8)},
		{DeficitCalories: -200},
	}

	applyExpectedWeights(summaries, 0, 80)

	wantDay2 := 80 - 500.0/domain.KcalPerKilogram
	if summaries[1].ExpectedWeightKg == nil || *summaries[1].ExpectedWeightKg != wantDay2 {
		t.Fatalf("day 2 expected weight = %v, want %f", summaries[1].ExpectedWeightKg, wantDay2)
	}

	wantDay3 := wantDay2 - 700.0/domain.KcalPerKilogram
	if summaries[2].ExpectedWeightKg == nil || *summaries[2].ExpectedWeightKg != wantDay3 {
		t.Fatalf("day 3 expected weight = %v, want %f", summaries[2].ExpectedWeightKg, wantDay3)
	}
}

func TestSummaryForDayWithoutIntakeDoesNotCreateDeficit(t *testing.T) {
	service := &HealthService{}
	profile := &domain.Profile{
		Age:              35,
		Sex:              domain.SexMale,
		HeightCm:         170,
		CurrentWeightKg:  64.8,
		BaselineActivity: domain.ActivityModeratelyActive,
	}

	summary := service.summaryForDay(date(2026, time.April, 6), profile, nil, nil, nil)

	if summary.DeficitCalories != 0 {
		t.Fatalf("summary.DeficitCalories = %d, want 0", summary.DeficitCalories)
	}
	if summary.TotalBurnCalories == 0 {
		t.Fatalf("summary.TotalBurnCalories = %d, want non-zero maintenance burn", summary.TotalBurnCalories)
	}
}

func TestSummaryRangeStartsExpectedWeightAtFirstWeighInInWindow(t *testing.T) {
	profile := &domain.Profile{
		Age:              35,
		Sex:              domain.SexMale,
		HeightCm:         170,
		CurrentWeightKg:  64.8,
		BaselineActivity: domain.ActivityModeratelyActive,
	}

	store := stubStore{
		weighIns: []domain.WeighIn{
			{Date: date(2026, time.April, 6), WeightKg: 64.8},
		},
	}

	service := NewHealthService(store)
	summaries, err := service.summaryRange(context.Background(), profile, date(2026, time.April, 4), date(2026, time.April, 6))
	if err != nil {
		t.Fatalf("summaryRange() error = %v", err)
	}

	if len(summaries) != 3 {
		t.Fatalf("len(summaries) = %d, want 3", len(summaries))
	}
	if summaries[0].ExpectedWeightKg != nil || summaries[1].ExpectedWeightKg != nil {
		t.Fatalf("expected weights before first weigh-in should be nil: %+v", summaries)
	}
	if summaries[2].ExpectedWeightKg == nil || *summaries[2].ExpectedWeightKg != 64.8 {
		t.Fatalf("day 3 expected weight = %v, want 64.8", summaries[2].ExpectedWeightKg)
	}
	if summaries[0].DeficitCalories != 0 || summaries[1].DeficitCalories != 0 {
		t.Fatalf("blank days should not create deficits: got %d and %d", summaries[0].DeficitCalories, summaries[1].DeficitCalories)
	}
}

func TestSummaryRangeStartsExpectedWeightOnEndDateFromProfileWhenNoWeighInsExist(t *testing.T) {
	profile := &domain.Profile{
		Age:              35,
		Sex:              domain.SexMale,
		HeightCm:         170,
		CurrentWeightKg:  64.8,
		BaselineActivity: domain.ActivityModeratelyActive,
	}

	service := NewHealthService(stubStore{})
	summaries, err := service.summaryRange(context.Background(), profile, date(2026, time.April, 4), date(2026, time.April, 6))
	if err != nil {
		t.Fatalf("summaryRange() error = %v", err)
	}

	if summaries[0].ExpectedWeightKg != nil || summaries[1].ExpectedWeightKg != nil {
		t.Fatalf("expected weights before end date should be nil: %+v", summaries)
	}
	if summaries[2].ExpectedWeightKg == nil || *summaries[2].ExpectedWeightKg != 64.8 {
		t.Fatalf("end-date expected weight = %v, want 64.8", summaries[2].ExpectedWeightKg)
	}
}

func TestValidateExerciseDailyWalkingRequiresSteps(t *testing.T) {
	err := validateExercise(domain.ExerciseEntry{
		ActivityType:    domain.ExerciseDailyWalk,
		DurationMinutes: 60,
	})
	if err == nil {
		t.Fatal("validateExercise() error = nil, want validation error")
	}
	if err.Error() != "daily walking requires a step count" {
		t.Fatalf("validateExercise() error = %q, want daily walking requires a step count", err.Error())
	}
}

func TestDeleteExercise(t *testing.T) {
	var deletedID int64
	service := NewHealthService(stubStore{
		deleteExerciseFn: func(_ context.Context, id int64) (bool, error) {
			deletedID = id
			return true, nil
		},
	})

	if err := service.DeleteExercise(context.Background(), 42); err != nil {
		t.Fatalf("DeleteExercise() error = %v, want nil", err)
	}
	if deletedID != 42 {
		t.Fatalf("DeleteExercise() id = %d, want 42", deletedID)
	}
}

func TestDeleteExerciseMissingEntry(t *testing.T) {
	service := NewHealthService(stubStore{
		deleteExerciseFn: func(context.Context, int64) (bool, error) {
			return false, nil
		},
	})

	err := service.DeleteExercise(context.Background(), 99)
	if err == nil {
		t.Fatal("DeleteExercise() error = nil, want not found error")
	}
	if !IsNotFoundError(err) {
		t.Fatalf("DeleteExercise() error = %v, want not found error", err)
	}
}

func TestDeleteExerciseRejectsInvalidID(t *testing.T) {
	service := NewHealthService(stubStore{})

	err := service.DeleteExercise(context.Background(), 0)
	if err == nil {
		t.Fatal("DeleteExercise() error = nil, want validation error")
	}
	if !IsValidationError(err) {
		t.Fatalf("DeleteExercise() error = %v, want validation error", err)
	}
}

type stubStore struct {
	profile          *domain.Profile
	intakeDays       []domain.IntakeDay
	exercises        []domain.ExerciseEntry
	weighIns         []domain.WeighIn
	deleteExerciseFn func(context.Context, int64) (bool, error)
}

func (s stubStore) GetProfile(context.Context) (*domain.Profile, error) {
	return s.profile, nil
}

func (s stubStore) UpsertProfile(context.Context, domain.Profile) (*domain.Profile, error) {
	panic("unexpected call to UpsertProfile")
}

func (s stubStore) CreateExercise(context.Context, domain.ExerciseEntry) (*domain.ExerciseEntry, error) {
	panic("unexpected call to CreateExercise")
}

func (s stubStore) DeleteExercise(ctx context.Context, id int64) (bool, error) {
	if s.deleteExerciseFn != nil {
		return s.deleteExerciseFn(ctx, id)
	}
	panic("unexpected call to DeleteExercise")
}

func (s stubStore) ListExercises(context.Context, time.Time, time.Time) ([]domain.ExerciseEntry, error) {
	return append([]domain.ExerciseEntry(nil), s.exercises...), nil
}

func (s stubStore) GetIntakeDay(context.Context, time.Time) (*domain.IntakeDay, error) {
	panic("unexpected call to GetIntakeDay")
}

func (s stubStore) UpsertIntakeDay(context.Context, domain.IntakeDay) (*domain.IntakeDay, error) {
	panic("unexpected call to UpsertIntakeDay")
}

func (s stubStore) ListIntakeDays(context.Context, time.Time, time.Time) ([]domain.IntakeDay, error) {
	return append([]domain.IntakeDay(nil), s.intakeDays...), nil
}

func (s stubStore) UpsertWeighIn(context.Context, domain.WeighIn) (*domain.WeighIn, error) {
	panic("unexpected call to UpsertWeighIn")
}

func (s stubStore) ListWeighIns(context.Context, time.Time, time.Time) ([]domain.WeighIn, error) {
	return append([]domain.WeighIn(nil), s.weighIns...), nil
}

func (s stubStore) GetLatestWeighIn(_ context.Context, onOrBefore time.Time) (*domain.WeighIn, error) {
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

func date(year int, month time.Month, day int) time.Time {
	return domain.NormalizeDate(time.Date(year, month, day, 0, 0, 0, 0, time.UTC))
}

func intPointer(value int) *int {
	return &value
}

func floatPointer(value float64) *float64 {
	return &value
}

func mathAbs(value float64) float64 {
	if value < 0 {
		return -value
	}
	return value
}
